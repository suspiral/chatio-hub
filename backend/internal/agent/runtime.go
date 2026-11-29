package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	einomodel "github.com/cloudwego/eino/components/model"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	einoagent "github.com/cloudwego/eino/flow/agent"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"

	"chatio-hub/backend/internal/ai"
)

// Runtime 是基于 CloudWeGo Eino 的 Agent 核心编排器。
// 负责对话上下文构建、Eino ReAct 工具循环、全链路流式输出与执行轨迹采集；
// 不直接访问数据库或 Redis，所有外部能力通过 ModelFactory 和 ToolFactory 注入。
type Runtime struct {
	modelFactory   ai.ModelFactory
	toolFactory    ToolFactory
	contextManager *ContextManager
	maxToolCalls   int // 全局工具调用轮次上限
}

// NewRuntime 创建基于 Eino 的 Agent Runtime。
func NewRuntime(
	modelFactory ai.ModelFactory,
	toolFactory ToolFactory,
) *Runtime {
	return &Runtime{
		modelFactory:   modelFactory,
		toolFactory:    toolFactory,
		contextManager: NewContextManager(),
		// maxToolCalls 限制工具执行轮次，防止模型陷入无限工具调用循环；
		// 达到轮次上限后自动关闭工具，由模型做最后一次总结回答。
		maxToolCalls: 3,
	}
}

func (r *Runtime) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	trace := NewTrace()

	// 1. 每次运行构建独立的工具注册表和护栏状态，避免并发会话间状态串扰
	toolRegistry := NewToolRegistry()
	guard := newRunGuard(toolRegistry, r.maxToolCalls, trace)
	registrations := r.toolFactory.Build(ToolContext{
		ConversationID: req.ConversationID,
	})
	einoTools := make([]einotool.BaseTool, 0, len(registrations))
	for _, reg := range registrations {
		if err := toolRegistry.Register(reg); err != nil {
			return nil, fmt.Errorf("register tool: %w", err)
		}
		einoTools = append(einoTools, newGuardedEinoTool(reg, guard))
	}

	// 2. 记录上下文加载与构建轨迹
	step1Start := time.Now()
	messages := req.RecentMessages
	guard.appendTraceStep(ReasoningStep{
		Type:      "intent",
		Timestamp: step1Start,
		Title:     "加载对话上下文",
		Content:   fmt.Sprintf("加载了 %d 条历史消息", len(messages)),
		Data:      map[string]any{"message_count": len(messages)},
		Duration:  time.Since(step1Start).Milliseconds(),
	})

	step2Start := time.Now()
	agentCtx, err := r.contextManager.Build(ctx, BuildContextRequest{
		CurrentMessage: req.CurrentMessage.Content,
		Messages:       messages,
	})
	if err != nil {
		return nil, fmt.Errorf("build context: %w", err)
	}
	guard.appendTraceStep(ReasoningStep{
		Type:      "reasoning",
		Timestamp: step2Start,
		Title:     "构建推理上下文",
		Content:   fmt.Sprintf("整合 %d 条历史消息", len(messages)),
		Data:      map[string]any{"message_count": len(messages)},
		Duration:  time.Since(step2Start).Milliseconds(),
	})

	// 3. 创建底层 Eino ChatModel 并挂载动态工具护栏与 Callback 轨迹采集器
	start := time.Now()
	baseModel, err := r.modelFactory.NewChatModel(ctx, req.AIProviderSettings)
	if err != nil {
		return nil, fmt.Errorf("create chat model: %w", err)
	}
	guardedModel := newGuardAwareChatModel(baseModel, guard)
	collector := newTraceCollector(req.AIProviderSettings, guard, req.StreamObserver)

	reactAgent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: guardedModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: einoTools,
		},
		MaxStep:               r.maxToolCalls*2 + 2,
		StreamToolCallChecker: streamToolCallChecker,
	})
	if err != nil {
		return nil, fmt.Errorf("create eino react agent: %w", err)
	}

	inputMessages := buildEinoMessages(agentCtx.SystemPrompt, agentCtx.RecentMessages, req.CurrentMessage.Content)
	runOpts := []einoagent.AgentOption{
		einoagent.WithComposeOptions(compose.WithCallbacks(collector.buildCallbackHandler())),
	}

	// 4. 统一执行：传入 StreamObserver 时直接走全链路一趟流式输出
	var finalReply string
	if req.StreamObserver != nil {
		finalReply, err = r.runStream(ctx, reactAgent, baseModel, inputMessages, req.StreamObserver, collector, runOpts...)
	} else {
		finalReply, err = r.runGenerate(ctx, reactAgent, baseModel, inputMessages, collector, runOpts...)
	}
	collector.wait()
	if err != nil {
		return nil, err
	}

	inputTokens, outputTokens := collector.tokens()
	trace.Finalize(&TokenUsage{
		PromptTokens:     inputTokens,
		CompletionTokens: outputTokens,
		TotalTokens:      inputTokens + outputTokens,
	})

	return &RunResult{
		Reply:          finalReply,
		ToolCalls:      guard.snapshotToolCalls(),
		InputTokens:    inputTokens,
		OutputTokens:   outputTokens,
		LatencyMS:      int(time.Since(start).Milliseconds()),
		ReasoningTrace: trace,
	}, nil
}

