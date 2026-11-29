package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	einomodel "github.com/cloudwego/eino/components/model"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"
)

// runGuard 维护单次 Agent 运行期间的工具调用状态（去重、限次、强制收口与审计记录）。
// 每次 Runtime.Run 都会创建独立实例，保证并发会话之间完全隔离。
type runGuard struct {
	mu          sync.Mutex
	registry    *ToolRegistry
	maxRounds   int
	seenCalls   map[string]struct{}
	callCounts  map[string]int
	forcedFinal bool
	toolCalls   []ToolCall
	trace       *ReasoningTrace
}

func newRunGuard(registry *ToolRegistry, maxRounds int, trace *ReasoningTrace) *runGuard {
	return &runGuard{
		registry:   registry,
		maxRounds:  maxRounds,
		seenCalls:  make(map[string]struct{}),
		callCounts: make(map[string]int),
		trace:      trace,
	}
}

func (g *runGuard) isForceFinal() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.forcedFinal
}

func (g *runGuard) filterToolInfos(all []*schema.ToolInfo) []*schema.ToolInfo {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.forcedFinal || len(all) == 0 {
		return nil
	}

	filtered := make([]*schema.ToolInfo, 0, len(all))
	for _, info := range all {
		if info == nil {
			continue
		}
		maxCalls := g.registry.GetMaxCalls(info.Name)
		if maxCalls <= 0 || g.callCounts[info.Name] < maxCalls {
			filtered = append(filtered, info)
		}
	}
	return filtered
}

func (g *runGuard) snapshotToolCalls() []ToolCall {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]ToolCall, len(g.toolCalls))
	copy(out, g.toolCalls)
	return out
}

func (g *runGuard) appendTraceStep(step ReasoningStep) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.trace != nil {
		g.trace.Steps = append(g.trace.Steps, step)
	}
}

// guardedEinoTool 将项目内 ToolRegistration 适配为 Eino InvokableTool，
// 在统一入口执行参数去重、单工具次数限制、强制收口标记与轨迹记录。
type guardedEinoTool struct {
	reg   ToolRegistration
	guard *runGuard
}

func newGuardedEinoTool(reg ToolRegistration, guard *runGuard) *guardedEinoTool {
	return &guardedEinoTool{
		reg:   reg,
		guard: guard,
	}
}

func (t *guardedEinoTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	info := &schema.ToolInfo{
		Name: t.reg.Tool.Name(),
		Desc: t.reg.Tool.Description(),
	}
	rawSchema := strings.TrimSpace(string(t.reg.Tool.Schema()))
	if rawSchema != "" {
		var js jsonschema.Schema
		if err := json.Unmarshal([]byte(rawSchema), &js); err != nil {
			return nil, fmt.Errorf("parse schema for tool %s: %w", t.reg.Tool.Name(), err)
		}
		info.ParamsOneOf = schema.NewParamsOneOfByJSONSchema(&js)
	}
	return info, nil
}

