package agent

import "context"

// ToolContext 包含创建工具所需的上下文信息
type ToolContext struct {
	ConversationID string // 会话 ID
}

// ToolRegistration 描述一个工具及其调用策略
type ToolRegistration struct {
	Tool              Tool // 工具实例
	MaxCalls          int  // 最大调用次数，<= 0 表示只受全局轮次限制
	ForceFinalOnLimit bool // 达到 MaxCalls 后是否强制结束整个工具阶段（直接生成最终回答）
}

// ToolFactory 负责为每次 Agent 运行创建工具实例
// 每次 Runtime.Run() 都会调用一次 Build()，确保不同会话间工具状态隔离
type ToolFactory interface {
	Build(ToolContext) []ToolRegistration
}

// ReplyStreamObserver 接收最终回答的生命周期事件。
// Runtime 只传递可公开的最终答案文本，不传递推理内容、工具名或工具参数。
// 观察者用于实时展示，因此实现应采用 best-effort 语义，不能阻断模型生成。
type ReplyStreamObserver interface {
	OnStarted(context.Context)
	OnDelta(context.Context, string)
	OnReset(context.Context)
}

// StreamStepEvent 描述一条通过 Eino Callback 采集的实时工具进度事件。
// 只包含工具名、执行状态、耗时和命中数量等结构化摘要，不包含原始参数或隐私内容。
type StreamStepEvent struct {
	StepID      string
	ToolName    string
	Status      string // "running" | "success" | "failed" | "skipped"
	DurationMS  int64
	ResultCount int // >= 0 时表示检索命中条数，-1 表示不适用
}

// StepStreamObserver 是 ReplyStreamObserver 的可选扩展接口，用于接收实时工具执行进度。
type StepStreamObserver interface {
	OnStep(context.Context, StreamStepEvent)
}
