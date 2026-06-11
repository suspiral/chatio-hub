package websocket

import (
	"context"
	"encoding/json"
	"log"

	"github.com/redis/go-redis/v9"
)

const MessagePushChannel = "chatio.message.push"

type MessagePushEvent struct {
	ConversationID string `json:"conversation_id"`
	MessageID      string `json:"message_id"`
	Content        string `json:"content"`
	SenderType     string `json:"sender_type"`
	CreatedAt      string `json:"created_at"`
}

func (h *Hub) SubscribeToMessagePush(ctx context.Context, redisClient *redis.Client) {
	pubsub := redisClient.Subscribe(ctx, MessagePushChannel)
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			var event MessagePushEvent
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
			})
			if err != nil {
				log.Printf("marshal websocket payload: %v", err)
				continue
			}

			h.Broadcast(event.ConversationID, payload)
		}
	}
}
