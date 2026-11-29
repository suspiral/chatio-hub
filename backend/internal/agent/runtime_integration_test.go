package agent

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"chatio-hub/backend/internal/model"
)

type fakeTurn struct {
	content   string
	chunks    []string
	toolCalls []schema.ToolCall
}

// fakeChatModel 实现 Eino ToolCallingChatModel，用于无网络环境下验证 ReAct 编排、
// 工具动态裁剪、流式输出与 Callback 轨迹统计。
type fakeChatModel struct {
	mu              sync.Mutex
	turns           []fakeTurn
	callIndex       int
	boundTools      []*schema.ToolInfo
	receivedTools   [][]string
	receivedHistory [][]*schema.Message
	streamCalls     int
	generateCalls   int
	parent          *fakeChatModel
}

func (f *fakeChatModel) root() *fakeChatModel {
	if f.parent != nil {
		return f.parent
	}
	return f
}

func (f *fakeChatModel) NewChatModel(_ context.Context, _ model.AIProviderSettings) (einomodel.ToolCallingChatModel, error) {
	return f, nil
}

func (f *fakeChatModel) WithTools(tools []*schema.ToolInfo) (einomodel.ToolCallingChatModel, error) {
	copied := make([]*schema.ToolInfo, len(tools))
	copy(copied, tools)
	return &fakeChatModel{
		boundTools: copied,
		parent:     f.root(),
	}, nil
}

func (f *fakeChatModel) nextTurn(input []*schema.Message, isStream bool) fakeTurn {
	r := f.root()
	r.mu.Lock()
	defer r.mu.Unlock()

	if isStream {
		r.streamCalls++
	} else {
		r.generateCalls++
	}
	copiedInput := make([]*schema.Message, len(input))
	copy(copiedInput, input)
	r.receivedHistory = append(r.receivedHistory, copiedInput)

	names := make([]string, 0, len(f.boundTools))
	for _, info := range f.boundTools {
		if info != nil {
			names = append(names, info.Name)
		}
	}
	r.receivedTools = append(r.receivedTools, names)

	if r.callIndex >= len(r.turns) {
		return fakeTurn{content: "最终回答", chunks: []string{"最终", "回答"}}
	}
	turn := r.turns[r.callIndex]
	r.callIndex++
	return turn
}

func (f *fakeChatModel) Generate(_ context.Context, input []*schema.Message, _ ...einomodel.Option) (*schema.Message, error) {
	turn := f.nextTurn(input, false)
	return &schema.Message{
		Role:      schema.Assistant,
		Content:   turn.content,
		ToolCalls: turn.toolCalls,
		ResponseMeta: &schema.ResponseMeta{
			FinishReason: "stop",
			Usage: &schema.TokenUsage{
				PromptTokens:     100,
				CompletionTokens: 50,
				TotalTokens:      150,
			},
		},
	}, nil
}

func (f *fakeChatModel) Stream(_ context.Context, input []*schema.Message, _ ...einomodel.Option) (*schema.StreamReader[*schema.Message], error) {
	turn := f.nextTurn(input, true)
	var frames []*schema.Message
	if len(turn.toolCalls) > 0 {
		frames = append(frames, &schema.Message{
			Role:      schema.Assistant,
			Content:   turn.content,
			ToolCalls: turn.toolCalls,
		})
	} else {
		chunks := turn.chunks
		if len(chunks) == 0 && turn.content != "" {
			chunks = []string{turn.content}
		}
		for _, c := range chunks {
			frames = append(frames, &schema.Message{
				Role:    schema.Assistant,
				Content: c,
			})
		}
	}
	frames = append(frames, &schema.Message{
		Role: schema.Assistant,
		ResponseMeta: &schema.ResponseMeta{
			FinishReason: "stop",
			Usage: &schema.TokenUsage{
				PromptTokens:     20,
				CompletionTokens: 10,
				TotalTokens:      30,
			},
		},
	})
	return schema.StreamReaderFromArray(frames), nil
}

// failedTool 返回 ToolResult.Error，用于验证错误能传入模型和执行轨迹。
type failedTool struct{}

func (t *failedTool) Name() string            { return "failed_tool" }
func (t *failedTool) Description() string     { return "test failed tool" }
func (t *failedTool) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (t *failedTool) Execute(context.Context, json.RawMessage) (*ToolResult, error) {
	return &ToolResult{Success: false, Error: "工具业务失败"}, nil
}

type fakeToolFactory struct {
	tools []ToolRegistration
}

func (f *fakeToolFactory) Build(ToolContext) []ToolRegistration {
	return f.tools
}

type countingTool struct {
	name      string
	callCount *int
}

