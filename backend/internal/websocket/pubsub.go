package websocket

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/queue"
)

// SubscribeToMessagePush listens on queue.MessagePushChannel for new-message
// events published by any service (widget visitor path, admin path, worker AI
// reply) and fans them out to the WS clients subscribed to that conversation.
//
// The payload is queue.MessagePushEvent — the same struct the producer
// marshals — so the two sides cannot silently drift apart.
func (h *Hub) SubscribeToMessagePush(ctx context.Context, redisClient *redis.Client) {
	slog.Info("websocket pubsub started", "channel", queue.MessagePushChannel)

	pubsub := redisClient.Subscribe(ctx, queue.MessagePushChannel)
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			slog.Info("websocket pubsub stopped")
			return
		case msg := <-ch:
			slog.Debug("websocket: received redis message", "channel", msg.Channel)

			var event queue.MessagePushEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				slog.Error("unmarshal message push", "err", err)
				continue
			}

			// Debug: log trace status
			if event.ReasoningTrace != nil {
				slog.Info("websocket: broadcasting message with reasoning trace",
					"conversation_id", event.ConversationID,
					"message_id", event.MessageID,
					"steps", len(event.ReasoningTrace.Steps),
				)
			} else {
				slog.Debug("websocket: broadcasting message without trace",
					"conversation_id", event.ConversationID,
					"message_id", event.MessageID,
				)
			}

			payload, err := json.Marshal(map[string]any{
				"type":            "new_message",
				"conversation_id": event.ConversationID,
				"message_id":      event.MessageID, // 顶层字段供前端判断
				"message": map[string]any{
					"id":          event.MessageID,
					"content":     event.Content,
					"sender_type": event.SenderType,
					"created_at":  event.CreatedAt,
				},
				"reasoning_trace": event.ReasoningTrace,
			})
			if err != nil {
				slog.Error("marshal websocket payload", "err", err)
				continue
			}

			h.Broadcast(event.ConversationID, payload)
		}
	}
}
