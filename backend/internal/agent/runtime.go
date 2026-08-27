package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/model"
)

// Runtime 是 Agent 的核心编排器
// 负责对话上下文构建、模型调用和 Tool Calling 循环
// 不负责创建具体工具，通过 ToolFactory 注入
// 不负责加载数据库数据，通过 RunRequest 传入
type Runtime struct {
	aiProvider     ai.Provider
	toolFactory    ToolFactory
	contextManager *ContextManager
	maxToolCalls   int // 全局工具调用轮次上限
}

// NewRuntime 创建 Agent Runtime
// provider: AI 模型供应商
// toolFactory: 工具工厂，负责为每次运行创建工具实例
func NewRuntime(
	provider ai.Provider,
	toolFactory ToolFactory,
) *Runtime {
	return &Runtime{
		aiProvider:     provider,
		toolFactory:    toolFactory,
		contextManager: NewContextManager(),
		// maxToolCalls 限制工具执行轮次，防止模型陷入无限工具调用循环
		// 预算耗尽后模型仍可执行最后一次生成回答
		maxToolCalls: 3,
	}
}

func (r *Runtime) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	// 初始化推理轨迹
	trace := NewTrace()

	// 每次运行创建独立的工具注册表，避免并发HandleTask调用间的竞态
	// 每个工具携带本次会话的 conversationID，所以每次 Run 创建新注册表是正确的作用域
	toolRegistry := NewToolRegistry()

	// 通过 ToolFactory 创建工具实例
	// 每个工具携带本次会话的上下文，实现状态隔离
	toolContext := ToolContext{
		ConversationID: req.ConversationID,
	}
	for _, registration := range r.toolFactory.Build(toolContext) {
		if err := toolRegistry.Register(registration); err != nil {
			return nil, fmt.Errorf("register tool: %w", err)
		}
	}

	// Step 1: 使用 Worker 传入的数据
	step1Start := time.Now()
	messages := req.RecentMessages
	currentMsg := req.CurrentMessage

	trace.Steps = append(trace.Steps, ReasoningStep{
		Type:      "intent",
		Timestamp: step1Start,
		Title:     "加载对话上下文",
		Content:   fmt.Sprintf("加载了 %d 条历史消息", len(messages)),
		Data: map[string]interface{}{
			"message_count": len(messages),
		},
		Duration: time.Since(step1Start).Milliseconds(),
	})

	// Step 2: Build agent context
	step2Start := time.Now()
	agentCtx, err := r.contextManager.Build(ctx, BuildContextRequest{
		CurrentMessage: req.CurrentMessage.Content,
		Messages:       messages,
	})
	if err != nil {
		return nil, fmt.Errorf("build context: %w", err)
	}

	trace.Steps = append(trace.Steps, ReasoningStep{
		Type:      "reasoning",
		Timestamp: step2Start,
		Title:     "构建推理上下文",
		Content:   fmt.Sprintf("整合 %d 条历史消息", len(messages)),
		Data: map[string]interface{}{
			"message_count": len(messages),
		},
		Duration: time.Since(step2Start).Milliseconds(),
	})

	// 使用 Worker 传入的 AI 配置
	settings := &req.AIProviderSettings

	start := time.Now()

	// Seed history with prior turns plus the current visitor message. Each loop
	// round appends the assistant's tool_calls message and one tool-role message
	// per result, in the OpenAI chat-completions shape so the model can attribute
	// which result came from which call.
	history := r.convertHistory(agentCtx.RecentMessages)
	history = append(history, ai.Message{Role: "user", Content: currentMsg.Content})

	availableTools := toolRegistry.ToOpenAITools()
	allTools := availableTools
	seenToolCalls := make(map[string]struct{}) // 去重：防止相同参数的重复调用
	toolCallCounts := make(map[string]int)     // 每个工具的调用次数

	var allToolCalls []ToolCall
	var finalReply string
	var inputTokens, outputTokens int
	protocolRepairAttempts := 0
	hasExecutedTools := false
	streamingProvider, streamSupported := r.aiProvider.(ai.StreamingProvider)
	streamSupported = streamSupported && settings.ProviderType == "openai_compatible" && req.StreamObserver != nil

	for iter := 0; ; iter++ {
		stepStart := time.Now()

		// 工具策略已经明确关闭全部工具时，可以直接进入安全的最终回答流式阶段。
		if streamSupported && hasExecutedTools && len(availableTools) == 0 {
			resp, streamErr := r.generateFinalReplyStream(
				ctx,
				streamingProvider,
				*settings,
				agentCtx.SystemPrompt,
				history,
				req.StreamObserver,
			)
			if streamErr != nil {
				return nil, fmt.Errorf("ai stream final reply (round %d): %w", iter, streamErr)
			}
			inputTokens += resp.InputTokens
			outputTokens += resp.OutputTokens
			finalReply = resp.Content
			trace.Steps = append(trace.Steps, generationTraceStep(stepStart, iter+1, settings, false, 0, true))
			break
		}

		resp, err := r.aiProvider.GenerateReply(ctx, ai.GenerateReplyRequest{
			ProviderSettings: *settings,
			SystemPrompt:     agentCtx.SystemPrompt,
			History:          history,
			// CurrentMessage is empty: the user turn is already the last entry in
			// History so tool results can be appended behind it verbatim.
			CurrentMessage: "",
			Tools:          availableTools,
		})
		if err != nil {
			return nil, fmt.Errorf("ai generate (round %d): %w", iter, err)
		}
		// A tool loop can make multiple model requests. Report the total cost of
		// the whole run instead of only the final request.
		inputTokens += resp.InputTokens
		outputTokens += resp.OutputTokens
		finalReply = resp.Content

		trace.Steps = append(trace.Steps, generationTraceStep(
			stepStart,
			iter+1,
			settings,
			len(resp.ToolCalls) > 0,
			len(resp.ToolCalls),
			false,
		))

		// No structured tool calls normally means the model produced its final
		// answer. Some compatible providers may instead leak an internal DSML tool
		// request as plain text after tools are disabled. Give the model one clean
		// answer-only repair turn and never expose that protocol to the visitor.
		if len(resp.ToolCalls) == 0 {
			if containsInternalToolProtocol(resp.Content) {
				if protocolRepairAttempts == 0 {
					protocolRepairAttempts++
					availableTools = nil
					history = append(history, ai.Message{
						Role: "system",
						Content: "上一条输出包含内部工具协议，不能展示给用户。" +
							"现在不得调用任何工具，请仅根据已有检索结果重新生成完整的自然语言答案。",
					})
					continue
				}
				finalReply = "抱歉，我暂时无法整理检索结果，请稍后再试。"
			}

			// 工具阶段已经产生结果，但模型在工具仍可用时选择直接回答。
			// 为避免把工具决策轮的内部内容暴露给访客，再发起一次禁用工具的
			// Finalize 请求，并且只流式输出该请求的安全文本增量。
			if streamSupported && hasExecutedTools {
				streamStart := time.Now()
				streamResp, streamErr := r.generateFinalReplyStream(
					ctx,
					streamingProvider,
					*settings,
					agentCtx.SystemPrompt,
					history,
					req.StreamObserver,
				)
				if streamErr != nil {
					return nil, fmt.Errorf("ai stream final reply (round %d): %w", iter+1, streamErr)
				}
				inputTokens += streamResp.InputTokens
				outputTokens += streamResp.OutputTokens
				finalReply = streamResp.Content
				trace.Steps = append(trace.Steps, generationTraceStep(
					streamStart,
					iter+2,
					settings,
					false,
					0,
					true,
				))
			}
			break
		}
		// Budget exhausted: stop requesting tools and use the last reply.
		if iter >= r.maxToolCalls {
			break
		}

		// Echo the assistant's tool_calls back as a message. Synthesize IDs for
		// providers that don't return one (OpenAI does, others may not).
		assistantCalls := make([]ai.ToolCall, len(resp.ToolCalls))
		for i, tc := range resp.ToolCalls {
			id := tc.ID
			if id == "" {
				id = fmt.Sprintf("call_%d_%d", iter, i)
			}
			// Build nested function structure required by DeepSeek and OpenAI.
			// The Function field is serialized to JSON; Name/Arguments are internal.
			assistantCalls[i] = ai.ToolCall{
				ID:   id,
				Type: "function",
				Function: &ai.ToolFunction{
					Name:      tc.Name,
					Arguments: string(tc.Arguments),
				},
				Name:      tc.Name,
				Arguments: tc.Arguments,
			}
		}
		history = append(history, ai.Message{
			Role:      "assistant",
			Content:   resp.Content,
			ToolCalls: assistantCalls,
		})

		// 执行每个工具调用并将结果作为 tool-role 消息追加
		hasExecutedTools = true
		forceAnswerNext := false
		for i, tc := range resp.ToolCalls {
			toolStart := time.Now()
			signature := toolCallSignature(tc.Name, tc.Arguments)
			_, duplicate := seenToolCalls[signature]

			// 检查工具特定的调用次数限制
			maxCalls := toolRegistry.GetMaxCalls(tc.Name)
			toolBudgetExhausted := maxCalls > 0 && toolCallCounts[tc.Name] >= maxCalls

			var result *ToolResult
			var toolErr error
			toolStatus := "success"
			switch {
			case duplicate:
				toolStatus = "skipped"
				forceAnswerNext = true
				result = &ToolResult{
					Success: false,
					Content: "相同参数的工具调用已经执行过。请直接使用已有结果回答，不要再次调用工具。",
				}
			case toolBudgetExhausted:
				toolStatus = "skipped"
				// 只有工具配置了 ForceFinalOnLimit 才会结束整个工具阶段
				if toolRegistry.ShouldForceFinal(tc.Name) {
					forceAnswerNext = true
				}
				result = &ToolResult{
					Success: false,
					Content: fmt.Sprintf("工具 %s 调用次数已达上限。请综合已有结果直接回答。", tc.Name),
				}
			default:
				seenToolCalls[signature] = struct{}{}
				toolCallCounts[tc.Name]++
				result, toolErr = toolRegistry.Execute(ctx, tc.Name, tc.Arguments)
				// 如果本次调用后达到限制，检查是否需要强制结束工具阶段
				if maxCalls > 0 && toolCallCounts[tc.Name] >= maxCalls {
					if toolRegistry.ShouldForceFinal(tc.Name) {
						forceAnswerNext = true
					}
				}
			}
			latency := int(time.Since(toolStart).Milliseconds())

			call := ToolCall{
				Name:      tc.Name,
				Input:     tc.Arguments,
				Output:    result,
				LatencyMS: latency,
			}
			resultError := toolResultError(result, toolErr)
			if resultError != "" {
				call.Error = resultError
			}
			allToolCalls = append(allToolCalls, call)

			// 记录工具执行轨迹
			toolResult := "执行成功"
			if resultError != "" {
				toolResult = resultError
			} else if result != nil {
				toolResult = result.Content
			}
			toolStatus = resolveToolStatus(toolStatus, result, toolErr)
			stepData := map[string]interface{}{
				"tool_name": tc.Name,
				"status":    toolStatus,
				"success":   toolStatus == "success",
			}
			// 成功检索时只公开结果数量，访客轨迹不会收到完整检索内容
			if tc.Name == "knowledge_search" && toolStatus == "success" && result.Content != "" {
				count := extractKnowledgeCountFromOutput(result.Content)
				if count >= 0 {
					stepData["result_count"] = count
				}
			}

			trace.Steps = append(trace.Steps, ReasoningStep{
				Type:      "tool",
				Timestamp: toolStart,
				Title:     fmt.Sprintf("执行工具: %s", tc.Name),
				Content:   toolResult,
				Data:      stepData,
				Duration:  int64(latency),
			})

			// OpenAI 格式要求工具消息的 content 不能为空
			toolContent := ""
			if resultError != "" {
				toolContent = "error: " + resultError
			} else if result != nil && result.Content != "" {
				toolContent = result.Content
			} else if result != nil && !result.Success {
				toolContent = "error: 工具执行失败"
			} else {
				toolContent = "ok"
			}
			history = append(history, ai.Message{
				Role:       "tool",
				Content:    toolContent,
				ToolCallID: assistantCalls[i].ID,
			})
		}

		if forceAnswerNext {
			// 某个工具触发了 ForceFinalOnLimit，关闭全部工具
			availableTools = nil
			history = append(history, ai.Message{
				Role: "system",
				Content: "工具调用阶段已经结束。请直接基于已有工具结果回答用户；" +
					"不要再次请求工具，也不要输出 tool_calls、DSML 或任何工具协议标签。",
			})
		} else {
			// 移除已耗尽的工具，保留其他工具继续可用
			availableTools = r.filterExhaustedTools(allTools, toolRegistry, toolCallCounts)
		}
	}

	latencyMS := int(time.Since(start).Milliseconds())

	// 完成推理轨迹并记录 Token 使用情况
	trace.Finalize(&TokenUsage{
		PromptTokens:     inputTokens,
		CompletionTokens: outputTokens,
		TotalTokens:      inputTokens + outputTokens,
	})

	return &RunResult{
		Reply:          finalReply,
		ToolCalls:      allToolCalls,
		InputTokens:    inputTokens,
		OutputTokens:   outputTokens,
		LatencyMS:      latencyMS,
		Error:          nil,
		ReasoningTrace: trace,
	}, nil
}