func (r *Runtime) runGenerate(
	ctx context.Context,
	reactAgent *react.Agent,
	baseModel einomodel.ToolCallingChatModel,
	inputMessages []*schema.Message,
	collector *traceCollector,
	runOpts ...einoagent.AgentOption,
) (string, error) {
	resp, err := reactAgent.Generate(ctx, inputMessages, runOpts...)
	if err != nil {
		return "", fmt.Errorf("eino agent generate: %w", err)
	}
	finalReply := ""
	if resp != nil {
		finalReply = resp.Content
	}

	if containsInternalToolProtocol(finalReply) {
		repaired, repairErr := r.repairProtocolLeakGenerate(ctx, baseModel, inputMessages, collector)
		if repairErr != nil {
			return "", repairErr
		}
		finalReply = repaired
	}
	return finalReply, nil
}

func (r *Runtime) runStream(
	ctx context.Context,
	reactAgent *react.Agent,
	baseModel einomodel.ToolCallingChatModel,
	inputMessages []*schema.Message,
	observer ReplyStreamObserver,
	collector *traceCollector,
	runOpts ...einoagent.AgentOption,
) (string, error) {
	streamReader, err := reactAgent.Stream(ctx, inputMessages, runOpts...)
	if err != nil {
		return "", fmt.Errorf("eino agent stream: %w", err)
	}
	defer streamReader.Close()

	forwarder := &safeStreamForwarder{observer: observer, ctx: ctx}
	var content strings.Builder
	started := false

	for {
		chunk, recvErr := streamReader.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			return "", fmt.Errorf("eino agent stream recv: %w", recvErr)
		}
		if chunk == nil || chunk.Content == "" {
			continue
		}
		if !started {
			started = true
			observer.OnStarted(ctx)
		}
		content.WriteString(chunk.Content)
		_ = forwarder.Push(chunk.Content)
	}

	finalReply := content.String()
	if forwarder.blocked || containsInternalToolProtocol(finalReply) {
		if !started {
			observer.OnStarted(ctx)
		}
		observer.OnReset(ctx)
		return r.repairProtocolLeakStream(ctx, baseModel, inputMessages, observer, collector)
	}

	forwarder.Flush()
	return finalReply, nil
}

func (r *Runtime) repairProtocolLeakGenerate(
	ctx context.Context,
	baseModel einomodel.ToolCallingChatModel,
	inputMessages []*schema.Message,
	collector *traceCollector,
) (string, error) {
	cleanModel, err := baseModel.WithTools(nil)
	if err != nil {
		return "", fmt.Errorf("disable tools for repair: %w", err)
	}
	repairMessages := append([]*schema.Message(nil), inputMessages...)
	repairMessages = append(repairMessages, schema.SystemMessage(
		"上一条输出包含内部工具协议，不能展示给用户。现在不得调用任何工具，请直接生成完整的自然语言答案。",
	))
	resp, err := cleanModel.Generate(ctx, repairMessages)
	if err != nil {
		return "", fmt.Errorf("repair protocol leak generate: %w", err)
	}
	if resp != nil && resp.ResponseMeta != nil && resp.ResponseMeta.Usage != nil {
		collector.addTokens(resp.ResponseMeta.Usage.PromptTokens, resp.ResponseMeta.Usage.CompletionTokens)
	}
	if resp == nil || containsInternalToolProtocol(resp.Content) {
		return "抱歉，我暂时无法整理检索结果，请稍后再试。", nil
	}
	return resp.Content, nil
}

func (r *Runtime) repairProtocolLeakStream(
	ctx context.Context,
	baseModel einomodel.ToolCallingChatModel,
	inputMessages []*schema.Message,
	observer ReplyStreamObserver,
	collector *traceCollector,
) (string, error) {
	cleanModel, err := baseModel.WithTools(nil)
	if err != nil {
		return "", fmt.Errorf("disable tools for stream repair: %w", err)
	}
	repairMessages := append([]*schema.Message(nil), inputMessages...)
	repairMessages = append(repairMessages, schema.SystemMessage(
		"上一条输出仍包含内部工具协议，已被系统丢弃。现在不得调用任何工具，请重新回答，只能输出最终自然语言答案。",
	))

	sr, err := cleanModel.Stream(ctx, repairMessages)
	if err != nil {
		return "", fmt.Errorf("repair protocol leak stream: %w", err)
	}
	defer sr.Close()

	forwarder := &safeStreamForwarder{observer: observer, ctx: ctx}
	var content strings.Builder
	var inTok, outTok int
	for {
		chunk, recvErr := sr.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			return "", fmt.Errorf("repair stream recv: %w", recvErr)
		}
		if chunk == nil {
			continue
		}
		if chunk.ResponseMeta != nil && chunk.ResponseMeta.Usage != nil {
			inTok = chunk.ResponseMeta.Usage.PromptTokens
			outTok = chunk.ResponseMeta.Usage.CompletionTokens
		}
		if chunk.Content != "" {
			content.WriteString(chunk.Content)
			_ = forwarder.Push(chunk.Content)
		}
	}
	collector.addTokens(inTok, outTok)

	repaired := content.String()
	if forwarder.blocked || containsInternalToolProtocol(repaired) {
		observer.OnReset(ctx)
		fallback := "抱歉，我暂时无法整理工具结果，请稍后再试。"
		observer.OnDelta(ctx, fallback)
		return fallback, nil
	}
	forwarder.Flush()
	return repaired, nil
}

