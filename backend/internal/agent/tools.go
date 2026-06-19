package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/repository"
)

type HandoffTool struct {
	repos          *repository.Repository
	conversationID string
}

func NewHandoffTool(repos *repository.Repository, conversationID string) *HandoffTool {
	return &HandoffTool{
		repos:          repos,
		conversationID: conversationID,
	}
}

func (t *HandoffTool) Name() string {
	return "request_human_handoff"
}

func (t *HandoffTool) Description() string {
	return "请求人工客服接管对话。适用场景：1) 用户明确要求转人工 2) 问题超出知识库范围 3) 涉及账户/订单等敏感操作 4) 用户情绪激动需要人工安抚"
}

func (t *HandoffTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"reason": {
				"type": "string",
				"description": "接管原因（用户明确要求/问题复杂/需要人工处理等）"
			}
		},
		"required": ["reason"]
	}`)
}

func (t *HandoffTool) Execute(ctx context.Context, input json.RawMessage) (*ToolResult, error) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &ToolResult{Success: false, Error: "参数解析失败"}, nil
	}

	if err := t.repos.UpdateConversationHandoff(ctx, t.conversationID, req.Reason); err != nil {
		return &ToolResult{Success: false, Error: err.Error()}, nil
	}

	event := model.HandoffEvent{
		ConversationID: t.conversationID,
		RequestedBy:    "ai",
		Reason:         req.Reason,
		Status:         "requested",
	}
	if err := t.repos.CreateHandoffEvent(ctx, event); err != nil {
		return &ToolResult{Success: false, Error: err.Error()}, nil
	}

	return &ToolResult{
		Success: true,
		Content: "已请求人工客服接管，请稍候。客服看到后会尽快处理您的问题。",
	}, nil
}

type TicketTool struct {
	repos          *repository.Repository
	conversationID string
}

func NewTicketTool(repos *repository.Repository, conversationID string) *TicketTool {
	return &TicketTool{repos: repos, conversationID: conversationID}
}

func (t *TicketTool) Name() string {
	return "create_ticket"
}

func (t *TicketTool) Description() string {
	return "创建工单以跟进复杂问题。适用场景：1) 需要查询订单/账户等后台数据 2) 复杂问题需要专人跟进 3) 用户投诉或特殊请求。"
}

func (t *TicketTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"title": {
				"type": "string",
				"description": "工单标题，简洁描述问题"
			},
			"category": {
				"type": "string",
				"enum": ["order", "refund", "complaint", "technical", "other"],
				"description": "工单分类"
			},
			"priority": {
				"type": "string",
				"enum": ["low", "normal", "high", "urgent"],
				"description": "优先级，默认 normal"
			},
			"description": {
				"type": "string",
				"description": "详细描述（可选）"
			}
		},
		"required": ["title", "category"]
	}`)
}

func (t *TicketTool) Execute(ctx context.Context, input json.RawMessage) (*ToolResult, error) {
	var req struct {
		Title       string `json:"title"`
		Category    string `json:"category"`
		Priority    string `json:"priority"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &ToolResult{Success: false, Content: "参数解析失败"}, err
	}

	if req.Priority == "" {
		req.Priority = model.TicketPriorityNormal
	}

	ticket := model.Ticket{
		ConversationID: &t.conversationID,
		Title:          req.Title,
		Description:    req.Description,
		Category:       req.Category,
		Priority:       req.Priority,
		Status:         model.TicketStatusOpen,
		CreatedBy:      "ai",
	}

	created, err := t.repos.CreateTicket(ctx, ticket)
	if err != nil {
		return &ToolResult{Success: false, Content: "工单创建失败"}, err
	}

	return &ToolResult{
		Success: true,
		Content: fmt.Sprintf("已创建工单 %s，客服团队会尽快跟进处理。", created.TicketNumber),
	}, nil
}

type KnowledgeSearchTool struct {
	repos           *repository.Repository
	embeddingClient *embedding.JinaEmbedding
}

func NewKnowledgeSearchTool(repos *repository.Repository, embeddingClient *embedding.JinaEmbedding) *KnowledgeSearchTool {
	return &KnowledgeSearchTool{
		repos:           repos,
		embeddingClient: embeddingClient,
	}
}

func (t *KnowledgeSearchTool) Name() string {
	return "knowledge_search"
}

func (t *KnowledgeSearchTool) Description() string {
	return "搜索知识库获取相关FAQ。适用场景：1) 用户询问产品/服务相关问题 2) 需要查询政策/规则 3) 常见问题解答。"
}

func (t *KnowledgeSearchTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"query": {
				"type": "string",
				"description": "搜索关键词或问题描述"
			}
		},
		"required": ["query"]
	}`)
}

func (t *KnowledgeSearchTool) Execute(ctx context.Context, input json.RawMessage) (*ToolResult, error) {
	var req struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &ToolResult{Success: false, Content: "参数解析失败"}, nil
	}

	if req.Query == "" {
		return &ToolResult{Success: false, Content: "请提供搜索关键词"}, nil
	}

	var faqs []model.FAQ
	var searchMethod string
	var err error

	// Try vector search if embedding client available
	if t.embeddingClient != nil {
		vec, embErr := t.embeddingClient.Embed(ctx, req.Query)
		if embErr == nil {
			faqs, err = t.repos.SearchFAQsByVector(ctx, vec, 3)
			searchMethod = "vector"
		}
	}

	// Fallback to keyword search
	if searchMethod == "" || err != nil {
		faqs, err = t.repos.SearchFAQs(ctx, req.Query, 3)
		searchMethod = "keyword"
	}

	if err != nil {
		return &ToolResult{Success: false, Content: "知识库搜索失败"}, nil
	}

	if len(faqs) == 0 {
		return &ToolResult{
			Success: true,
			Content: "未找到相关FAQ，建议转人工处理或创建工单。",
		}, nil
	}

	// Format results
	var content string
	content = fmt.Sprintf("找到 %d 条相关FAQ（%s搜索）：\n\n", len(faqs), searchMethod)
	for i, faq := range faqs {
		content += fmt.Sprintf("%d. Q: %s\n   A: %s\n\n", i+1, faq.Question, faq.Answer)
	}

	return &ToolResult{
		Success: true,
		Content: content,
	}, nil
}
