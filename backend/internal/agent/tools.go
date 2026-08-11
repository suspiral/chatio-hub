package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/rag"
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
	return "请求人工客服接管对话。仅适用于：1) 用户明确要求转人工 2) 涉及账户/订单等必须人工操作的敏感事项 3) 已搜索知识库但没有相关资料 4) 用户情绪激动需要人工安抚。产品功能、API、计费、限流、错误码和故障排查问题必须先调用 knowledge_search，不要直接转人工。"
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
	retriever    *rag.Retriever
	contextQuery string
}

func NewKnowledgeSearchTool(retriever *rag.Retriever, contextQuery string) *KnowledgeSearchTool {
	return &KnowledgeSearchTool{retriever: retriever, contextQuery: strings.TrimSpace(contextQuery)}
}

func (t *KnowledgeSearchTool) Name() string {
	return "knowledge_search"
}

func (t *KnowledgeSearchTool) Description() string {
	return "搜索知识库获取相关官方文档片段。产品功能、API 参数、计费价格、限流与 429、错误码、故障排查、知识库、Prompt、Function Calling、MCP、联网搜索等问题都应优先调用。返回结果会标注来源文档与片段，可在回复中引用；只有首轮结果明显缺少关键部分时才换一个更精确的查询补充搜索一次。"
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
	if t.retriever == nil {
		return &ToolResult{Success: false, Content: "知识库检索未配置"}, nil
	}

	// Hybrid retrieval: vector + keyword fused via RRF, with a similarity
	// threshold so irrelevant chunks are filtered out.
	// The model may reduce a precise user question to an overly broad keyword
	// such as a product name. Prefer the original visitor turn so retrieval is
	// deterministic and retains the user's important entities and intent.
	searchQuery := t.contextQuery
	if searchQuery == "" {
		searchQuery = req.Query
	}
	results, err := t.retriever.Retrieve(ctx, searchQuery, 5)
	if err != nil {
		return &ToolResult{Success: false, Content: "知识库搜索失败"}, nil
	}
	if len(results) == 0 {
		return &ToolResult{
			Success: true,
			Content: "未找到相关知识。建议转人工处理或创建工单。",
		}, nil
	}

	// Format with provenance so the model can cite the source document and slice.
	var b strings.Builder
	fmt.Fprintf(&b, "找到 %d 条相关知识片段：\n\n", len(results))
	for i, r := range results {
		section := ""
		if len(r.HeadingPath) > 0 {
			section = " | 章节：" + strings.Join(r.HeadingPath, " > ")
		}
		fmt.Fprintf(&b, "%d. [来源：《%s》%s | 第 %d 段 | 匹配方式：%s]\n%s\n\n",
			i+1, r.DocumentTitle, section, r.ChunkIndex+1, r.Source, r.Content)
	}
	b.WriteString("请在回复中基于以上片段作答,并在合适处引用来源。")
	return &ToolResult{Success: true, Content: b.String()}, nil
}
