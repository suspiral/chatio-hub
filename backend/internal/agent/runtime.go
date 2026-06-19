package agent

import (
	"context"
	"fmt"
	"time"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/repository"
)

type Runtime struct {
	repos           *repository.Repository
	aiProvider      ai.Provider
	contextManager  *ContextManager
	summarizer      *Summarizer
	toolRegistry    *ToolRegistry
	embeddingClient *embedding.JinaEmbedding
	maxToolCalls    int
}

func NewRuntime(repos *repository.Repository, aiProvider ai.Provider, embeddingClient *embedding.JinaEmbedding) *Runtime {
	return &Runtime{
		repos:           repos,
		aiProvider:      aiProvider,
		contextManager:  NewContextManager(),
		summarizer:      NewSummarizer(repos, aiProvider),
		toolRegistry:    NewToolRegistry(),
		embeddingClient: embeddingClient,
		maxToolCalls:    3,
	}
}

func (r *Runtime) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	r.toolRegistry.Register(NewHandoffTool(r.repos, req.ConversationID))
	r.toolRegistry.Register(NewTicketTool(r.repos, req.ConversationID))
	r.toolRegistry.Register(NewKnowledgeSearchTool(r.repos, r.embeddingClient))

	messages, err := r.repos.ListRecentMessages(ctx, req.ConversationID, 20)
	if err != nil {
		return nil, fmt.Errorf("load messages: %w", err)
	}

	currentMsg, err := r.repos.GetMessage(ctx, req.MessageID)
	if err != nil {
		return nil, fmt.Errorf("load current message: %w", err)
	}

	faqs, err := r.repos.SearchFAQs(ctx, req.VisitorMessage, 3)
	if err != nil {
		return nil, fmt.Errorf("search knowledge: %w", err)
	}

	var summaryText string
	summary, err := r.repos.GetConversationSummary(ctx, req.ConversationID)
	if err == nil && summary != nil {
		summaryText = summary.Summary
	}

	agentCtx, err := r.contextManager.Build(ctx, BuildContextRequest{
		CurrentMessage: req.VisitorMessage,
		Messages:       messages,
		Knowledge:      faqs,
		Summary:        summaryText,
	})
	if err != nil {
		return nil, fmt.Errorf("build context: %w", err)
	}

	settings, err := r.repos.GetAIProviderSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("get ai settings: %w", err)
	}

	start := time.Now()
	resp, err := r.aiProvider.GenerateReply(ctx, ai.GenerateReplyRequest{
		ProviderSettings: *settings,
		SystemPrompt:     agentCtx.SystemPrompt,
		FAQContext:       faqs,
		History:          r.convertHistory(agentCtx.RecentMessages),
		CurrentMessage:   currentMsg.Content,
		Tools:            r.toolRegistry.ToOpenAITools(),
	})
	if err != nil {
		return nil, fmt.Errorf("ai generate: %w", err)
	}

	var toolCalls []ToolCall
	finalReply := resp.Content

	// If AI returned tool calls, execute them and call LLM again with results
	if resp.ToolCalls != nil && len(resp.ToolCalls) > 0 {
		for _, tc := range resp.ToolCalls {
			toolStart := time.Now()
			result, toolErr := r.toolRegistry.Execute(ctx, tc.Name, tc.Arguments)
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
			toolCalls = append(toolCalls, call)
		}

		// Build tool results message for second LLM call
		var toolResultsText string
		for _, tc := range toolCalls {
			if tc.Output != nil {
				toolResultsText += fmt.Sprintf("\n[Tool: %s]\n%s\n", tc.Name, tc.Output.Content)
			}
		}

		// Second LLM call with tool results
		if toolResultsText != "" {
			history := r.convertHistory(agentCtx.RecentMessages)
			history = append(history, ai.Message{Role: "user", Content: currentMsg.Content})
			history = append(history, ai.Message{Role: "assistant", Content: "我需要查询相关信息..."})
			history = append(history, ai.Message{Role: "user", Content: "查询结果：" + toolResultsText})

			resp2, err := r.aiProvider.GenerateReply(ctx, ai.GenerateReplyRequest{
				ProviderSettings: *settings,
				SystemPrompt:     agentCtx.SystemPrompt,
				FAQContext:       faqs,
				History:          history,
				CurrentMessage:   "请基于以上查询结果生成回复。",
				Tools:            nil, // Don't allow tool calls in second round
			})
			if err == nil && resp2.Content != "" {
				finalReply = resp2.Content
			}
		}
	}

	latencyMS := int(time.Since(start).Milliseconds())

	go func() {
		should, _ := r.summarizer.ShouldSummarize(context.Background(), req.ConversationID)
		if should {
			_ = r.summarizer.GenerateSummary(context.Background(), req.ConversationID)
		}
	}()

	return &RunResult{
		Reply:        finalReply,
		ToolCalls:    toolCalls,
		InputTokens:  resp.InputTokens,
		OutputTokens: resp.OutputTokens,
		LatencyMS:    latencyMS,
		Error:        nil,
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