func (c *countingTool) Name() string        { return c.name }
func (c *countingTool) Description() string { return "test tool" }
func (c *countingTool) Schema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"x":{"type":"integer"}}}`)
}

func (c *countingTool) Execute(context.Context, json.RawMessage) (*ToolResult, error) {
	*c.callCount++
	return &ToolResult{
		Success: true,
		Content: "执行成功",
	}, nil
}

func makeToolCall(id, name, args string) schema.ToolCall {
	return schema.ToolCall{
		ID:   id,
		Type: "function",
		Function: schema.FunctionCall{
			Name:      name,
			Arguments: args,
		},
	}
}

func TestRuntimeWithEinoModelAndFactory(t *testing.T) {
	toolACount := 0
	toolBCount := 0

	cm := &fakeChatModel{
		turns: []fakeTurn{
			{toolCalls: []schema.ToolCall{makeToolCall("call-1", "tool_a", `{}`)}},
		},
	}

	factory := &fakeToolFactory{
		tools: []ToolRegistration{
			{Tool: &countingTool{name: "tool_a", callCount: &toolACount}, MaxCalls: 2},
			{Tool: &countingTool{name: "tool_b", callCount: &toolBCount}, MaxCalls: 1, ForceFinalOnLimit: true},
		},
	}

	result, err := NewRuntime(cm, factory).Run(context.Background(), RunRequest{
		ConversationID:     "test-conv",
		CurrentMessage:     model.Message{ID: "test-msg", Content: "测试问题"},
		AIProviderSettings: model.AIProviderSettings{ProviderType: "test", Model: "test-model"},
	})
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if result.Reply != "最终回答" {
		t.Fatalf("unexpected reply: %q", result.Reply)
	}
	if toolACount != 1 || toolBCount != 0 {
		t.Fatalf("tool_a=%d tool_b=%d, want 1 and 0", toolACount, toolBCount)
	}
	if result.InputTokens != 200 || result.OutputTokens != 100 {
		t.Fatalf("tokens = (%d, %d), want (200, 100)", result.InputTokens, result.OutputTokens)
	}
}

func TestRuntimePassesToolResultErrorToModelAndTrace(t *testing.T) {
	cm := &fakeChatModel{
		turns: []fakeTurn{
			{toolCalls: []schema.ToolCall{makeToolCall("call-error", "failed_tool", `{}`)}},
		},
	}
	factory := &fakeToolFactory{
		tools: []ToolRegistration{{Tool: &failedTool{}, MaxCalls: 1}},
	}

	result, err := NewRuntime(cm, factory).Run(context.Background(), RunRequest{
		ConversationID:     "test-conv",
		CurrentMessage:     model.Message{ID: "test-msg", Content: "测试错误工具"},
		AIProviderSettings: model.AIProviderSettings{ProviderType: "test", Model: "test-model"},
	})
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if len(cm.receivedHistory) < 2 {
		t.Fatalf("received history rounds = %d, want at least 2", len(cm.receivedHistory))
	}

	var toolMessage string
	for _, msg := range cm.receivedHistory[1] {
		if msg.Role == schema.Tool {
			toolMessage = msg.Content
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

	cm := &fakeChatModel{
		turns: []fakeTurn{
			{toolCalls: []schema.ToolCall{makeToolCall("1", "tool_a", `{}`)}},
			{toolCalls: []schema.ToolCall{makeToolCall("2", "tool_a", `{"x":1}`)}},
			{toolCalls: []schema.ToolCall{makeToolCall("3", "tool_b", `{}`)}},
		},
	}

	factory := &fakeToolFactory{
		tools: []ToolRegistration{
			{Tool: &countingTool{name: "tool_a", callCount: &toolACount}, MaxCalls: 2},
			{Tool: &countingTool{name: "tool_b", callCount: &toolBCount}, MaxCalls: 0},
		},
	}

	result, err := NewRuntime(cm, factory).Run(context.Background(), RunRequest{
		ConversationID:     "test-conv",
		CurrentMessage:     model.Message{ID: "test-msg", Content: "测试"},
		AIProviderSettings: model.AIProviderSettings{ProviderType: "test", Model: "test-model"},
	})
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if toolACount != 2 || toolBCount != 1 {
		t.Fatalf("tool_a=%d tool_b=%d, want 2 and 1", toolACount, toolBCount)
	}
	if len(cm.receivedTools) < 4 {
		t.Fatalf("expected at least 4 rounds, got %d", len(cm.receivedTools))
	}
	if !contains(cm.receivedTools[0], "tool_a") || !contains(cm.receivedTools[0], "tool_b") {
		t.Errorf("round 1 tools = %v", cm.receivedTools[0])
	}
	if !contains(cm.receivedTools[1], "tool_a") || !contains(cm.receivedTools[1], "tool_b") {
		t.Errorf("round 2 tools = %v", cm.receivedTools[1])
	}
	if contains(cm.receivedTools[2], "tool_a") || !contains(cm.receivedTools[2], "tool_b") {
		t.Errorf("round 3 tools = %v, want only tool_b", cm.receivedTools[2])
	}
	if result.Reply != "最终回答" {
		t.Errorf("unexpected reply: %q", result.Reply)
	}
}

func TestForceFinalOnLimitClosesAllTools(t *testing.T) {
	toolACount := 0
	toolBCount := 0

	cm := &fakeChatModel{
		turns: []fakeTurn{
			{toolCalls: []schema.ToolCall{makeToolCall("1", "tool_a", `{}`)}},
		},
	}

	factory := &fakeToolFactory{
		tools: []ToolRegistration{
			{Tool: &countingTool{name: "tool_a", callCount: &toolACount}, MaxCalls: 1, ForceFinalOnLimit: true},
			{Tool: &countingTool{name: "tool_b", callCount: &toolBCount}, MaxCalls: 0},
		},
	}

	result, err := NewRuntime(cm, factory).Run(context.Background(), RunRequest{
		ConversationID:     "test-conv",
		CurrentMessage:     model.Message{ID: "test-msg", Content: "测试"},
		AIProviderSettings: model.AIProviderSettings{ProviderType: "test", Model: "test-model"},
	})
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if toolACount != 1 || toolBCount != 0 {
		t.Fatalf("tool_a=%d tool_b=%d, want 1 and 0", toolACount, toolBCount)
	}
	if len(cm.receivedTools) < 2 {
		t.Fatalf("expected at least 2 rounds, got %d", len(cm.receivedTools))
	}
	if len(cm.receivedTools[1]) != 0 {
		t.Fatalf("round 2 tools = %v, want empty", cm.receivedTools[1])
	}
	if result.Reply != "最终回答" {
		t.Errorf("unexpected reply: %q", result.Reply)
	}
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
