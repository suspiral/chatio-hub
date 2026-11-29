package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/service"
)

// Event 表示一条发送给客户端的 SSE 事件
type Event struct {
	ID    string
	Event string // 事件类型，例如 message 或 status
	Data  string // JSON 数据
}

// Subscriber 表示一个 SSE 客户端连接
type Subscriber struct {
	ID             string
	ConversationID string
	ClientType     string // widget 或 admin
	Events         chan Event
	LastEventID    string
	ctx            context.Context
	cancel         context.CancelFunc
}

// Broker 管理 SSE 订阅者，并广播消息事件
type Broker struct {
	subscribers map[string]map[*Subscriber]bool // 会话 ID 到订阅者集合
	mu          sync.RWMutex
	subscriber  messageSubscriber
	ctx         context.Context
	cancel      context.CancelFunc
	retryBase   time.Duration
}

// NewBroker 创建并启动 SSE Broker
func NewBroker(subscriber messageSubscriber) *Broker {
	ctx, cancel := context.WithCancel(context.Background())
	broker := &Broker{
		subscribers: make(map[string]map[*Subscriber]bool),
		subscriber:  subscriber,
		ctx:         ctx,
		cancel:      cancel,
		retryBase:   time.Second,
	}
	if subscriber != nil {
		go broker.subscribeToMessages()
	}
	return broker
}

// Subscribe 为指定会话创建订阅者
func (b *Broker) Subscribe(conversationID, clientType, lastEventID string) *Subscriber {
	baseCtx := b.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	ctx, cancel := context.WithCancel(baseCtx)
	sub := &Subscriber{
		ID:             fmt.Sprintf("%s-%d", clientType, time.Now().UnixNano()),
		ConversationID: conversationID,
		ClientType:     clientType,
		// Worker 已对增量做 80ms/字符数合批；这里保留更大的短时缓冲，
		// 吸收浏览器主线程短暂繁忙造成的消费抖动。
		Events:      make(chan Event, 64),
		LastEventID: lastEventID,
		ctx:         ctx,
		cancel:      cancel,
	}

	b.mu.Lock()
	if b.subscribers == nil {
		b.subscribers = make(map[string]map[*Subscriber]bool)
	}
	if b.subscribers[sub.ConversationID] == nil {
		b.subscribers[sub.ConversationID] = make(map[*Subscriber]bool)
	}
	b.subscribers[sub.ConversationID][sub] = true
	b.mu.Unlock()

	slog.Info("sse subscriber registered",
		"subscriber_id", sub.ID,
		"conversation_id", sub.ConversationID,
		"client_type", sub.ClientType)
	return sub
}

// Unsubscribe 移除订阅者。通过取消 context 通知读取端退出，
// 不关闭 Events channel，避免与并发广播产生 send on closed channel。
func (b *Broker) Unsubscribe(sub *Subscriber) {
	if sub == nil {
		return
	}
	if sub.cancel != nil {
		sub.cancel()
	}

	removed := false
	b.mu.Lock()
	if subs, ok := b.subscribers[sub.ConversationID]; ok {
		if _, exists := subs[sub]; exists {
			delete(subs, sub)
			removed = true
			if len(subs) == 0 {
				delete(b.subscribers, sub.ConversationID)
			}
		}
	}
	b.mu.Unlock()

	if removed {
		slog.Info("sse subscriber unregistered",
			"subscriber_id", sub.ID,
			"conversation_id", sub.ConversationID)
	}
}

