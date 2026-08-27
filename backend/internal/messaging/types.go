package messaging

import "chatio-hub/backend/internal/model"

type MessageEventType string

const (
	MessageEventCreated   MessageEventType = "message"
	MessageEventStarted   MessageEventType = "message.started"
	MessageEventDelta     MessageEventType = "message.delta"
	MessageEventReset     MessageEventType = "message.reset"
	MessageEventCompleted MessageEventType = "message.completed"
	MessageEventFailed    MessageEventType = "message.failed"
)

// AIReplyTask 表示一个待处理的 AI 回复任务
type AIReplyTask struct {
	TaskID         string
	ConversationID string
	MessageID      string
	RetryCount     string
}

// MessageEvent 表示一个新消息事件，用于实时推送
type MessageEvent struct {
	Type           MessageEventType      `json:"type,omitempty"`
	ConversationID string                `json:"conversation_id"`
	StreamID       string                `json:"stream_id,omitempty"`
	Sequence       int                   `json:"sequence,omitempty"`
	Delta          string                `json:"delta,omitempty"`
	ErrorCode      string                `json:"error_code,omitempty"`
	MessageID      string                `json:"message_id,omitempty"`
	Content        string                `json:"content,omitempty"`
	SenderType     string                `json:"sender_type,omitempty"`
	CreatedAt      string                `json:"created_at,omitempty"`
	ReasoningTrace *model.ReasoningTrace `json:"reasoning_trace,omitempty"`
}

// delivery 封装一次任务投递（内部使用，不导出）
type delivery struct {
	id   string
	task AIReplyTask
}
