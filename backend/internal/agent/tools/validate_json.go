package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"chatio-hub/backend/internal/agent"
)

const maxJSONContentLength = 32 * 1024

// ValidateJSONSyntaxTool 检查 JSON 文本的语法，不校验具体 API 字段规则。
type ValidateJSONSyntaxTool struct{}

func NewValidateJSONSyntaxTool() *ValidateJSONSyntaxTool {
	return &ValidateJSONSyntaxTool{}
}

func (t *ValidateJSONSyntaxTool) Name() string {
	return "validate_json_syntax"
}

func (t *ValidateJSONSyntaxTool) Description() string {
	return "检查一段 JSON 文本的语法是否合法并返回错误位置。只校验 JSON 语法，不校验 API 必填字段或业务规则。"
}

func (t *ValidateJSONSyntaxTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"content": {
				"type": "string",
				"description": "需要检查的 JSON 原始文本",
				"maxLength": 32768
			}
		},
		"required": ["content"]
	}`)
}

func (t *ValidateJSONSyntaxTool) Execute(_ context.Context, input json.RawMessage) (*agent.ToolResult, error) {
	var req struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &agent.ToolResult{Success: false, Error: "参数解析失败"}, nil
	}

	content := strings.TrimSpace(req.Content)
	if content == "" {
		return &agent.ToolResult{Success: false, Error: "请提供需要检查的 JSON 文本"}, nil
	}
	if len(content) > maxJSONContentLength {
		return &agent.ToolResult{Success: false, Error: "JSON 文本过长"}, nil
	}

	var value any
	if err := json.Unmarshal([]byte(content), &value); err != nil {
		payload := struct {
			Valid  bool   `json:"valid"`
			Error  string `json:"error"`
			Offset int64  `json:"offset,omitempty"`
		}{
			Valid: false,
			Error: err.Error(),
		}
		var syntaxErr *json.SyntaxError
		if errors.As(err, &syntaxErr) {
			payload.Offset = syntaxErr.Offset
		}
		return jsonValidationResult(payload)
	}

	payload := struct {
		Valid bool   `json:"valid"`
		Type  string `json:"type"`
	}{
		Valid: true,
		Type:  jsonValueType(value),
	}
	return jsonValidationResult(payload)
}

func jsonValidationResult(payload any) (*agent.ToolResult, error) {
	content, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("序列化 JSON 校验结果: %w", err)
	}
	return &agent.ToolResult{Success: true, Content: string(content)}, nil
}

func jsonValueType(value any) string {
	switch value.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}
