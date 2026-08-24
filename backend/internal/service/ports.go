package service

import (
	"context"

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
