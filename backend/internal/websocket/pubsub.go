package websocket

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/queue"
	"chatio-hub/backend/internal/service"
)

// SubscribeToMessagePush listens on queue.MessagePushChannel for new-message
// events published by any service (widget visitor path, admin path, worker AI
// reply) and fans them out to the WS clients subscribed to that conversation.
//
// The payload is queue.MessagePushEvent — the same struct the producer
// marshals — so the two sides cannot silently drift apart.
//
// This function sends different trace payloads based on client type:
// - Widget clients receive sanitized PublicProcessingTrace
// - Admin clients receive full ReasoningTrace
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

			// Send to widget and admin clients separately
			h.broadcastToClientsByType(event)
		}
	}
}

// broadcastToClientsByType sends different message payloads to widget and admin clients
func (h *Hub) broadcastToClientsByType(event queue.MessagePushEvent) {
	h.mu.RLock()
	clientsMap := h.clients[event.ConversationID]
	// Copy client list while holding read lock to avoid concurrent map read/write
	clientList := make([]*Client, 0, len(clientsMap))
	for client := range clientsMap {
		clientList = append(clientList, client)
	}
	h.mu.RUnlock()

	if len(clientList) == 0 {
		return
	}

	// Convert agent.ReasoningTrace to model.ReasoningTrace for sanitizer
	var modelTrace *model.ReasoningTrace
	if event.ReasoningTrace != nil {
		modelTrace = agentTraceToModel(event.ReasoningTrace)
	}

	// Prepare widget payload (with sanitized trace)
	var widgetPayload []byte
	var adminPayload []byte
	var err error

	for _, client := range clientList {
		var payload []byte

		if client.clientType == ClientTypeWidget {
			// Lazy build widget payload
			if widgetPayload == nil {
				publicTrace := service.SanitizeTrace(modelTrace)
				widgetPayload, err = json.Marshal(map[string]any{
					"type":            "new_message",
					"conversation_id": event.ConversationID,
					"message_id":      event.MessageID,
					"message": map[string]any{
						"id":          event.MessageID,
						"content":     event.Content,
						"sender_type": event.SenderType,
						"created_at":  event.CreatedAt,
					},
					"processing_trace": publicTrace,
				})
				if err != nil {
					slog.Error("marshal widget websocket payload", "err", err)
					return
				}
			}
			payload = widgetPayload
		} else {
			// Lazy build admin payload
			if adminPayload == nil {
				adminPayload, err = json.Marshal(map[string]any{
					"type":            "new_message",
					"conversation_id": event.ConversationID,
					"message_id":      event.MessageID,
					"message": map[string]any{
						"id":          event.MessageID,
						"content":     event.Content,
						"sender_type": event.SenderType,
						"created_at":  event.CreatedAt,
					},
					"reasoning_trace": event.ReasoningTrace,
				})
				if err != nil {
					slog.Error("marshal admin websocket payload", "err", err)
					return
				}
			}
			payload = adminPayload
		}

		select {
		case client.send <- payload:
		default:
			// Channel full, close and remove client
			close(client.send)
			h.mu.Lock()
			delete(h.clients[event.ConversationID], client)
			h.mu.Unlock()
		}
	}
}

// agentTraceToModel converts agent.ReasoningTrace to model.ReasoningTrace
func agentTraceToModel(agentTrace *agent.ReasoningTrace) *model.ReasoningTrace {
	if agentTrace == nil {
		return nil
	}

	steps := make([]model.ReasoningStep, len(agentTrace.Steps))
	for i, step := range agentTrace.Steps {
		steps[i] = model.ReasoningStep{
			Type:      step.Type,
			Timestamp: step.Timestamp,
			Title:     step.Title,
			Content:   step.Content,
			Data:      step.Data,
			Duration:  step.Duration,
		}
	}

	var tokenUsage *model.TokenUsage
	if agentTrace.TokenUsage != nil {
		tokenUsage = &model.TokenUsage{
			PromptTokens:     agentTrace.TokenUsage.PromptTokens,
			CompletionTokens: agentTrace.TokenUsage.CompletionTokens,
			TotalTokens:      agentTrace.TokenUsage.TotalTokens,
		}
	}

	return &model.ReasoningTrace{
		Steps:      steps,
		TotalTime:  agentTrace.TotalTime,
		TokenUsage: tokenUsage,
	}
}
