package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/queue"
)

// PublishMessagePush broadcasts a "new message" event so any WS client
// subscribed to the conversation refetches and sees it immediately. It is
// best-effort: a publish failure is logged but does not break the caller's
// flow, since the message is already persisted and HTTP polling will still
// surface it eventually.
//
// The payload is queue.MessagePushEvent — the same struct the websocket
// consumer unmarshals — so producer and consumer share a compile-time contract
// instead of a free-form map that could drift from the consumer's struct.
func PublishMessagePush(ctx context.Context, rdb *redis.Client, msg *model.Message, trace *agent.ReasoningTrace) {
	if rdb == nil {
		return
	}

	event := queue.MessagePushEvent{
		ConversationID: msg.ConversationID,
		MessageID:      msg.ID,
		Content:        msg.Content,
		SenderType:     msg.SenderType,
		CreatedAt:      msg.CreatedAt.Format(time.RFC3339),
		ReasoningTrace: trace,
	}

	payload, err := json.Marshal(event)
	if err != nil {
		slog.Error("marshal message push event failed",
			"conversation_id", msg.ConversationID,
			"message_id", msg.ID,
			"err", err,
		)
		return
	}

	if err := rdb.Publish(ctx, queue.MessagePushChannel, payload).Err(); err != nil {
		slog.Error("publish message failed",
			"conversation_id", msg.ConversationID,
			"message_id", msg.ID,
			"err", err,
		)
	}
}
