package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/rag"
	"chatio-hub/backend/internal/repository"
)

type Runtime struct {
	repos           *repository.Repository
	aiProvider      ai.Provider
	contextManager  *ContextManager
	summarizer      *Summarizer
	embeddingClient embedding.Embedder
	maxToolCalls    int
}

func NewRuntime(repos *repository.Repository, aiProvider ai.Provider, embeddingClient embedding.Embedder) *Runtime {
	return &Runtime{
		repos:           repos,
		aiProvider:      aiProvider,
		contextManager:  NewContextManager(),
		summarizer:      NewSummarizer(repos, aiProvider),
		embeddingClient: embeddingClient,
		// maxToolCalls bounds the number of tool-execution rounds so a model that
		// keeps requesting tools cannot drive the loop forever. The model is still
		// allowed one final answer-producing call after the budget is exhausted.
		maxToolCalls: 3,
	}
}

func (r *Runtime) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	// Initialize reasoning trace
	trace := NewTrace()

	// Per-run tool registry so concurrent HandleTask calls (main loop + pending
	// recovery) cannot race on a shared map. Each tool carries its own
	// conversationID, so a fresh registry per Run is the correct scope.
	toolRegistry := NewToolRegistry()
	toolRegistry.Register(NewHandoffTool(r.repos, req.ConversationID))
	toolRegistry.Register(NewKnowledgeSearchTool(rag.NewRetriever(r.repos, r.embeddingClient), req.VisitorMessage))

	// Step 1: Load conversation context
	step1Start := time.Now()
	messages, err := r.repos.ListRecentMessages(ctx, req.ConversationID, 20)
	if err != nil {
		return nil, fmt.Errorf("load messages: %w", err)
	}

	currentMsg, err := r.repos.GetMessage(ctx, req.MessageID)
	if err != nil {
		return nil, fmt.Errorf("load current message: %w", err)
	}
	// ListRecentMessages already includes the message that triggered this run.
	// Remove it from the historical context and append it explicitly below so
	// the provider receives the current user turn exactly once.
	messages = excludeMessageByID(messages, currentMsg.ID)

	var summaryText string
	summary, err := r.repos.GetConversationSummary(ctx, req.ConversationID)
	if err == nil && summary != nil {
		summaryText = summary.Summary
	}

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
		CurrentMessage: req.VisitorMessage,
		Messages:       messages,
		Summary:        summaryText,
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

	settings, err := r.repos.GetAIProviderSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("get ai settings: %w", err)
	}

	start := time.Now()

	// Seed history with prior turns plus the current visitor message. Each loop
	// round appends the assistant's tool_calls message and one tool-role message
	// per result, in the OpenAI chat-completions shape so the model can attribute
	// which result came from which call.
	history := r.convertHistory(agentCtx.RecentMessages)
	history = append(history, ai.Message{Role: "user", Content: currentMsg.Content})

	availableTools := toolRegistry.ToOpenAITools()
	allTools := availableTools
	seenToolCalls := make(map[string]struct{})
	knowledgeSearches := 0
	const maxKnowledgeSearches = 2

	var allToolCalls []ToolCall
	var finalReply string
	var inputTokens, outputTokens int
	protocolRepairAttempts := 0

	for iter := 0; ; iter++ {
		stepStart := time.Now()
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

		// Record AI generation step
		trace.Steps = append(trace.Steps, ReasoningStep{
			Type:      "generate",
			Timestamp: stepStart,
			Title:     fmt.Sprintf("AI 生成回复（第 %d 轮）", iter+1),
			Content:   fmt.Sprintf("调用 %s 模型生成回复", settings.Model),
			Data: map[string]interface{}{
				"model":      settings.Model,
				"provider":   settings.ProviderType,
				"has_tools":  len(resp.ToolCalls) > 0,
				"tool_count": len(resp.ToolCalls),
			},
			Duration: time.Since(stepStart).Milliseconds(),
		})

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

		// Execute each tool call and append its result as a tool-role message.
		forceAnswerNext := false
		for i, tc := range resp.ToolCalls {
			toolStart := time.Now()
			signature := toolCallSignature(tc.Name, tc.Arguments)
			_, duplicate := seenToolCalls[signature]
			knowledgeBudgetExhausted := tc.Name == "knowledge_search" && knowledgeSearches >= maxKnowledgeSearches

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
			case knowledgeBudgetExhausted:
				toolStatus = "skipped"
				forceAnswerNext = true
				result = &ToolResult{
					Success: false,
					Content: "知识库补充检索次数已用完。请综合已有检索结果直接回答。",
				}
			default:
				seenToolCalls[signature] = struct{}{}
				if tc.Name == "knowledge_search" {
					knowledgeSearches++
				}
				result, toolErr = toolRegistry.Execute(ctx, tc.Name, tc.Arguments)
				if tc.Name == "knowledge_search" && knowledgeSearches >= maxKnowledgeSearches {
					forceAnswerNext = true
				}
			}
			latency := int(time.Since(toolStart).Milliseconds())

			call := ToolCall{
				Name:      tc.Name,
				Input:     tc.Arguments,
				Output:    result,
				LatencyMS: latency,
			}
			if toolErr != nil {
				call.Error = toolErr.Error()
			}
			allToolCalls = append(allToolCalls, call)

			// Record tool execution step
			toolResult := "执行成功"
			if toolErr != nil {
				toolResult = toolErr.Error()
			} else if result != nil {
				toolResult = result.Content
			}
			toolStatus = resolveToolStatus(toolStatus, result, toolErr)
			stepData := map[string]interface{}{
				"tool_name": tc.Name,
				"status":    toolStatus,
				"success":   toolStatus == "success",
			}
			// Only expose the result count from a successful knowledge search. The
			// public trace never receives the result content itself.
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

			// OpenAI requires a non-empty content string on tool messages.
			toolContent := ""
			if result != nil && result.Content != "" {
				toolContent = result.Content
			} else if toolErr != nil {
				toolContent = "error: " + toolErr.Error()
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
			availableTools = nil
			history = append(history, ai.Message{
				Role: "system",
				Content: "工具调用阶段已经结束。请直接基于已有工具结果回答用户；" +
					"不要再次请求工具，也不要输出 tool_calls、DSML 或任何工具协议标签。",
			})
		} else {
			// Allow one refined knowledge query or another genuinely different tool.
			// Duplicate calls and the knowledge-search cap above force the next turn
			// into answer-only mode.
			availableTools = allTools
		}
	}

	latencyMS := int(time.Since(start).Milliseconds())

	// Finalize trace with token usage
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

func excludeMessageByID(messages []model.Message, messageID string) []model.Message {
	if messageID == "" {
		return messages
	}

	filtered := make([]model.Message, 0, len(messages))
	for _, message := range messages {
		if message.ID != messageID {
			filtered = append(filtered, message)
		}
	}
	return filtered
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
	return strings.Contains(content, "DSML｜｜") ||
		strings.Contains(content, "<tool_call") ||
		strings.Contains(content, "<function_call")
}

func resolveToolStatus(current string, result *ToolResult, err error) string {
	if current == "skipped" {
		return "skipped"
	}
	if err != nil || result == nil || !result.Success {
		return "error"
	}
	return "success"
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
