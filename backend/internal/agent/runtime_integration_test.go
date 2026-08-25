package agent

import (
	"context"
	"encoding/json"
	"testing"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/model"
)

// fakeProvider 模拟 AI 供应商，用于测试
type fakeProvider struct {
	responses       []fakeResponse
	callIndex       int
	receivedTools   [][]string     // 记录每轮收到的工具名称列表
	receivedHistory [][]ai.Message // 记录每轮收到的对话历史
}

type fakeResponse struct {
	content   string
	toolCalls []ai.ToolCall
}

func (f *fakeProvider) GenerateReply(ctx context.Context, req ai.GenerateReplyRequest) (*ai.GenerateReplyResponse, error) {
	f.receivedHistory = append(f.receivedHistory, append([]ai.Message(nil), req.History...))

	// 记录本轮可用工具
	toolNames := make([]string, 0, len(req.Tools))
	for _, tool := range req.Tools {
		if fn, ok := tool["function"].(map[string]interface{}); ok {
			if name, ok := fn["name"].(string); ok {
				toolNames = append(toolNames, name)
			}
		}
	}
	f.receivedTools = append(f.receivedTools, toolNames)

	if f.callIndex >= len(f.responses) {
		return &ai.GenerateReplyResponse{
			Content:      "最终回答",
			InputTokens:  100,
			OutputTokens: 50,
		}, nil
	}

	resp := f.responses[f.callIndex]
	f.callIndex++

	return &ai.GenerateReplyResponse{
		Content:      resp.content,
		ToolCalls:    resp.toolCalls,
		InputTokens:  100,
		OutputTokens: 50,
	}, nil
}

// failedTool 返回 ToolResult.Error，用于验证错误能传入模型和执行轨迹。
type failedTool struct{}

func (t *failedTool) Name() string            { return "failed_tool" }
func (t *failedTool) Description() string     { return "test failed tool" }
func (t *failedTool) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (t *failedTool) Execute(context.Context, json.RawMessage) (*ToolResult, error) {
	return &ToolResult{Success: false, Error: "工具业务失败"}, nil
}

// fakeToolFactory 模拟工具工厂
type fakeToolFactory struct {
	tools []ToolRegistration
}

func (f *fakeToolFactory) Build(ctx ToolContext) []ToolRegistration {
	return f.tools
}

// countingTool 记录调用次数的测试工具
type countingTool struct {
	name      string
	callCount *int
}

