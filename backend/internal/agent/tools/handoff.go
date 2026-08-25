package tools

import (
	"context"
	"encoding/json"
	"strings"

	"chatio-hub/backend/internal/agent"
)

// HandoffTool 请求人工客服接管工具
type HandoffTool struct {
	store          HandoffStore
	conversationID string
}

func NewHandoffTool(store HandoffStore, conversationID string) *HandoffTool {
	return &HandoffTool{
		store:          store,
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

func (t *HandoffTool) Execute(ctx context.Context, input json.RawMessage) (*agent.ToolResult, error) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &agent.ToolResult{Success: false, Error: "参数解析失败"}, nil
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return &agent.ToolResult{Success: false, Error: "请提供转人工原因"}, nil
	}
	if t.store == nil {
		return &agent.ToolResult{Success: false, Error: "转人工服务未配置"}, nil
	}

	// 会话状态和转人工事件由存储层在同一事务内写入。
	if err := t.store.RequestHandoff(ctx, t.conversationID, "ai", reason); err != nil {
		return &agent.ToolResult{Success: false, Error: err.Error()}, nil
	}

	return &agent.ToolResult{
		Success: true,
		Content: "已请求人工客服接管，请稍候。客服看到后会尽快处理您的问题。",
		Metadata: map[string]any{
			"handoff_reason": reason,
		},
	}, nil
}
