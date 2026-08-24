package messaging

import "chatio-hub/backend/internal/model"

// AIReplyTask 表示一个待处理的 AI 回复任务
type AIReplyTask struct {
	TaskID         string
	ConversationID string
	MessageID      string
	RetryCount     string
}

// MessageEvent 表示一个新消息事件，用于实时推送
type MessageEvent struct {
	ConversationID string                `json:"conversation_id"`
	MessageID      string                `json:"message_id"`
	Content        string                `json:"content"`
	SenderType     string                `json:"sender_type"`
	CreatedAt      string                `json:"created_at"`
	ReasoningTrace *model.ReasoningTrace `json:"reasoning_trace,omitempty"`
}

// delivery 封装一次任务投递（内部使用，不导出）
type delivery struct {
	id   string
	task AIReplyTask
}
