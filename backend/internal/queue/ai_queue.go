package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	AIReplyStream = "ai.reply.requested"
	AIWorkerGroup = "ai-workers"
)

type AIReplyTask struct {
	TaskID         string
	ConversationID string
	MessageID      string
	RetryCount     string
}

type AIQueue struct {
	redis *redis.Client
}

func NewAIQueue(redisClient *redis.Client) *AIQueue {
	return &AIQueue{redis: redisClient}
}

func (q *AIQueue) EnsureGroup(ctx context.Context) error {
	// MkStream lets a fresh Redis instance create the stream lazily on startup.
	// BUSYGROUP is expected after the first server/worker has initialized it.
	err := q.redis.XGroupCreateMkStream(ctx, AIReplyStream, AIWorkerGroup, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return fmt.Errorf("create ai worker group: %w", err)
	}
	return nil
}

func (q *AIQueue) Enqueue(ctx context.Context, task AIReplyTask) error {
	// The stream stores only task references; conversation/message data stays in
	// PostgreSQL so retries always read the latest persisted state.
	_, err := q.redis.XAdd(ctx, &redis.XAddArgs{
		Stream: AIReplyStream,
		Values: map[string]any{
			"task_id":         task.TaskID,
			"conversation_id": task.ConversationID,
			"message_id":      task.MessageID,
			"retry_count":     task.RetryCount,
			"created_at":      time.Now().UTC().Format(time.RFC3339),
		},
	}).Result()
	return err
}

func TaskFromMessage(message redis.XMessage) AIReplyTask {
	return AIReplyTask{
		TaskID:         valueAsString(message.Values["task_id"]),
		ConversationID: valueAsString(message.Values["conversation_id"]),
		MessageID:      valueAsString(message.Values["message_id"]),
		RetryCount:     valueAsString(message.Values["retry_count"]),
	}
}

func valueAsString(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}
