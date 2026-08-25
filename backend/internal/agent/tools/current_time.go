package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // 在精简容器中内置 IANA 时区数据库

	"chatio-hub/backend/internal/agent"
)

// CurrentTimeTool 获取指定时区的当前时间。
type CurrentTimeTool struct {
	now func() time.Time
}

func NewCurrentTimeTool() *CurrentTimeTool {
	return &CurrentTimeTool{now: time.Now}
}

func (t *CurrentTimeTool) Name() string {
	return "get_current_time"
}

func (t *CurrentTimeTool) Description() string {
	return "获取指定 IANA 时区的当前日期和时间。涉及当前时间、日期或跨时区换算时调用。"
}

func (t *CurrentTimeTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"timezone": {
				"type": "string",
				"description": "IANA 时区名称，例如 Asia/Shanghai、UTC、America/New_York"
			}
		},
		"required": ["timezone"]
	}`)
}

func (t *CurrentTimeTool) Execute(_ context.Context, input json.RawMessage) (*agent.ToolResult, error) {
	var req struct {
		Timezone string `json:"timezone"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &agent.ToolResult{Success: false, Error: "参数解析失败"}, nil
	}

	timezone := strings.TrimSpace(req.Timezone)
	if timezone == "" {
		return &agent.ToolResult{Success: false, Error: "请提供 IANA 时区名称"}, nil
	}

	location, err := time.LoadLocation(timezone)
	if err != nil {
		return &agent.ToolResult{Success: false, Error: fmt.Sprintf("无效时区: %s", timezone)}, nil
	}

	now := time.Now
	if t.now != nil {
		now = t.now
	}
	current := now().In(location)
	payload := struct {
		Datetime string `json:"datetime"`
		Timezone string `json:"timezone"`
	}{
		Datetime: current.Format("2006-01-02 15:04:05"),
		Timezone: timezone,
	}
	content, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("序列化当前时间: %w", err)
	}

	return &agent.ToolResult{Success: true, Content: string(content)}, nil
}
