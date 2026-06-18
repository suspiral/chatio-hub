package agent

import (
	"context"
	"encoding/json"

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