func (t *guardedEinoTool) InvokableRun(
	ctx context.Context,
	argumentsInJSON string,
	_ ...einotool.Option,
) (string, error) {
	toolStart := time.Now()
	toolName := t.reg.Tool.Name()
	rawArgs := json.RawMessage(strings.TrimSpace(argumentsInJSON))
	if len(rawArgs) == 0 {
		rawArgs = json.RawMessage(`{}`)
	}

	signature := toolCallSignature(toolName, rawArgs)
	var (
		result     *ToolResult
		toolErr    error
		toolStatus = "success"
		shouldRun  bool
	)

	t.guard.mu.Lock()
	maxCalls := t.guard.registry.GetMaxCalls(toolName)
	_, duplicate := t.guard.seenCalls[signature]
	budgetExhausted := maxCalls > 0 && t.guard.callCounts[toolName] >= maxCalls
	alreadyForcedFinal := t.guard.forcedFinal

	switch {
	case alreadyForcedFinal:
		toolStatus = "skipped"
		result = &ToolResult{
			Success: false,
			Content: "工具调用阶段已经结束，请直接根据已有结果回复用户。",
		}
	case duplicate:
		toolStatus = "skipped"
		t.guard.forcedFinal = true
		result = &ToolResult{
			Success: false,
			Content: "相同参数的工具调用已经执行过。请直接使用已有结果回答，不要再次调用工具。",
		}
	case budgetExhausted:
		toolStatus = "skipped"
		if t.guard.registry.ShouldForceFinal(toolName) {
			t.guard.forcedFinal = true
		}
		result = &ToolResult{
			Success: false,
			Content: fmt.Sprintf("工具 %s 调用次数已达上限。请综合已有结果直接回答。", toolName),
		}
	default:
		t.guard.seenCalls[signature] = struct{}{}
		t.guard.callCounts[toolName]++
		if maxCalls > 0 && t.guard.callCounts[toolName] >= maxCalls && t.guard.registry.ShouldForceFinal(toolName) {
			t.guard.forcedFinal = true
		}
		shouldRun = true
	}
	t.guard.mu.Unlock()

	if shouldRun {
		result, toolErr = t.reg.Tool.Execute(ctx, rawArgs)
	}

	latency := int(time.Since(toolStart).Milliseconds())
	resultError := toolResultError(result, toolErr)
	toolStatus = resolveToolStatus(toolStatus, result, toolErr)

	call := ToolCall{
		Name:      toolName,
		Input:     rawArgs,
		Output:    result,
		LatencyMS: latency,
		Error:     resultError,
	}

	traceContent := "执行成功"
	if resultError != "" {
		traceContent = resultError
	} else if result != nil && result.Content != "" {
		traceContent = result.Content
	}

	stepData := map[string]any{
		"tool_name": toolName,
		"status":    toolStatus,
		"success":   toolStatus == "success",
	}
	if toolName == "knowledge_search" && toolStatus == "success" && result != nil && result.Content != "" {
		if count := extractKnowledgeCountFromOutput(result.Content); count >= 0 {
			stepData["result_count"] = count
		}
	}

	t.guard.mu.Lock()
	t.guard.toolCalls = append(t.guard.toolCalls, call)
	if t.guard.trace != nil {
		t.guard.trace.Steps = append(t.guard.trace.Steps, ReasoningStep{
			Type:      "tool",
			Timestamp: toolStart,
			Title:     fmt.Sprintf("执行工具: %s", toolName),
			Content:   traceContent,
			Data:      stepData,
			Duration:  int64(latency),
		})
	}
	t.guard.mu.Unlock()

	// 返回给模型的工具消息内容（OpenAI 兼容协议要求非空）
	if resultError != "" {
		return "error: " + resultError, nil
	}
	if result != nil && result.Content != "" {
		return result.Content, nil
	}
	if result != nil && !result.Success {
		return "error: 工具执行失败", nil
	}
	return "ok", nil
}

// guardAwareChatModel 包装底层 Eino ToolCallingChatModel，在每轮模型调用前
// 根据 runGuard 动态裁剪已耗尽工具，并在触发 ForceFinal 或轮次上限时禁用全部工具。
type guardAwareChatModel struct {
	base         einomodel.ToolCallingChatModel
	allToolInfos []*schema.ToolInfo
	guard        *runGuard

	mu     sync.Mutex
	rounds int
}

func newGuardAwareChatModel(base einomodel.ToolCallingChatModel, guard *runGuard) *guardAwareChatModel {
	return &guardAwareChatModel{
		base:  base,
		guard: guard,
	}
}

func (m *guardAwareChatModel) WithTools(tools []*schema.ToolInfo) (einomodel.ToolCallingChatModel, error) {
	copied := make([]*schema.ToolInfo, len(tools))
	copy(copied, tools)
	return &guardAwareChatModel{
		base:         m.base,
		allToolInfos: copied,
		guard:        m.guard,
	}, nil
}

func (m *guardAwareChatModel) prepareRound(
	input []*schema.Message,
) (einomodel.ToolCallingChatModel, []*schema.Message, error) {
	m.mu.Lock()
	round := m.rounds
	m.rounds++
	m.mu.Unlock()

	forceNoTools := m.guard.isForceFinal() || (m.guard.maxRounds > 0 && round >= m.guard.maxRounds)
	var roundTools []*schema.ToolInfo
	if !forceNoTools {
		roundTools = m.guard.filterToolInfos(m.allToolInfos)
	}

	messages := append([]*schema.Message(nil), input...)
	if forceNoTools && len(m.allToolInfos) > 0 {
		messages = append(messages, schema.SystemMessage(
			"工具调用阶段已经结束。请直接基于已有工具结果回答用户；"+
				"不要再次请求工具，也不要输出 tool_calls、DSML 或任何工具协议标签。",
		))
	}

	bound, err := m.base.WithTools(roundTools)
	if err != nil {
		return nil, nil, fmt.Errorf("bind round tools: %w", err)
	}
	return bound, messages, nil
}

func (m *guardAwareChatModel) Generate(
	ctx context.Context,
	input []*schema.Message,
	opts ...einomodel.Option,
) (*schema.Message, error) {
	bound, messages, err := m.prepareRound(input)
	if err != nil {
		return nil, err
	}
	return bound.Generate(ctx, messages, opts...)
}

func (m *guardAwareChatModel) Stream(
	ctx context.Context,
	input []*schema.Message,
	opts ...einomodel.Option,
) (*schema.StreamReader[*schema.Message], error) {
	bound, messages, err := m.prepareRound(input)
	if err != nil {
		return nil, err
	}
	return bound.Stream(ctx, messages, opts...)
}
