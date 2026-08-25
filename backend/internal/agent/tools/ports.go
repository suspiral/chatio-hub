package tools

import (
	"context"

	"chatio-hub/backend/internal/model"
)

// KnowledgeSearcher 定义知识检索能力接口
// 实现方负责执行混合检索（向量 + 关键词）并过滤相关性
type KnowledgeSearcher interface {
	// Retrieve 检索知识库
	// query: 搜索查询文本
	// topK: 返回结果数量上限
	// 返回: 知识检索结果列表，按相关性降序
	Retrieve(ctx context.Context, query string, topK int) ([]model.SearchResult, error)
}

// HandoffStore 定义转人工所需的存储接口
type HandoffStore interface {
	// UpdateConversationHandoff 更新会话转人工状态
	UpdateConversationHandoff(ctx context.Context, conversationID string, reason string) error

	// CreateHandoffEvent 创建转人工事件记录
	CreateHandoffEvent(ctx context.Context, event model.HandoffEvent) error
}
