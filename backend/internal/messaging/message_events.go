package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"chatio-hub/backend/internal/model"
)

const (
	// Redis Pub/Sub Channel 名称
	messageChannel = "chatio.message.push"
)

// MessageHandler 是消息事件处理函数
type MessageHandler func(MessageEvent)

// PublishMessage 发布新消息事件
// 该方法从 model.Message 构造事件并广播到 Redis Pub/Sub
// 调用方应该在消息成功写入数据库后调用此方法
//
// Best-effort 语义：
// 即使发布失败，也不应该影响业务操作的成功
// PostgreSQL 是最终数据源，SSE 只是实时通知机制
// 客户端断线重连后会通过 HTTP 轮询或 Last-Event-ID 补拉消息
func (c *Client) PublishMessage(ctx context.Context, message *model.Message) error {
	return c.publishStoredMessage(ctx, MessageEventCreated, "", message)
}

// PublishMessageCompleted 发布一次流式回答的最终持久化消息。
// 该事件携带 stream_id，前端可用正式消息替换临时流式气泡。
func (c *Client) PublishMessageCompleted(ctx context.Context, streamID string, message *model.Message) error {
	if streamID == "" {
		return fmt.Errorf("stream_id 不能为空")
	}
	return c.publishStoredMessage(ctx, MessageEventCompleted, streamID, message)
}

// PublishStreamStarted 通知客户端创建一个临时的 AI 回复气泡。
func (c *Client) PublishStreamStarted(ctx context.Context, conversationID, streamID string) error {
	return c.publishEvent(ctx, MessageEvent{
		Type:           MessageEventStarted,
		ConversationID: conversationID,
		StreamID:       streamID,
	})
}

// PublishStreamStep 发布 Agent 实时工具执行进度事件（由 Eino Callback 触发）。
func (c *Client) PublishStreamStep(ctx context.Context, conversationID, streamID string, step StreamStep) error {
	if step.StepID == "" {
		return fmt.Errorf("step_id 不能为空")
	}
	return c.publishEvent(ctx, MessageEvent{
		Type:           MessageEventStep,
		ConversationID: conversationID,
		StreamID:       streamID,
		Step:           &step,
	})
}

// PublishStreamDelta 发布经过合批的最终回答文本增量。
func (c *Client) PublishStreamDelta(
	ctx context.Context,
	conversationID, streamID string,
	sequence int,
	delta string,
) error {
	if delta == "" {
		return nil
	}
	return c.publishEvent(ctx, MessageEvent{
		Type:           MessageEventDelta,
		ConversationID: conversationID,
		StreamID:       streamID,
		Sequence:       sequence,
		Delta:          delta,
	})
}

// PublishStreamReset 要求客户端清空当前临时内容。
// 当流式安全检查发现内部协议文本时，Runtime 会重新生成最终回答。
func (c *Client) PublishStreamReset(ctx context.Context, conversationID, streamID string) error {
	return c.publishEvent(ctx, MessageEvent{
		Type:           MessageEventReset,
		ConversationID: conversationID,
		StreamID:       streamID,
	})
}

// PublishStreamFailed 通知客户端本次流式尝试中断。错误详情只记录在后端，
// 前端只收到稳定错误码，避免泄露供应商响应和内部配置。
func (c *Client) PublishStreamFailed(ctx context.Context, conversationID, streamID string) error {
	return c.publishEvent(ctx, MessageEvent{
		Type:           MessageEventFailed,
		ConversationID: conversationID,
		StreamID:       streamID,
		ErrorCode:      "generation_failed",
	})
}

func (c *Client) publishStoredMessage(
	ctx context.Context,
	eventType MessageEventType,
	streamID string,
	message *model.Message,
) error {
	if message == nil {
		return fmt.Errorf("message 不能为空")
	}

	event := MessageEvent{
		Type:           eventType,
		ConversationID: message.ConversationID,
		StreamID:       streamID,
		MessageID:      message.ID,
		Content:        message.Content,
		SenderType:     message.SenderType,
		CreatedAt:      message.CreatedAt.Format(time.RFC3339),
		ReasoningTrace: message.ReasoningTrace,
	}

	return c.publishEvent(ctx, event)
}

func (c *Client) publishEvent(ctx context.Context, event MessageEvent) error {
	if event.ConversationID == "" {
		return fmt.Errorf("conversation_id 不能为空")
	}
	if event.Type != MessageEventCreated && event.StreamID == "" {
		return fmt.Errorf("stream_id 不能为空")
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("序列化消息事件失败: %w", err)
	}

	// 发布到 Redis Pub/Sub
	result := c.redis.Publish(ctx, messageChannel, payload)
	if err := result.Err(); err != nil {
		return fmt.Errorf("发布消息事件失败: %w", err)
	}

	receivers := result.Val()
	slog.Debug("消息事件已发布",
		"event_type", event.Type,
		"conversation_id", event.ConversationID,
		"message_id", event.MessageID,
		"stream_id", event.StreamID,
		"receivers", receivers,
	)

	return nil
}

// SubscribeMessages 订阅消息事件
// 该方法会阻塞并持续接收消息事件，直到 Context 取消
//
// 消息处理流程：
// 1. 订阅 Redis Pub/Sub Channel
// 2. 接收并反序列化消息
// 3. 调用 handler 处理消息
// 4. JSON 解析失败时记录日志并继续（不中断订阅）
// 5. Channel 关闭时返回错误
// 6. Context 取消时优雅退出
//
// 注意：
// - 该方法不执行 Widget/Admin 轨迹脱敏，脱敏由 Realtime Broker 负责
// - handler 应该尽快返回，避免阻塞后续消息处理
func (c *Client) SubscribeMessages(ctx context.Context, handler MessageHandler) error {
	// 订阅 Channel
	pubsub := c.redis.Subscribe(ctx, messageChannel)
	defer pubsub.Close()

	// 确认订阅成功
	if _, err := pubsub.Receive(ctx); err != nil {
		return fmt.Errorf("订阅消息 channel 失败: %w", err)
	}

	slog.Info("已订阅消息事件", "channel", messageChannel)

	// 获取消息 Channel
	ch := pubsub.Channel()

	// 持续处理消息
	for {
		select {
		case <-ctx.Done():
			slog.Info("消息订阅退出", "reason", "context 取消")
			return ctx.Err()

		case msg, ok := <-ch:
			if !ok {
				// Channel 关闭
				return fmt.Errorf("redis pubsub channel 已关闭")
			}

			// 反序列化消息
			var event MessageEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				slog.Error("反序列化消息事件失败",
					"payload_size", len(msg.Payload),
					"err", err,
				)
				// JSON 解析失败不中断订阅，继续处理下一条消息
				continue
			}

			// 调用 handler
			handler(event)
		}
	}
}
