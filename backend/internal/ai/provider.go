package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"chatio-hub/backend/internal/model"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GenerateReplyRequest struct {
	ProviderSettings model.AIProviderSettings
	SystemPrompt     string
	FAQContext       []model.FAQ
	History          []Message
	CurrentMessage   string
}

type GenerateReplyResponse struct {
	Content      string
	Provider     string
	Model        string
	LatencyMS    int
	InputTokens  int
	OutputTokens int
}

type Provider interface {
	GenerateReply(ctx context.Context, req GenerateReplyRequest) (*GenerateReplyResponse, error)
}

type Router struct{}

func NewRouter() *Router {
	return &Router{}
}

func (r *Router) GenerateReply(ctx context.Context, req GenerateReplyRequest) (*GenerateReplyResponse, error) {
	switch req.ProviderSettings.ProviderType {
	case "", "mock":
		// Mock keeps the full product pipeline usable without a real model key.
		return mockReply(req), nil
	case "openai_compatible":
		return callOpenAICompatible(ctx, req)
	default:
		return nil, fmt.Errorf("unsupported provider type %q", req.ProviderSettings.ProviderType)
	}
}

func mockReply(req GenerateReplyRequest) *GenerateReplyResponse {
	start := time.Now()
	answer := "我已经收到你的问题。"
	if len(req.FAQContext) > 0 {
		answer = req.FAQContext[0].Answer
	} else if strings.TrimSpace(req.CurrentMessage) != "" {
		answer = "关于「" + strings.TrimSpace(req.CurrentMessage) + "」，我暂时没有匹配到知识库答案，可以稍后补充 FAQ 或转人工处理。"
	}

	return &GenerateReplyResponse{
		Content:      answer,
		Provider:     "mock",
		Model:        "mock-customer-service",
		LatencyMS:    int(time.Since(start).Milliseconds()),
		InputTokens:  estimateTokens(req.SystemPrompt + req.CurrentMessage),
		OutputTokens: estimateTokens(answer),
	}
}

func callOpenAICompatible(ctx context.Context, req GenerateReplyRequest) (*GenerateReplyResponse, error) {
	start := time.Now()
	settings := req.ProviderSettings
	if settings.BaseURL == "" {
		return nil, fmt.Errorf("base_url is required")
	}
	if settings.Model == "" {
		return nil, fmt.Errorf("model is required")
	}

	// OpenAI-compatible gateways expect the system instruction and FAQ context
	// to be sent as a normal chat message list.
	messages := []Message{{Role: "system", Content: buildSystemPrompt(req)}}
	messages = append(messages, req.History...)
	messages = append(messages, Message{Role: "user", Content: req.CurrentMessage})

	body := map[string]any{
		"model":    settings.Model,
		"messages": messages,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(settings.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if settings.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+settings.APIKey)
	}

	client := http.Client{Timeout: time.Duration(settings.TimeoutSeconds) * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("model api returned status %d", resp.StatusCode)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("model api returned no choices")
	}

	return &GenerateReplyResponse{
		Content:      parsed.Choices[0].Message.Content,
		Provider:     settings.ProviderType,
		Model:        settings.Model,
		LatencyMS:    int(time.Since(start).Milliseconds()),
		InputTokens:  parsed.Usage.PromptTokens,
		OutputTokens: parsed.Usage.CompletionTokens,
	}, nil
}

func buildSystemPrompt(req GenerateReplyRequest) string {
	var builder strings.Builder
	builder.WriteString(req.SystemPrompt)
	if len(req.FAQContext) > 0 {
		builder.WriteString("\n\n参考 FAQ：\n")
		for _, faq := range req.FAQContext {
			builder.WriteString("Q: ")
			builder.WriteString(faq.Question)
			builder.WriteString("\nA: ")
			builder.WriteString(faq.Answer)
			builder.WriteString("\n")
		}
	}
	return builder.String()
}

func estimateTokens(text string) int {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0
	}
	// The mock provider has no tokenizer; this rough estimate is only for demo logs.
	return len([]rune(text)) / 2
}
