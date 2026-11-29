package worker

import (
	"context"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/model"
)

// replyTaskEnqueuer 用于重新提交需要重试的 AI 回复任务。
type replyTaskEnqueuer interface {
	EnqueueAIReply(context.Context, messaging.AIReplyTask) error
}

// replyTaskConsumer 用于消费 AI 回复任务。
type replyTaskConsumer interface {
	ConsumeAIReplies(context.Context, string, messaging.AIReplyHandler) error
}

// messagePublisher 用于发布新消息事件。
type messagePublisher interface {
	PublishMessage(context.Context, *model.Message) error
	PublishMessageCompleted(context.Context, string, *model.Message) error
	PublishStreamStarted(context.Context, string, string) error
	PublishStreamStep(context.Context, string, string, messaging.StreamStep) error
	PublishStreamDelta(context.Context, string, string, int, string) error
	PublishStreamReset(context.Context, string, string) error
	PublishStreamFailed(context.Context, string, string) error
}

// agentRunner 定义 Worker 调用 Agent 所需的最小能力。
type agentRunner interface {
	Run(context.Context, agent.RunRequest) (*agent.RunResult, error)
}
