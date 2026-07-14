package websocket

import (
	"context"
	"encoding/json"
	"log"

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
	pubsub := redisClient.Subscribe(ctx, queue.MessagePushChannel)
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			var event queue.MessagePushEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				log.Printf("unmarshal message push: %v", err)
				continue
			}

			payload, err := json.Marshal(map[string]any{
				"type":            "new_message",
				"conversation_id": event.ConversationID,
				"message": map[string]any{
					"id":          event.MessageID,
					"content":     event.Content,
					"sender_type": event.SenderType,
					"created_at":  event.CreatedAt,
				},
				"reasoning_trace": event.ReasoningTrace,
			})
			if err != nil {
				log.Printf("marshal websocket payload: %v", err)
				continue
			}

			h.Broadcast(event.ConversationID, payload)
		}
	}
}