// subscribeToMessages 订阅消息事件并广播给 SSE 客户端，断线后带指数退避自动重连
func (b *Broker) subscribeToMessages() {
	const maxBackoff = 15 * time.Second
	backoff := b.retryBase
	if backoff <= 0 {
		backoff = time.Second
	}

	for {
		if b.ctx.Err() != nil {
			return
		}
		slog.Info("sse broker: 开始订阅消息事件")
		startedAt := time.Now()
		err := b.subscriber.SubscribeMessages(b.ctx, b.broadcastToConversation)
		if b.ctx.Err() != nil {
			return
		}
		// 稳定运行超过 30 秒后重置退避时间，避免历史闪断影响后续恢复速度
		if time.Since(startedAt) > 30*time.Second {
			backoff = b.retryBase
			if backoff <= 0 {
				backoff = time.Second
			}
		}
		slog.Error("sse broker: 订阅消息事件中断，准备重连", "err", err, "retry_after", backoff)

		timer := time.NewTimer(backoff)
		select {
		case <-b.ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

// broadcastToConversation 将消息事件广播给会话的所有订阅者
func (b *Broker) broadcastToConversation(event messaging.MessageEvent) {
	b.mu.RLock()
	subs := b.subscribers[event.ConversationID]
	if len(subs) == 0 {
		b.mu.RUnlock()
		return
	}

	// 复制订阅者列表，避免在广播时持有锁
	subList := make([]*Subscriber, 0, len(subs))
	for sub := range subs {
		subList = append(subList, sub)
	}
	b.mu.RUnlock()

	eventType := event.Type
	if eventType == "" {
		// 兼容升级期间 Redis 中可能出现的旧格式消息。
		eventType = messaging.MessageEventCreated
	}

	if eventType == messaging.MessageEventStep && event.Step != nil {
		var widgetPayload, adminPayload []byte
		var err error
		for _, sub := range subList {
			var payload []byte
			if sub.ClientType == "widget" {
				if widgetPayload == nil {
					toolName, title, summary := service.SanitizeStreamStep(
						event.Step.ToolName,
						event.Step.Status,
						event.Step.ResultCount,
						false,
					)
					widgetPayload, err = json.Marshal(map[string]any{
						"conversation_id": event.ConversationID,
						"stream_id":       event.StreamID,
						"step": map[string]any{
							"step_id":     event.Step.StepID,
							"tool_name":   toolName,
							"title":       title,
							"status":      event.Step.Status,
							"summary":     summary,
							"duration_ms": event.Step.DurationMS,
						},
					})
					if err != nil {
						slog.Error("sse broker: marshal widget step payload", "err", err)
						continue
					}
				}
				payload = widgetPayload
			} else {
				if adminPayload == nil {
					toolName, title, summary := service.SanitizeStreamStep(
						event.Step.ToolName,
						event.Step.Status,
						event.Step.ResultCount,
						true,
					)
					adminPayload, err = json.Marshal(map[string]any{
						"conversation_id": event.ConversationID,
						"stream_id":       event.StreamID,
						"step": map[string]any{
							"step_id":     event.Step.StepID,
							"tool_name":   toolName,
							"title":       title,
							"status":      event.Step.Status,
							"summary":     summary,
							"duration_ms": event.Step.DurationMS,
						},
					})
					if err != nil {
						slog.Error("sse broker: marshal admin step payload", "err", err)
						continue
					}
				}
				payload = adminPayload
			}
			b.sendToSubscribers([]*Subscriber{sub}, Event{
				Event: string(eventType),
				Data:  string(payload),
			})
		}
		return
	}

	if eventType == messaging.MessageEventStarted ||
		eventType == messaging.MessageEventDelta ||
		eventType == messaging.MessageEventReset ||
		eventType == messaging.MessageEventFailed {
		payload, err := json.Marshal(map[string]any{
			"conversation_id": event.ConversationID,
			"stream_id":       event.StreamID,
			"sequence":        event.Sequence,
			"delta":           event.Delta,
			"error_code":      event.ErrorCode,
		})
		if err != nil {
			slog.Error("sse broker: marshal stream payload", "err", err)
			return
		}
		b.sendToSubscribers(subList, Event{
			Event: string(eventType),
			Data:  string(payload),
		})
		return
	}

	// 为 Widget 和 Admin 分别准备数据
	var widgetPayload, adminPayload []byte
	var err error

	for _, sub := range subList {
		var payload []byte

		if sub.ClientType == "widget" {
			// Widget 端获取脱敏后的轨迹
			if widgetPayload == nil {
				publicTrace := service.SanitizeTrace(event.ReasoningTrace)
				data := map[string]any{
					"conversation_id": event.ConversationID,
					"stream_id":       event.StreamID,
					"message_id":      event.MessageID,
					"message": map[string]any{
						"id":          event.MessageID,
						"content":     event.Content,
						"sender_type": event.SenderType,
						"created_at":  event.CreatedAt,
					},
					"processing_trace": publicTrace,
				}
				widgetPayload, err = json.Marshal(data)
				if err != nil {
					slog.Error("sse broker: marshal widget payload", "err", err)
					continue
				}
			}
			payload = widgetPayload
		} else {
			// Admin 端获取完整轨迹
			if adminPayload == nil {
				data := map[string]any{
					"conversation_id": event.ConversationID,
					"stream_id":       event.StreamID,
					"message_id":      event.MessageID,
					"message": map[string]any{
						"id":          event.MessageID,
						"content":     event.Content,
						"sender_type": event.SenderType,
						"created_at":  event.CreatedAt,
					},
					"reasoning_trace": event.ReasoningTrace,
				}
				adminPayload, err = json.Marshal(data)
				if err != nil {
					slog.Error("sse broker: marshal admin payload", "err", err)
					continue
				}
			}
			payload = adminPayload
		}

		sseEvent := Event{
			ID:    event.MessageID,
			Event: string(eventType),
			Data:  string(payload),
		}

		select {
		case sub.Events <- sseEvent:
		case <-sub.ctx.Done():
			// 订阅者已取消
		default:
			// Channel 已满，移除慢客户端
			slog.Warn("sse broker: dropping slow subscriber", "subscriber_id", sub.ID)
			b.Unsubscribe(sub)
		}
	}
}

func (b *Broker) sendToSubscribers(subscribers []*Subscriber, event Event) {
	for _, sub := range subscribers {
		select {
		case sub.Events <- event:
		case <-sub.ctx.Done():
		default:
			slog.Warn("sse broker: dropping slow subscriber", "subscriber_id", sub.ID)
			b.Unsubscribe(sub)
		}
	}
}

// Close 关闭 Broker 并取消所有活跃订阅连接
func (b *Broker) Close() {
	if b.cancel != nil {
		b.cancel()
	}
	b.mu.Lock()
	for convID, subs := range b.subscribers {
		for sub := range subs {
			if sub.cancel != nil {
				sub.cancel()
			}
		}
		delete(b.subscribers, convID)
	}
	b.mu.Unlock()
}
