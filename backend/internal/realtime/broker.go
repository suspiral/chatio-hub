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
	register    chan *Subscriber
	unregister  chan *Subscriber
	subscriber  messageSubscriber
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewBroker 创建并启动 SSE Broker
func NewBroker(subscriber messageSubscriber) *Broker {
	ctx, cancel := context.WithCancel(context.Background())
	broker := &Broker{
		subscribers: make(map[string]map[*Subscriber]bool),
		register:    make(chan *Subscriber),
		unregister:  make(chan *Subscriber),
		subscriber:  subscriber,
		ctx:         ctx,
		cancel:      cancel,
	}
	go broker.run()
	go broker.subscribeToMessages()
	return broker
}

// run 处理订阅者的注册与注销
func (b *Broker) run() {
	for {
		select {
		case <-b.ctx.Done():
			return
		case sub := <-b.register:
			b.mu.Lock()
			if b.subscribers[sub.ConversationID] == nil {
				b.subscribers[sub.ConversationID] = make(map[*Subscriber]bool)
			}
			b.subscribers[sub.ConversationID][sub] = true
			b.mu.Unlock()
			slog.Info("sse subscriber registered",
				"subscriber_id", sub.ID,
				"conversation_id", sub.ConversationID,
				"client_type", sub.ClientType)

		case sub := <-b.unregister:
			b.mu.Lock()
			if subs, ok := b.subscribers[sub.ConversationID]; ok {
				if _, exists := subs[sub]; exists {
					delete(subs, sub)
					close(sub.Events)
					if len(subs) == 0 {
						delete(b.subscribers, sub.ConversationID)
					}
				}
			}
			b.mu.Unlock()
			slog.Info("sse subscriber unregistered",
				"subscriber_id", sub.ID,
				"conversation_id", sub.ConversationID)
		}
	}
}

// Subscribe 为指定会话创建订阅者
func (b *Broker) Subscribe(conversationID, clientType, lastEventID string) *Subscriber {
	ctx, cancel := context.WithCancel(b.ctx)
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
	b.register <- sub
	return sub
}

// Unsubscribe 移除订阅者
func (b *Broker) Unsubscribe(sub *Subscriber) {
	sub.cancel()
	b.unregister <- sub
}

// subscribeToMessages 订阅消息事件并广播给 SSE 客户端
func (b *Broker) subscribeToMessages() {
	slog.Info("sse broker: 开始订阅消息事件")

	if err := b.subscriber.SubscribeMessages(b.ctx, b.broadcastToConversation); err != nil {
		slog.Error("sse broker: 订阅消息事件失败", "err", err)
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

// Close 关闭 Broker
func (b *Broker) Close() {
	b.cancel()
}
