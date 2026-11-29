package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/model"
)

const (
	maxListDocumentsLimit = 20
	maxReadDocumentRunes  = 6000
)

// KnowledgeListDocumentsTool 列出知识库已就绪的文档清单，帮助 Agent 了解知识覆盖范围。
type KnowledgeListDocumentsTool struct {
	store KnowledgeDocumentStore
}

func NewKnowledgeListDocumentsTool(store KnowledgeDocumentStore) *KnowledgeListDocumentsTool {
	return &KnowledgeListDocumentsTool{store: store}
}

func (t *KnowledgeListDocumentsTool) Name() string {
	return "knowledge_list_documents"
}

func (t *KnowledgeListDocumentsTool) Description() string {
	return "查看当前知识库中已就绪的文档清单（含文档 ID、标题和片段数）。当用户询问“知识库有哪些文档/支持哪些主题”，或想先定位某篇完整文档再精读时调用。"
}

func (t *KnowledgeListDocumentsTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"keyword": {
				"type": "string",
				"description": "可选：按文档标题过滤的关键词"
			},
			"limit": {
				"type": "integer",
				"description": "可选：最多返回的文档数量（1-20，默认 10）"
			}
		}
	}`)
}

func (t *KnowledgeListDocumentsTool) Execute(ctx context.Context, input json.RawMessage) (*agent.ToolResult, error) {
	if t.store == nil {
		return &agent.ToolResult{Success: false, Error: "知识库文档存储未配置"}, nil
	}

	var req struct {
		Keyword string `json:"keyword"`
		Limit   int    `json:"limit"`
	}
	if len(strings.TrimSpace(string(input))) > 0 {
		if err := json.Unmarshal(input, &req); err != nil {
			return &agent.ToolResult{Success: false, Error: "参数解析失败"}, nil
		}
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > maxListDocumentsLimit {
		limit = maxListDocumentsLimit
	}

	docs, total, err := t.store.ListDocuments(ctx, 1, maxListDocumentsLimit, "indexed")
	if err != nil {
		return &agent.ToolResult{Success: false, Error: "查询知识库目录失败"}, nil
	}

	keyword := strings.ToLower(strings.TrimSpace(req.Keyword))
	filtered := make([]model.Document, 0, len(docs))
	for _, doc := range docs {
		if keyword != "" && !strings.Contains(strings.ToLower(doc.Title), keyword) {
			continue
		}
		filtered = append(filtered, doc)
		if len(filtered) >= limit {
			break
		}
	}

	if len(filtered) == 0 {
		return &agent.ToolResult{
			Success: true,
			Content: "当前知识库中没有匹配的已就绪文档。",
			Metadata: map[string]any{
				"document_count": 0,
				"total_ready":    total,
			},
		}, nil
	}

	var b strings.Builder
	fmt.Fprintf(&b, "知识库共有 %d 篇已就绪文档，本次列出 %d 篇：\n\n", total, len(filtered))
	for i, doc := range filtered {
		fmt.Fprintf(&b, "%d. 《%s》 | 文档ID：%s | 片段数：%d\n", i+1, doc.Title, doc.ID, doc.ChunkCount)
	}
	b.WriteString("\n如需查看某篇文档的完整上下文，可传入文档 ID 调用 knowledge_read_document。")

	return &agent.ToolResult{
		Success: true,
		Content: b.String(),
		Metadata: map[string]any{
			"document_count": len(filtered),
			"total_ready":    total,
		},
	}, nil
}

// KnowledgeReadDocumentTool 按文档 ID 读取知识库完整正文或指定偏移片段，实现两阶段 Agentic RAG。
type KnowledgeReadDocumentTool struct {
	store KnowledgeDocumentStore
}

func NewKnowledgeReadDocumentTool(store KnowledgeDocumentStore) *KnowledgeReadDocumentTool {
	return &KnowledgeReadDocumentTool{store: store}
}

func (t *KnowledgeReadDocumentTool) Name() string {
	return "knowledge_read_document"
}

func (t *KnowledgeReadDocumentTool) Description() string {
	return "按文档 ID 精读知识库中某篇文档的完整正文（支持 offset 续读）。当 knowledge_search 返回的片段信息不完整（例如缺少完整步骤、参数表或上下文）时调用。"
}

func (t *KnowledgeReadDocumentTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"document_id": {
				"type": "string",
				"description": "从 knowledge_search 或 knowledge_list_documents 获取的文档 ID"
			},
			"offset": {
				"type": "integer",
				"description": "可选：字符起始偏移量（默认 0，用于续读长文档）"
			}
		},
		"required": ["document_id"]
	}`)
}

func (t *KnowledgeReadDocumentTool) Execute(ctx context.Context, input json.RawMessage) (*agent.ToolResult, error) {
	if t.store == nil {
		return &agent.ToolResult{Success: false, Error: "知识库文档存储未配置"}, nil
	}

	var req struct {
		DocumentID string `json:"document_id"`
		Offset     int    `json:"offset"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &agent.ToolResult{Success: false, Error: "参数解析失败"}, nil
	}
	docID := strings.TrimSpace(req.DocumentID)
	if docID == "" {
		return &agent.ToolResult{Success: false, Error: "请提供 document_id"}, nil
	}
	if req.Offset < 0 {
		return &agent.ToolResult{Success: false, Error: "offset 不能为负数"}, nil
	}

	doc, err := t.store.GetDocument(ctx, docID)
	if err != nil || doc == nil {
		return &agent.ToolResult{Success: false, Error: "未找到对应的知识库文档"}, nil
	}
	if doc.Status != "indexed" && doc.Status != "ready" {
		return &agent.ToolResult{Success: false, Error: "该文档尚未完成索引，暂不可读取"}, nil
	}

	runes := []rune(doc.Content)
	totalRunes := len(runes)
	if req.Offset >= totalRunes {
		return &agent.ToolResult{
			Success: true,
			Content: fmt.Sprintf("《%s》已读到末尾（总长度 %d 字符）。", doc.Title, totalRunes),
			Metadata: map[string]any{
				"document_id": doc.ID,
				"total_runes": totalRunes,
				"truncated":   false,
			},
		}, nil
	}

	end := req.Offset + maxReadDocumentRunes
	truncated := false
	if end < totalRunes {
		truncated = true
	} else {
		end = totalRunes
	}
	excerpt := string(runes[req.Offset:end])

	var b strings.Builder
	fmt.Fprintf(&b, "文档：《%s》（ID：%s，范围：%d-%d / %d 字符）\n\n%s",
		doc.Title, doc.ID, req.Offset, end, totalRunes, excerpt)
	if truncated {
		fmt.Fprintf(&b, "\n\n[正文已截断，如需继续阅读剩余内容，可传入 offset=%d 再次调用]", end)
	}

	return &agent.ToolResult{
		Success: true,
		Content: b.String(),
		Metadata: map[string]any{
			"document_id": doc.ID,
			"total_runes": totalRunes,
			"read_runes":  utf8.RuneCountInString(excerpt),
			"truncated":   truncated,
		},
	}, nil
}
