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

// HandoffStore 定义转人工所需的原子存储操作。
type HandoffStore interface {
	// RequestHandoff 同时更新会话状态并创建转人工事件。
	RequestHandoff(ctx context.Context, conversationID, requestedBy, reason string) error
}

// KnowledgeDocumentStore 定义知识库文档目录与正文只读访问接口，
// 支持两阶段 Agentic RAG（先看目录或搜片段，再按需精读全文）。
type KnowledgeDocumentStore interface {
	ListDocuments(ctx context.Context, page int, pageSize int, status string) ([]model.Document, int, error)
	GetDocument(ctx context.Context, id string) (*model.Document, error)
}

// ConversationTitleStore 定义会话默认标题的受控更新接口。
type ConversationTitleStore interface {
	UpdateConversationTitleIfDefault(ctx context.Context, conversationID, title string) (bool, error)
}
