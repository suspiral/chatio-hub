package queue

import "chatio-hub/backend/internal/agent"

// MessagePushChannel is the Redis pubsub channel over which new-message
// notifications fan out from the services that produce messages (widget visitor
// path, admin path, worker AI reply path) to the WebSocket subscribers in the
// server process. Defined here — the lowest redis-aware package — so producers
// (service) and consumers (websocket) share a single source of truth instead
// of re-declaring the string in two places and silently drifting apart.
const MessagePushChannel = "chatio.message.push"

// MessagePushEvent is the payload contract for that channel. Both the producer
// (service.PublishMessagePush, which marshals this struct) and the consumer
// (websocket.SubscribeToMessagePush, which unmarshals it) reference this one
// type, so adding a field is a compile-time change on both sides rather than a
// silent zero-value on the consumer.
type MessagePushEvent struct {
	ConversationID string                `json:"conversation_id"`
	MessageID      string                `json:"message_id"`
	Content        string                `json:"content"`
	SenderType     string                `json:"sender_type"`
	CreatedAt      string                `json:"created_at"`
	ReasoningTrace *agent.ReasoningTrace `json:"reasoning_trace,omitempty"`
}