const protocolSafetyWindow = 64

var internalProtocolMarkers = []string{
	"DSML｜｜",
	"<tool_call",
	"<function_call",
}

// safeStreamForwarder 保留一小段尾部缓冲，用于识别被分割到多个增量中的
// 内部工具协议标记。正常回答只增加几十字节延迟；检测到协议时会触发重置，
// 避免 Widget 保留已经输出的异常内容。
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

// generateFinalReplyStream 只生成不可再调用工具的最终回答，并负责协议泄露保护。
func (r *Runtime) generateFinalReplyStream(
	ctx context.Context,
	provider ai.StreamingProvider,
	settings model.AIProviderSettings,
	systemPrompt string,
	history []ai.Message,
	observer ReplyStreamObserver,
) (*ai.GenerateReplyResponse, error) {
	observer.OnStarted(ctx)

	finalHistory := append([]ai.Message(nil), history...)
	finalHistory = append(finalHistory, ai.Message{
		Role: "system",
		Content: "工具调用阶段已经结束。请根据当前对话和已有工具结果，直接生成面向用户的完整自然语言答案；" +
			"不得输出思考过程、工具参数、tool_calls、DSML 或任何内部协议标签。",
	})

	var totalInputTokens, totalOutputTokens int
	var totalLatency int
	for attempt := 0; attempt < 2; attempt++ {
		forwarder := &safeStreamForwarder{observer: observer, ctx: ctx}
		resp, err := provider.GenerateReplyStream(ctx, ai.GenerateReplyRequest{
			ProviderSettings: settings,
			SystemPrompt:     systemPrompt,
			History:          finalHistory,
			CurrentMessage:   "",
			Tools:            nil,
		}, forwarder.Push)
		if err != nil {
			return nil, err
		}
		totalInputTokens += resp.InputTokens
		totalOutputTokens += resp.OutputTokens
		totalLatency += resp.LatencyMS

		if forwarder.blocked || containsInternalToolProtocol(resp.Content) {
			observer.OnReset(ctx)
			if attempt == 0 {
				finalHistory = append(finalHistory, ai.Message{
					Role: "system",
					Content: "上一条输出仍包含内部工具协议，已被系统丢弃。" +
						"请重新回答，只能输出最终自然语言答案。",
				})
				continue
			}

			fallback := "抱歉，我暂时无法整理工具结果，请稍后再试。"
			observer.OnDelta(ctx, fallback)
			resp.Content = fallback
			resp.InputTokens = totalInputTokens
			resp.OutputTokens = totalOutputTokens
			resp.LatencyMS = totalLatency
			return resp, nil
		}

		forwarder.Flush()
		resp.InputTokens = totalInputTokens
		resp.OutputTokens = totalOutputTokens
		resp.LatencyMS = totalLatency
		return resp, nil
	}

	return nil, fmt.Errorf("final stream exhausted repair attempts")
}

