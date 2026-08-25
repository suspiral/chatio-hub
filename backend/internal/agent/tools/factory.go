package tools

import (
	"chatio-hub/backend/internal/agent"
)

// Factory 是具体的工具工厂实现
// 持有创建工具所需的所有依赖
type Factory struct {
	handoffStore HandoffStore
	searcher     KnowledgeSearcher
}

// NewFactory 创建工具工厂
func NewFactory(handoffStore HandoffStore, searcher KnowledgeSearcher) *Factory {
	return &Factory{
		handoffStore: handoffStore,
		searcher:     searcher,
	}
}

// Build 为每次 Agent 运行创建新的工具实例
// 每个工具携带本次会话的上下文，确保不同会话间状态隔离
func (f *Factory) Build(ctx agent.ToolContext) []agent.ToolRegistration {
	return []agent.ToolRegistration{
		{
			Tool:              NewHandoffTool(f.handoffStore, ctx.ConversationID),
			MaxCalls:          1,    // 转人工只应调用一次
			ForceFinalOnLimit: true, // 调用后立即结束工具阶段，直接生成移交说明
		},
		{
			Tool:              NewKnowledgeSearchTool(f.searcher, ctx.VisitorQuery),
			MaxCalls:          2,     // 知识检索最多 2 次：首次搜索 + 可选的补充搜索
			ForceFinalOnLimit: false, // 达到次数限制后只禁用此工具，不影响其他工具
		},
		{
			Tool:     NewCurrentTimeTool(),
			MaxCalls: 1,
		},
		{
			Tool:     NewCalculatorTool(),
			MaxCalls: 3,
		},
		{
			Tool:     NewValidateJSONSyntaxTool(),
			MaxCalls: 2,
		},
	}
}