// streamToolCallChecker 判断流式输出是否为工具调用。
// 遇到任意 ToolCalls 立即返回 true 路由至 ToolsNode；
// 遇到首个非空文本增量即返回 false，确保最终回答能毫秒级首字流式返回，不被整句缓冲拖慢。
func streamToolCallChecker(_ context.Context, modelOutput *schema.StreamReader[*schema.Message]) (bool, error) {
	defer modelOutput.Close()
	for {
		msg, err := modelOutput.Recv()
		if err == io.EOF {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if msg == nil {
			continue
		}
		if len(msg.ToolCalls) > 0 {
			return true, nil
		}
		if msg.Content != "" {
			return false, nil
		}
	}
}

func buildEinoMessages(systemPrompt string, recent []Message, currentContent string) []*schema.Message {
	msgs := make([]*schema.Message, 0, len(recent)+2)
	if strings.TrimSpace(systemPrompt) != "" {
		msgs = append(msgs, schema.SystemMessage(systemPrompt))
	}
	for _, m := range recent {
		if m.Role == "assistant" {
			msgs = append(msgs, schema.AssistantMessage(m.Content, nil))
		} else {
			msgs = append(msgs, schema.UserMessage(m.Content))
		}
	}
	msgs = append(msgs, schema.UserMessage(currentContent))
	return msgs
}

const protocolSafetyWindow = 64

var internalProtocolMarkers = []string{
	"DSML｜｜",
	"<tool_call",
	"<function_call",
}

// safeStreamForwarder 保留一小段尾部缓冲，用于识别被分割到多个增量中的
// 内部工具协议标记。正常回答只增加几十字节延迟；检测到协议时会阻断后续输出并触发重置。
type safeStreamForwarder struct {
	observer ReplyStreamObserver
	ctx      context.Context
	pending  string
	blocked  bool
}

func (f *safeStreamForwarder) Push(delta string) error {
	if f.blocked || delta == "" {
		return nil
	}
	f.pending += delta
	if containsInternalToolProtocol(f.pending) {
		f.blocked = true
		return nil
	}
	if len(f.pending) <= protocolSafetyWindow {
		return nil
	}

	flushBytes := len(f.pending) - protocolSafetyWindow
	// 不在 UTF-8 连续字节中间切断字符串。
	for flushBytes > 0 && flushBytes < len(f.pending) && (f.pending[flushBytes]&0xC0) == 0x80 {
		flushBytes--
	}
	if flushBytes > 0 {
		f.observer.OnDelta(f.ctx, f.pending[:flushBytes])
		f.pending = f.pending[flushBytes:]
	}
	return nil
}

func (f *safeStreamForwarder) Flush() {
	if !f.blocked && f.pending != "" {
		f.observer.OnDelta(f.ctx, f.pending)
	}
	f.pending = ""
}

func toolCallSignature(name string, arguments json.RawMessage) string {
	var decoded any
	if err := json.Unmarshal(arguments, &decoded); err == nil {
		if canonical, marshalErr := json.Marshal(decoded); marshalErr == nil {
			return name + ":" + string(canonical)
		}
	}
	return name + ":" + strings.TrimSpace(string(arguments))
}

func containsInternalToolProtocol(content string) bool {
	for _, marker := range internalProtocolMarkers {
		if strings.Contains(content, marker) {
			return true
		}
	}
	return false
}

func resolveToolStatus(current string, result *ToolResult, err error) string {
	if current == "skipped" {
		return "skipped"
	}
	if err != nil || result == nil || !result.Success || strings.TrimSpace(result.Error) != "" {
		return "error"
	}
	return "success"
}

// toolResultError 统一提取工具调用错误，避免 ToolResult.Error 被误判为成功。
func toolResultError(result *ToolResult, err error) string {
	if err != nil {
		return err.Error()
	}
	if result != nil {
		return strings.TrimSpace(result.Error)
	}
	return ""
}

// extractKnowledgeCountFromOutput 从知识库检索输出提取命中条数，供脱敏轨迹统计。
func extractKnowledgeCountFromOutput(output string) int {
	if strings.Contains(output, "未找到相关知识") {
		return 0
	}

	const prefix = "找到 "
	const suffix = " 条相关知识片段"
	if startIdx := strings.Index(output, prefix); startIdx >= 0 {
		startIdx += len(prefix)
		if endIdx := strings.Index(output[startIdx:], suffix); endIdx > 0 {
			countStr := output[startIdx : startIdx+endIdx]
			var count int
			if _, err := fmt.Sscanf(countStr, "%d", &count); err == nil {
				return count
			}
		}
	}

	return -1
}
