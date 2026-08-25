package agent

import (
	"context"
	"encoding/json"
	"fmt"
)

type ToolRegistry struct {
	tools             map[string]Tool
	maxCalls          map[string]int  // 每个工具的最大调用次数限制
	forceFinalOnLimit map[string]bool // 达到限制后是否强制结束工具阶段
}

func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools:             make(map[string]Tool),
		maxCalls:          make(map[string]int),
		forceFinalOnLimit: make(map[string]bool),
	}
}

// Register 注册工具及其调用策略
// 返回错误：工具为 nil、工具名重复
func (r *ToolRegistry) Register(reg ToolRegistration) error {
	if reg.Tool == nil {
		return fmt.Errorf("cannot register nil tool")
	}

	name := reg.Tool.Name()
	if _, exists := r.tools[name]; exists {
		return fmt.Errorf("tool already registered: %s", name)
	}

	r.tools[name] = reg.Tool
	if reg.MaxCalls > 0 {
		r.maxCalls[name] = reg.MaxCalls
	}
	if reg.ForceFinalOnLimit {
		r.forceFinalOnLimit[name] = true
	}

	return nil
}

// GetMaxCalls 获取指定工具的最大调用次数
// 返回 0 表示只受全局轮次限制
func (r *ToolRegistry) GetMaxCalls(toolName string) int {
	return r.maxCalls[toolName]
}

// ShouldForceFinal 检查工具达到调用上限后是否应强制结束工具阶段
func (r *ToolRegistry) ShouldForceFinal(toolName string) bool {
	return r.forceFinalOnLimit[toolName]
}

func (r *ToolRegistry) Get(name string) (Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

func (r *ToolRegistry) List() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

func (r *ToolRegistry) ToOpenAITools() []map[string]interface{} {
	tools := make([]map[string]interface{}, 0, len(r.tools))
	for _, tool := range r.tools {
		var schema map[string]interface{}
		json.Unmarshal(tool.Schema(), &schema)
		tools = append(tools, map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        tool.Name(),
				"description": tool.Description(),
				"parameters":  schema,
			},
		})
	}
	return tools
}

func (r *ToolRegistry) Execute(ctx context.Context, name string, input json.RawMessage) (*ToolResult, error) {
	tool, ok := r.Get(name)
	if !ok {
		return nil, fmt.Errorf("tool not found: %s", name)
	}
	return tool.Execute(ctx, input)
}
