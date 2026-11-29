package tools

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"chatio-hub/backend/internal/agent"
)

const (
	minConversationTitleRunes = 2
	maxConversationTitleRunes = 24
)

// UpdateConversationTitleTool 让 Agent 在识别出访客明确诉求后，自动把默认“新会话”标题更新为简洁摘要。
type UpdateConversationTitleTool struct {
	store          ConversationTitleStore
	conversationID string
}

func NewUpdateConversationTitleTool(store ConversationTitleStore, conversationID string) *UpdateConversationTitleTool {
	return &UpdateConversationTitleTool{
		store:          store,
		conversationID: conversationID,
	}
}

func (t *UpdateConversationTitleTool) Name() string {
	return "update_conversation_title"
}

func (t *UpdateConversationTitleTool) Description() string {
	return "为当前会话提炼一个简洁准确的主题标题（2-24字，例如“Docker 部署排查”或“API 限流说明”）。仅当用户提出了具体问题且需要归档主题时调用一次，不要在纯寒暄时调用。"
}

func (t *UpdateConversationTitleTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"title": {
				"type": "string",
				"description": "简洁准确的会话标题（2-24字，不含换行和标点堆砌）"
			}
		},
		"required": ["title"]
	}`)
}

func (t *UpdateConversationTitleTool) Execute(ctx context.Context, input json.RawMessage) (*agent.ToolResult, error) {
	if t.store == nil {
		return &agent.ToolResult{Success: false, Error: "会话标题存储未配置"}, nil
	}

	var req struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &agent.ToolResult{Success: false, Error: "参数解析失败"}, nil
	}

	title := normalizeConversationTitle(req.Title)
	runeCount := utf8.RuneCountInString(title)
	if runeCount < minConversationTitleRunes {
		return &agent.ToolResult{Success: false, Error: "标题过短，请提供至少 2 个字的主题摘要"}, nil
	}
	if runeCount > maxConversationTitleRunes {
		title = string([]rune(title)[:maxConversationTitleRunes])
	}

	updated, err := t.store.UpdateConversationTitleIfDefault(ctx, t.conversationID, title)
	if err != nil {
		return &agent.ToolResult{Success: false, Error: "更新会话标题失败"}, nil
	}
	if !updated {
		return &agent.ToolResult{
			Success: true,
			Content: "会话已有自定义标题，保留原标题不变。",
			Metadata: map[string]any{
				"updated": false,
			},
		}, nil
	}

	return &agent.ToolResult{
		Success: true,
		Content: "已将会话标题更新为：" + title,
		Metadata: map[string]any{
			"updated": true,
			"title":   title,
		},
	}, nil
}

func normalizeConversationTitle(raw string) string {
	fields := strings.Fields(raw)
	title := strings.Join(fields, " ")
	return strings.Trim(title, `"'“”‘’《》【】[]()（）:：;；,.，。`)
}
