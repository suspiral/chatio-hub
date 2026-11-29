package messaging

import "chatio-hub/backend/internal/model"

type MessageEventType string

const (
	MessageEventCreated   MessageEventType = "message"
	MessageEventStarted   MessageEventType = "message.started"
	MessageEventStep      MessageEventType = "message.step"
	MessageEventDelta     MessageEventType = "message.delta"
	MessageEventReset     MessageEventType = "message.reset"
	MessageEventCompleted MessageEventType = "message.completed"
	MessageEventFailed    MessageEventType = "message.failed"
)

// StreamStep 表示一次流式回复过程中的实时工具执行进度。
type StreamStep struct {
	StepID      string `json:"step_id"`
	ToolName    string `json:"tool_name,omitempty"`
	Title       string `json:"title,omitempty"`
	Status      string `json:"status"` // running | success | failed | skipped
	Summary     string `json:"summary,omitempty"`
	DurationMS  int64  `json:"duration_ms,omitempty"`
	ResultCount int    `json:"result_count,omitempty"`
}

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
	Step           *StreamStep           `json:"step,omitempty"`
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
