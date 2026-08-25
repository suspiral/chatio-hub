package service

import (
	"context"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/model"
)

// 这些接口由使用方定义，遵循 Go 的"接口分离"习惯
// 各 Service 只持有自己需要的接口，而非一个巨大的统一接口

// replyTaskEnqueuer 用于提交 AI 回复任务
type replyTaskEnqueuer interface {
	EnqueueAIReply(context.Context, messaging.AIReplyTask) error
}

// replyTaskConsumer 用于消费 AI 回复任务
type replyTaskConsumer interface {
	ConsumeAIReplies(context.Context, string, messaging.AIReplyHandler) error
}

// messagePublisher 用于发布新消息事件
type messagePublisher interface {
	PublishMessage(context.Context, *model.Message) error
}

// agentRunner 定义 Agent 运行能力接口
// 由 WorkerService 使用，隔离具体实现
type agentRunner interface {
	Run(ctx context.Context, req agent.RunRequest) (*agent.RunResult, error)
}
