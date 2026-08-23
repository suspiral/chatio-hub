package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/queue"
	"chatio-hub/backend/internal/service"
)

// Event represents a Server-Sent Event that will be sent to clients
type Event struct {
	ID    string
	Event string // event type (e.g., "message", "status")
	Data  string // JSON payload
}

// Subscriber represents a single SSE client connection
type Subscriber struct {
	ID             string
	ConversationID string
	ClientType     string // "widget" or "admin"
	Events         chan Event
	LastEventID    string
	ctx            context.Context
	cancel         context.CancelFunc
}

// Broker manages SSE subscribers and broadcasts events from Redis
type Broker struct {
	subscribers map[string]map[*Subscriber]bool // conversationID -> subscribers
	mu          sync.RWMutex
	register    chan *Subscriber
	unregister  chan *Subscriber
	redis       *redis.Client
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewBroker creates and starts a new SSE broker
func NewBroker(redisClient *redis.Client) *Broker {
	ctx, cancel := context.WithCancel(context.Background())
	broker := &Broker{
		subscribers: make(map[string]map[*Subscriber]bool),
		register:    make(chan *Subscriber),
		unregister:  make(chan *Subscriber),
		redis:       redisClient,
		ctx:         ctx,
		cancel:      cancel,
	}
	go broker.run()
	go broker.subscribeToRedis()
	return broker
}

// run handles subscriber registration and unregistration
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

// Subscribe creates a new subscriber for a conversation
func (b *Broker) Subscribe(conversationID, clientType, lastEventID string) *Subscriber {
	ctx, cancel := context.WithCancel(b.ctx)
	sub := &Subscriber{
		ID:             fmt.Sprintf("%s-%d", clientType, time.Now().UnixNano()),
		ConversationID: conversationID,
		ClientType:     clientType,
		Events:         make(chan Event, 16),
		LastEventID:    lastEventID,
		ctx:            ctx,
		cancel:         cancel,
	}
	b.register <- sub
	return sub
}

// Unsubscribe removes a subscriber
func (b *Broker) Unsubscribe(sub *Subscriber) {
	sub.cancel()
	b.unregister <- sub
}

// subscribeToRedis listens to Redis pub/sub and broadcasts to SSE clients
func (b *Broker) subscribeToRedis() {
	slog.Info("sse broker: subscribing to redis", "channel", queue.MessagePushChannel)

	pubsub := b.redis.Subscribe(b.ctx, queue.MessagePushChannel)
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-b.ctx.Done():
			slog.Info("sse broker: stopped")
			return
		case msg := <-ch:
			var pushEvent queue.MessagePushEvent
			if err := json.Unmarshal([]byte(msg.Payload), &pushEvent); err != nil {
				slog.Error("sse broker: unmarshal message push", "err", err)
				continue
			}

			if pushEvent.ReasoningTrace != nil {
				slog.Info("sse broker: received message with trace",
					"conversation_id", pushEvent.ConversationID,
					"message_id", pushEvent.MessageID,
					"steps", len(pushEvent.ReasoningTrace.Steps))
			}

			b.broadcastToConversation(pushEvent)
		}
	}
}

// broadcastToConversation sends the event to all subscribers of a conversation
func (b *Broker) broadcastToConversation(pushEvent queue.MessagePushEvent) {
	b.mu.RLock()
	subs := b.subscribers[pushEvent.ConversationID]
	if len(subs) == 0 {
		b.mu.RUnlock()
		return
	}

	// Copy subscriber list to avoid holding lock during broadcast
	subList := make([]*Subscriber, 0, len(subs))
	for sub := range subs {
		subList = append(subList, sub)
	}
	b.mu.RUnlock()

	// Convert agent trace to model trace for sanitization
	var modelTrace *model.ReasoningTrace
	if pushEvent.ReasoningTrace != nil {
		modelTrace = agentTraceToModel(pushEvent.ReasoningTrace)
	}

	// Prepare payloads for widget and admin separately
	var widgetPayload, adminPayload []byte
	var err error

	for _, sub := range subList {
		var payload []byte

		if sub.ClientType == "widget" {
			if widgetPayload == nil {
				publicTrace := service.SanitizeTrace(modelTrace)
				data := map[string]any{
					"conversation_id": pushEvent.ConversationID,
					"message_id":      pushEvent.MessageID,
					"message": map[string]any{
						"id":          pushEvent.MessageID,
						"content":     pushEvent.Content,
						"sender_type": pushEvent.SenderType,
						"created_at":  pushEvent.CreatedAt,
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
			if adminPayload == nil {
				data := map[string]any{
					"conversation_id": pushEvent.ConversationID,
					"message_id":      pushEvent.MessageID,
					"message": map[string]any{
						"id":          pushEvent.MessageID,
						"content":     pushEvent.Content,
						"sender_type": pushEvent.SenderType,
						"created_at":  pushEvent.CreatedAt,
					},
					"reasoning_trace": pushEvent.ReasoningTrace,
				}
				adminPayload, err = json.Marshal(data)
				if err != nil {
					slog.Error("sse broker: marshal admin payload", "err", err)
					continue
				}
			}
			payload = adminPayload
		}

		event := Event{
			ID:    pushEvent.MessageID,
			Event: "message",
			Data:  string(payload),
		}

		select {
		case sub.Events <- event:
		case <-sub.ctx.Done():
			// Subscriber cancelled
		default:
			// Channel full, unsubscribe slow client
			slog.Warn("sse broker: dropping slow subscriber", "subscriber_id", sub.ID)
			b.Unsubscribe(sub)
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

// Close shuts down the broker
func (b *Broker) Close() {
	b.cancel()
}
