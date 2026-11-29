package tools

import (
	"chatio-hub/backend/internal/agent"
)

// Factory 是具体的工具工厂实现
// 持有创建工具所需的所有依赖
type Factory struct {
	handoffStore  HandoffStore
	searcher      KnowledgeSearcher
	documentStore KnowledgeDocumentStore
	titleStore    ConversationTitleStore
}

// FactoryOption 配置工具工厂的可选扩展能力。
type FactoryOption func(*Factory)

// WithDocumentStore 注入知识库文档目录与全文读取能力。
func WithDocumentStore(store KnowledgeDocumentStore) FactoryOption {
	return func(f *Factory) {
		f.documentStore = store
	}
}

// WithTitleStore 注入会话标题更新能力。
func WithTitleStore(store ConversationTitleStore) FactoryOption {
	return func(f *Factory) {
		f.titleStore = store
	}
}

// NewFactory 创建工具工厂
func NewFactory(handoffStore HandoffStore, searcher KnowledgeSearcher, opts ...FactoryOption) *Factory {
	f := &Factory{
		handoffStore: handoffStore,
		searcher:     searcher,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(f)
		}
	}
	return f
}

// Build 为每次 Agent 运行创建新的工具实例
// 每个工具携带本次会话的上下文，确保不同会话间状态隔离
func (f *Factory) Build(ctx agent.ToolContext) []agent.ToolRegistration {
	regs := []agent.ToolRegistration{
		{
			Tool:              NewHandoffTool(f.handoffStore, ctx.ConversationID),
			MaxCalls:          1,    // 转人工只应调用一次
			ForceFinalOnLimit: true, // 调用后立即结束工具阶段，直接生成移交说明
		},
		{
			Tool:              NewKnowledgeSearchTool(f.searcher),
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

	if f.documentStore != nil {
		regs = append(regs,
			agent.ToolRegistration{
				Tool:     NewKnowledgeListDocumentsTool(f.documentStore),
				MaxCalls: 1,
			},
			agent.ToolRegistration{
				Tool:     NewKnowledgeReadDocumentTool(f.documentStore),
				MaxCalls: 2,
			},
		)
	}
	if f.titleStore != nil {
		regs = append(regs, agent.ToolRegistration{
			Tool:     NewUpdateConversationTitleTool(f.titleStore, ctx.ConversationID),
			MaxCalls: 1,
		})
	}

	return regs
}