func (c *countingTool) Name() string        { return c.name }
func (c *countingTool) Description() string { return "test tool" }
func (c *countingTool) Schema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{}}`)
}

func (c *countingTool) Execute(ctx context.Context, input json.RawMessage) (*ToolResult, error) {
	*c.callCount++
	return &ToolResult{
		Success: true,
		Content: "执行成功",
	}, nil
}

func TestRuntimeWithFakeProviderAndFactory(t *testing.T) {
	// 准备测试数据
	toolACount := 0
	toolBCount := 0

	provider := &fakeProvider{
		responses: []fakeResponse{
			{
				content: "",
				toolCalls: []ai.ToolCall{
					{ID: "call-1", Name: "tool_a", Arguments: json.RawMessage(`{}`)},
				},
			},
		},
	}

	factory := &fakeToolFactory{
		tools: []ToolRegistration{
			{
				Tool:              &countingTool{name: "tool_a", callCount: &toolACount},
				MaxCalls:          2,
				ForceFinalOnLimit: false,
			},
			{
				Tool:              &countingTool{name: "tool_b", callCount: &toolBCount},
				MaxCalls:          1,
				ForceFinalOnLimit: true,
			},
		},
	}

	runtime := NewRuntime(provider, factory)

	// 执行
	result, err := runtime.Run(context.Background(), RunRequest{
		ConversationID: "test-conv",
		CurrentMessage: model.Message{
			ID:      "test-msg",
			Content: "测试问题",
		},
		RecentMessages: []model.Message{},
		AIProviderSettings: model.AIProviderSettings{
			ProviderType: "test",
			Model:        "test-model",
		},
	})

	// 验证
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if result.Reply != "最终回答" {
		t.Errorf("unexpected reply: %s", result.Reply)
	}
	if toolACount != 1 {
		t.Errorf("tool_a called %d times, want 1", toolACount)
	}
	if toolBCount != 0 {
		t.Errorf("tool_b called %d times, want 0", toolBCount)
	}
}

func TestRuntimePassesToolResultErrorToModelAndTrace(t *testing.T) {
	provider := &fakeProvider{
		responses: []fakeResponse{
			{toolCalls: []ai.ToolCall{{ID: "call-error", Name: "failed_tool", Arguments: json.RawMessage(`{}`)}}},
		},
	}
	factory := &fakeToolFactory{
		tools: []ToolRegistration{{Tool: &failedTool{}, MaxCalls: 1}},
	}
	runtime := NewRuntime(provider, factory)

	result, err := runtime.Run(context.Background(), RunRequest{
		ConversationID: "test-conv",
		CurrentMessage: model.Message{ID: "test-msg", Content: "测试错误工具"},
		AIProviderSettings: model.AIProviderSettings{
			ProviderType: "test",
			Model:        "test-model",
		},
	})
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if len(provider.receivedHistory) < 2 {
		t.Fatalf("received history rounds = %d, want at least 2", len(provider.receivedHistory))
	}

	var toolMessage string
	for _, message := range provider.receivedHistory[1] {
		if message.Role == "tool" {
			toolMessage = message.Content
			break
		}
	}
	if toolMessage != "error: 工具业务失败" {
		t.Fatalf("tool message = %q", toolMessage)
	}
	if len(result.ToolCalls) != 1 || result.ToolCalls[0].Error != "工具业务失败" {
		t.Fatalf("tool calls = %+v", result.ToolCalls)
	}

	foundTraceError := false
	for _, step := range result.ReasoningTrace.Steps {
		if step.Type == "tool" && step.Content == "工具业务失败" {
			foundTraceError = true
			break
		}
	}
	if !foundTraceError {
		t.Fatalf("reasoning trace does not contain tool error: %+v", result.ReasoningTrace.Steps)
	}
}

func TestMaxCallsOnlyDisablesCurrentTool(t *testing.T) {
	toolACount := 0
	toolBCount := 0

	provider := &fakeProvider{
		responses: []fakeResponse{
			// 第一轮：调用 tool_a
			{toolCalls: []ai.ToolCall{{ID: "1", Name: "tool_a", Arguments: json.RawMessage(`{}`)}}},
			// 第二轮：再次调用 tool_a（达到上限）
			{toolCalls: []ai.ToolCall{{ID: "2", Name: "tool_a", Arguments: json.RawMessage(`{"x":1}`)}}},
			// 第三轮：tool_a 应该被移除，但 tool_b 仍可用
			{toolCalls: []ai.ToolCall{{ID: "3", Name: "tool_b", Arguments: json.RawMessage(`{}`)}}},
		},
	}

	factory := &fakeToolFactory{
		tools: []ToolRegistration{
			{
				Tool:              &countingTool{name: "tool_a", callCount: &toolACount},
				MaxCalls:          2,
				ForceFinalOnLimit: false, // 不强制结束
			},
			{
				Tool:              &countingTool{name: "tool_b", callCount: &toolBCount},
				MaxCalls:          0, // 无限制
				ForceFinalOnLimit: false,
			},
		},
	}

	runtime := NewRuntime(provider, factory)

	result, err := runtime.Run(context.Background(), RunRequest{
		ConversationID: "test-conv",
		CurrentMessage: model.Message{ID: "test-msg", Content: "测试"},
		RecentMessages: []model.Message{},
		AIProviderSettings: model.AIProviderSettings{
			ProviderType: "test",
			Model:        "test-model",
		},
	})

	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}

	// tool_a 应该被调用 2 次（达到上限）
	if toolACount != 2 {
		t.Errorf("tool_a called %d times, want 2", toolACount)
	}

	// tool_b 应该在 tool_a 耗尽后仍然可以调用
	if toolBCount != 1 {
		t.Errorf("tool_b called %d times, want 1 (should still be available after tool_a exhausted)", toolBCount)
	}

	// 验证工具列表变化
	if len(provider.receivedTools) < 4 {
		t.Fatalf("expected at least 4 rounds, got %d", len(provider.receivedTools))
	}

	// 第一轮：应该包含 tool_a 和 tool_b
	round1 := provider.receivedTools[0]
	if !contains(round1, "tool_a") || !contains(round1, "tool_b") {
		t.Errorf("round 1 tools = %v, want both tool_a and tool_b", round1)
	}

	// 第二轮：tool_a 第一次调用后仍应可用
	round2 := provider.receivedTools[1]
	if !contains(round2, "tool_a") || !contains(round2, "tool_b") {
		t.Errorf("round 2 tools = %v, want both tool_a and tool_b", round2)
	}

	// 第三轮：tool_a 达到上限后应被移除，tool_b 仍可用
	round3 := provider.receivedTools[2]
	if contains(round3, "tool_a") {
		t.Errorf("round 3 tools = %v, tool_a should be removed after reaching MaxCalls", round3)
	}
	if !contains(round3, "tool_b") {
		t.Errorf("round 3 tools = %v, tool_b should still be available", round3)
	}

	if result.Reply != "最终回答" {
		t.Errorf("unexpected reply: %s", result.Reply)
	}
}

func TestForceFinalOnLimitClosesAllTools(t *testing.T) {
	toolACount := 0
	toolBCount := 0

	provider := &fakeProvider{
		responses: []fakeResponse{
			// 第一轮：调用 tool_a（设置了 ForceFinalOnLimit）
			{toolCalls: []ai.ToolCall{{ID: "1", Name: "tool_a", Arguments: json.RawMessage(`{}`)}}},
			// 第二轮：所有工具应该被关闭，不应再有工具调用
		},
	}

	factory := &fakeToolFactory{
		tools: []ToolRegistration{
			{
				Tool:              &countingTool{name: "tool_a", callCount: &toolACount},
				MaxCalls:          1,
				ForceFinalOnLimit: true, // 达到上限后强制结束
			},
			{
				Tool:              &countingTool{name: "tool_b", callCount: &toolBCount},
				MaxCalls:          0,
				ForceFinalOnLimit: false,
			},
		},
	}

	runtime := NewRuntime(provider, factory)

	result, err := runtime.Run(context.Background(), RunRequest{
		ConversationID: "test-conv",
		CurrentMessage: model.Message{ID: "test-msg", Content: "测试"},
		RecentMessages: []model.Message{},
		AIProviderSettings: model.AIProviderSettings{
			ProviderType: "test",
			Model:        "test-model",
		},
	})

	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}

	// tool_a 应该被调用 1 次
	if toolACount != 1 {
		t.Errorf("tool_a called %d times, want 1", toolACount)
	}

	// tool_b 不应该被调用（因为 tool_a 的 ForceFinalOnLimit 关闭了所有工具）
	if toolBCount != 0 {
		t.Errorf("tool_b called %d times, want 0 (all tools should be closed after tool_a)", toolBCount)
	}

	// 验证工具列表变化
	if len(provider.receivedTools) < 2 {
		t.Fatalf("expected at least 2 rounds, got %d", len(provider.receivedTools))
	}

	// 第一轮：应该包含两个工具
	round1 := provider.receivedTools[0]
	if !contains(round1, "tool_a") || !contains(round1, "tool_b") {
		t.Errorf("round 1 tools = %v, want both tool_a and tool_b", round1)
	}

	// 第二轮：tool_a 达到上限且 ForceFinalOnLimit=true，工具列表应为空
	round2 := provider.receivedTools[1]
	if len(round2) != 0 {
		t.Errorf("round 2 tools = %v, want empty (all tools should be closed)", round2)
	}

	if result.Reply != "最终回答" {
		t.Errorf("unexpected reply: %s", result.Reply)
	}
}

// contains 检查字符串切片是否包含指定元素
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