func generationTraceStep(
	startedAt time.Time,
	round int,
	settings *model.AIProviderSettings,
	hasTools bool,
	toolCount int,
	streamed bool,
) ReasoningStep {
	return ReasoningStep{
		Type:      "generate",
		Timestamp: startedAt,
		Title:     fmt.Sprintf("AI 生成回复（第 %d 轮）", round),
		Content:   fmt.Sprintf("调用 %s 模型生成回复", settings.Model),
		Data: map[string]interface{}{
			"model":      settings.Model,
			"provider":   settings.ProviderType,
			"has_tools":  hasTools,
			"tool_count": toolCount,
			"streamed":   streamed,
		},
		Duration: time.Since(startedAt).Milliseconds(),
	}
}

func (r *Runtime) convertHistory(messages []Message) []ai.Message {
	history := make([]ai.Message, len(messages))
	for i, m := range messages {
		history[i] = ai.Message{
			Role:    m.Role,
			Content: m.Content,
		}
	}
	return history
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

// extractKnowledgeCountFromOutput extracts the count from knowledge search tool output.
// Expected format: "找到 N 条相关知识片段：\n\n..." or "未找到相关知识..."
// Returns -1 if count cannot be extracted.
func extractKnowledgeCountFromOutput(output string) int {
	// Check for "未找到相关知识" first
	if strings.Contains(output, "未找到相关知识") {
		return 0
	}

	// Pattern: "找到 N 条相关知识片段"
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

// filterExhaustedTools 从工具列表中移除已达到调用上限的工具
// 只有达到 MaxCalls 的工具会被移除，未达上限的工具保持可用
func (r *Runtime) filterExhaustedTools(
	allTools []map[string]interface{},
	registry *ToolRegistry,
	callCounts map[string]int,
) []map[string]interface{} {
	filtered := make([]map[string]interface{}, 0, len(allTools))

	for _, tool := range allTools {
		// 提取工具名称
		if fn, ok := tool["function"].(map[string]interface{}); ok {
			if name, ok := fn["name"].(string); ok {
				maxCalls := registry.GetMaxCalls(name)
				// maxCalls <= 0 表示无限制
				// 或者调用次数未达上限
				if maxCalls <= 0 || callCounts[name] < maxCalls {
					filtered = append(filtered, tool)
				}
			}
		}
	}

	return filtered
}
