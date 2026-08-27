package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"chatio-hub/backend/internal/model"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content,omitempty"`
	// ToolCalls carries the assistant's tool call requests. Only set on
	// assistant messages that requested tool execution. The runtime echoes these
	// back into the next request so the model can attribute results.
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	// ToolCallID ties a tool-role message to the assistant tool call it answers.
	// Required by the OpenAI chat completions API for role="tool" messages.
	ToolCallID string `json:"tool_call_id,omitempty"`
}

type ToolCall struct {
	ID string `json:"id,omitempty"`
	// Type is "function" for OpenAI-compatible tool calls. Some gateways
	// (DeepSeek) reject the request when this field is missing on tool_calls
	// entries or on tool result messages.
	Type string `json:"type,omitempty"`
	// Function wraps the name and arguments in a nested object, as required by
	// OpenAI and DeepSeek APIs. When present, it's serialized to JSON; when nil,
	// the field is omitted entirely.
	Function *ToolFunction `json:"function,omitempty"`

	// Name and Arguments are internal fields used by the runtime for tool
	// execution. They're not sent to the API (json:"-" tag) to avoid conflicts
	// with the nested Function object.
	Name      string          `json:"-"`
	Arguments json.RawMessage `json:"-"`
}

type ToolFunction struct {
	Name string `json:"name"`
	// Arguments is JSON encoded as a string by the OpenAI chat-completions
	// protocol (for example, `{"query":"..."}`). Keep it separate from the
	// RawMessage used internally to execute the tool.
	Arguments string `json:"arguments"`
}

type GenerateReplyRequest struct {
	ProviderSettings model.AIProviderSettings
	SystemPrompt     string
	History          []Message
	CurrentMessage   string
	Tools            []map[string]interface{}
}

type GenerateReplyResponse struct {
	Content      string
	Provider     string
	Model        string
	LatencyMS    int
	InputTokens  int
	OutputTokens int
	ToolCalls    []ToolCall
}

type Provider interface {
	GenerateReply(ctx context.Context, req GenerateReplyRequest) (*GenerateReplyResponse, error)
}

// StreamDeltaHandler 接收模型最终回答的一段文本增量。
// reasoning_content 和工具调用由 Provider 内部解析，不会传给该回调。
type StreamDeltaHandler func(delta string) error

// StreamingProvider 是支持流式生成的可选能力。
// Runtime 会通过类型断言使用它，不支持流式的 Provider 仍可继续使用 GenerateReply。
type StreamingProvider interface {
	GenerateReplyStream(
		ctx context.Context,
		req GenerateReplyRequest,
		onDelta StreamDeltaHandler,
	) (*GenerateReplyResponse, error)
}

type ProviderFunc func(context.Context, GenerateReplyRequest) (*GenerateReplyResponse, error)

type ProviderMetadata struct {
	Name           string
	DefaultBaseURL string
	DefaultModel   string
	RequiresAPIKey bool
	Description    string
}

var providers = map[string]ProviderFunc{
	"mock":              callMock,
	"openai_compatible": callOpenAICompatible,
	"anthropic":         callAnthropic,
	"gemini":            callGemini,
}

var providerMetadata = map[string]ProviderMetadata{
	"mock": {
		Name:           "Mock Provider",
		RequiresAPIKey: false,
		Description:    "Local test provider, no API key required",
	},
	"openai_compatible": {
		Name:           "OpenAI Compatible",
		DefaultBaseURL: "https://api.openai.com/v1",
		DefaultModel:   "gpt-4.1",
		RequiresAPIKey: true,
		Description:    "OpenAI or compatible endpoints (vLLM, LocalAI, Ollama)",
	},
	"anthropic": {
		Name:           "Claude (Anthropic)",
		DefaultBaseURL: "https://api.anthropic.com",
		DefaultModel:   "claude-sonnet-4-6",
		RequiresAPIKey: true,
		Description:    "Anthropic Claude via Messages API",
	},
	"gemini": {
		Name:           "Google Gemini",
		DefaultBaseURL: "https://generativelanguage.googleapis.com/v1",
		DefaultModel:   "gemini-2.5-flash",
		RequiresAPIKey: true,
		Description:    "Google Gemini via generateContent API",
	},
}

const maxProviderErrorBodyBytes = 2048
const defaultProviderTimeoutSeconds = 30
const providerTransientRetryDelay = 250 * time.Millisecond

var sensitiveLogValuePattern = regexp.MustCompile(`(?i)((api[_-]?key|authorization|x-api-key|x-goog-api-key|token|secret)"?\s*[:=]\s*"?)[^",\s}]+`)

type Router struct{}

func NewRouter() *Router {
	return &Router{}
}

func (r *Router) GenerateReply(ctx context.Context, req GenerateReplyRequest) (*GenerateReplyResponse, error) {
	providerType := req.ProviderSettings.ProviderType
	if providerType == "" {
		providerType = "mock"
	}

	fn := providers[providerType]
	if fn == nil {
		return nil, fmt.Errorf("unsupported provider type %q", providerType)
	}

	return fn(ctx, req)
}

// GenerateReplyStream 使用供应商的流式接口生成最终回答。
// 第一阶段只实现当前实际使用的 OpenAI Compatible 协议；其他供应商由 Runtime
// 自动回退到非流式调用，不改变原有行为。
func (r *Router) GenerateReplyStream(
	ctx context.Context,
	req GenerateReplyRequest,
	onDelta StreamDeltaHandler,
) (*GenerateReplyResponse, error) {
	providerType := req.ProviderSettings.ProviderType
	if providerType == "" {
		providerType = "mock"
	}
	if providerType != "openai_compatible" {
		return nil, fmt.Errorf("provider %q does not support streaming", providerType)
	}
	return callOpenAICompatibleStream(ctx, req, onDelta)
}

func GetProviderMetadata(providerType string) (ProviderMetadata, bool) {
	meta, ok := providerMetadata[providerType]
	return meta, ok
}

func ListProviderTypes() []string {
	types := make([]string, 0, len(providerMetadata))
	for t := range providerMetadata {
		types = append(types, t)
	}
	return types
}

func callMock(ctx context.Context, req GenerateReplyRequest) (*GenerateReplyResponse, error) {
	start := time.Now()
	answer := "我已经收到你的问题。"
	if strings.TrimSpace(req.CurrentMessage) != "" {
		answer = "关于「" + strings.TrimSpace(req.CurrentMessage) + "」的问题已收到。"
	}

	return &GenerateReplyResponse{
		Content:      answer,
		Provider:     "mock",
		Model:        "mock-customer-service",
		LatencyMS:    int(time.Since(start).Milliseconds()),
		InputTokens:  estimateTokens(req.SystemPrompt + req.CurrentMessage),
		OutputTokens: estimateTokens(answer),
	}, nil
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

	body := buildOpenAICompatibleBody(req, false)
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(settings.BaseURL, "/") + "/chat/completions"
	client := http.Client{Timeout: providerTimeout(settings.TimeoutSeconds)}
	resp, attempts, err := doProviderJSONRequest(ctx, &client, endpoint, bodyBytes, func(httpReq *http.Request) {
		if settings.APIKey != "" {
			httpReq.Header.Set("Authorization", "Bearer "+settings.APIKey)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("openai_compatible request failed after %d attempt(s): %w", attempts, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, providerHTTPError("openai_compatible", resp)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				ToolCalls []struct {
					ID       string `json:"id"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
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

	var toolCalls []ToolCall
	if parsed.Choices[0].Message.ToolCalls != nil {
		for _, tc := range parsed.Choices[0].Message.ToolCalls {
			toolCalls = append(toolCalls, ToolCall{
				ID:   tc.ID,
				Type: "function",
				Function: &ToolFunction{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
				// Fill internal fields for runtime tool execution
				Name:      tc.Function.Name,
				Arguments: json.RawMessage(tc.Function.Arguments),
			})
		}
	}

	return &GenerateReplyResponse{
		Content:      parsed.Choices[0].Message.Content,
		Provider:     settings.ProviderType,
		Model:        settings.Model,
		LatencyMS:    int(time.Since(start).Milliseconds()),
		InputTokens:  parsed.Usage.PromptTokens,
		OutputTokens: parsed.Usage.CompletionTokens,
		ToolCalls:    toolCalls,
	}, nil
}

// callOpenAICompatibleStream 解析 OpenAI Compatible 的 SSE 增量响应。
// 这里只向上层转发 delta.content；思考内容和工具协议始终留在后端。
func callOpenAICompatibleStream(
	ctx context.Context,
	req GenerateReplyRequest,
	onDelta StreamDeltaHandler,
) (*GenerateReplyResponse, error) {
	start := time.Now()
	settings := req.ProviderSettings
	if settings.BaseURL == "" {
		return nil, fmt.Errorf("base_url is required")
	}
	if settings.Model == "" {
		return nil, fmt.Errorf("model is required")
	}

	bodyBytes, err := json.Marshal(buildOpenAICompatibleBody(req, true))
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(settings.BaseURL, "/") + "/chat/completions"
	client := http.Client{Timeout: providerTimeout(settings.TimeoutSeconds)}
	resp, attempts, err := doProviderJSONRequest(ctx, &client, endpoint, bodyBytes, func(httpReq *http.Request) {
		if settings.APIKey != "" {
			httpReq.Header.Set("Authorization", "Bearer "+settings.APIKey)
		}
		httpReq.Header.Set("Accept", "text/event-stream")
	})
	if err != nil {
		return nil, fmt.Errorf("openai_compatible stream request failed after %d attempt(s): %w", attempts, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, providerHTTPError("openai_compatible", resp)
	}

	type streamChunk struct {
		Choices []struct {
			Delta struct {
				Content string `json:"content"`
				// reasoning_content 可能由思考模型返回，但不会向访客转发。
				ReasoningContent string `json:"reasoning_content"`
			} `json:"delta"`
			FinishReason *string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}

	scanner := bufio.NewScanner(resp.Body)
	// 工具参数或网关附加字段可能让单行超过 Scanner 默认的 64 KiB。
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	var content strings.Builder
	inputTokens := 0
	outputTokens := 0
	receivedChunk := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}

		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return nil, fmt.Errorf("parse openai_compatible stream chunk: %w", err)
		}
		receivedChunk = true
		if chunk.Usage.PromptTokens > 0 || chunk.Usage.CompletionTokens > 0 {
			inputTokens = chunk.Usage.PromptTokens
			outputTokens = chunk.Usage.CompletionTokens
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content == "" {
				continue
			}
			content.WriteString(choice.Delta.Content)
			if onDelta != nil {
				if err := onDelta(choice.Delta.Content); err != nil {
					return nil, fmt.Errorf("handle stream delta: %w", err)
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read openai_compatible stream: %w", err)
	}
	if !receivedChunk {
		return nil, fmt.Errorf("model stream returned no chunks")
	}

	return &GenerateReplyResponse{
		Content:      content.String(),
		Provider:     settings.ProviderType,
		Model:        settings.Model,
		LatencyMS:    int(time.Since(start).Milliseconds()),
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
	}, nil
}

// buildOpenAICompatibleBody 构造普通请求与流式请求共用的请求体。
func buildOpenAICompatibleBody(req GenerateReplyRequest, stream bool) map[string]any {
	messages := []Message{{Role: "system", Content: buildSystemPrompt(req)}}
	messages = append(messages, req.History...)
	// Agent 工具循环会把用户消息和工具结果写入 History；只有传入新的
	// CurrentMessage 时才追加新的 user 消息，避免同一问题重复出现。
	if req.CurrentMessage != "" {
		messages = append(messages, Message{Role: "user", Content: req.CurrentMessage})
	}

	body := map[string]any{
		"model":    req.ProviderSettings.Model,
		"messages": messages,
	}
	if len(req.Tools) > 0 {
		body["tools"] = req.Tools
		body["tool_choice"] = "auto"
	}
	if stream {
		body["stream"] = true
		body["stream_options"] = map[string]any{"include_usage": true}
	}
	return body
}

func callAnthropic(ctx context.Context, req GenerateReplyRequest) (*GenerateReplyResponse, error) {
	start := time.Now()
	settings := req.ProviderSettings

	baseURL := settings.BaseURL
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}
	if settings.Model == "" {
		return nil, fmt.Errorf("model is required")
	}
	if settings.APIKey == "" {
		return nil, fmt.Errorf("anthropic requires api_key")
	}

	// Build messages list (without system message)
	messages := make([]map[string]string, 0, len(req.History)+1)
	for _, msg := range req.History {
		// Anthropic has its own tool API which this MVP does not exercise; skip
		// any tool-role messages defensively (they only appear when a provider
		// that supports tools was used earlier in the same conversation).
		if msg.Role == "tool" {
			continue
		}
		messages = append(messages, map[string]string{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}
	if req.CurrentMessage != "" {
		messages = append(messages, map[string]string{
			"role":    "user",
			"content": req.CurrentMessage,
		})
	}

	body := map[string]any{
		"model":      settings.Model,
		"max_tokens": 4096,
		"system":     buildSystemPrompt(req),
		"messages":   messages,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(baseURL, "/") + "/v1/messages"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", settings.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	client := http.Client{Timeout: providerTimeout(settings.TimeoutSeconds)}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, providerHTTPError("anthropic", resp)
	}

	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("failed to parse anthropic response: %w", err)
	}
	if len(parsed.Content) == 0 {
		return nil, fmt.Errorf("anthropic api returned no content")
	}

	return &GenerateReplyResponse{
		Content:      parsed.Content[0].Text,
		Provider:     "anthropic",
		Model:        settings.Model,
		LatencyMS:    int(time.Since(start).Milliseconds()),
		InputTokens:  parsed.Usage.InputTokens,
		OutputTokens: parsed.Usage.OutputTokens,
	}, nil
}

func callGemini(ctx context.Context, req GenerateReplyRequest) (*GenerateReplyResponse, error) {
	start := time.Now()
	settings := req.ProviderSettings

	baseURL := settings.BaseURL
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com/v1"
	}
	if settings.Model == "" {
		return nil, fmt.Errorf("model is required")
	}
	if settings.APIKey == "" {
		return nil, fmt.Errorf("gemini requires api_key")
	}

	// Build Gemini contents format
	contents := make([]map[string]any, 0, len(req.History)+1)
	for _, msg := range req.History {
		role := msg.Role
		if role == "assistant" {
			role = "model" // Gemini uses "model" instead of "assistant"
		} else if role == "system" {
			// Gemini doesn't support system role in history, skip it
			continue
		} else if role == "tool" {
			// Gemini tool results use a different shape; skip defensively.
			continue
		}
		contents = append(contents, map[string]any{
			"role": role,
			"parts": []map[string]string{
				{"text": msg.Content},
			},
		})
	}
	if req.CurrentMessage != "" {
		contents = append(contents, map[string]any{
			"role": "user",
			"parts": []map[string]string{
				{"text": req.CurrentMessage},
			},
		})
	}

	body := map[string]any{
		"contents": contents,
		"systemInstruction": map[string]any{
			"parts": []map[string]string{
				{"text": buildSystemPrompt(req)},
			},
		},
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	// Use header for API key to avoid logging in URLs
	endpoint := fmt.Sprintf("%s/models/%s:generateContent",
		strings.TrimRight(baseURL, "/"), settings.Model)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", settings.APIKey)

	client := http.Client{Timeout: providerTimeout(settings.TimeoutSeconds)}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gemini request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, providerHTTPError("gemini", resp)
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		UsageMetadata struct {
			PromptTokenCount     int `json:"promptTokenCount"`
			CandidatesTokenCount int `json:"candidatesTokenCount"`
		} `json:"usageMetadata"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("failed to parse gemini response: %w", err)
	}
	if len(parsed.Candidates) == 0 {
		return nil, fmt.Errorf("gemini api returned no candidates (possibly filtered by safety settings)")
	}
	if len(parsed.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("gemini api returned empty content")
	}

	return &GenerateReplyResponse{
		Content:      parsed.Candidates[0].Content.Parts[0].Text,
		Provider:     "gemini",
		Model:        settings.Model,
		LatencyMS:    int(time.Since(start).Milliseconds()),
		InputTokens:  parsed.UsageMetadata.PromptTokenCount,
		OutputTokens: parsed.UsageMetadata.CandidatesTokenCount,
	}, nil
}

func buildSystemPrompt(req GenerateReplyRequest) string {
	return req.SystemPrompt
}

func estimateTokens(text string) int {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0
	}
	// The mock provider has no tokenizer; this rough estimate is only for demo logs.
	return len([]rune(text)) / 2
}

func providerTimeout(timeoutSeconds int) time.Duration {
	if timeoutSeconds <= 0 {
		timeoutSeconds = defaultProviderTimeoutSeconds
	}
	return time.Duration(timeoutSeconds) * time.Second
}

func doProviderJSONRequest(ctx context.Context, client *http.Client, endpoint string, bodyBytes []byte, applyHeaders func(*http.Request)) (*http.Response, int, error) {
	const maxAttempts = 2

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
		if err != nil {
			return nil, attempt, err
		}
		httpReq.Header.Set("Content-Type", "application/json")
		if applyHeaders != nil {
			applyHeaders(httpReq)
		}

		resp, err := client.Do(httpReq)
		if err == nil {
			return resp, attempt, nil
		}

		lastErr = err
		if attempt == maxAttempts || ctx.Err() != nil || !isTransientProviderError(err) {
			return nil, attempt, err
		}

		timer := time.NewTimer(providerTransientRetryDelay)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return nil, attempt, ctx.Err()
		}
	}

	return nil, maxAttempts, lastErr
}

func isTransientProviderError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) {
		return true
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}

	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "server closed idle connection") ||
		strings.Contains(msg, "unexpected eof") ||
		strings.Contains(msg, "stream error")
}

func providerHTTPError(provider string, resp *http.Response) error {
	body := readProviderErrorBody(resp)
	if body == "" {
		return fmt.Errorf("%s api returned status %d", provider, resp.StatusCode)
	}
	return fmt.Errorf("%s api returned status %d: %s", provider, resp.StatusCode, body)
}

func readProviderErrorBody(resp *http.Response) string {
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxProviderErrorBodyBytes+1))
	if err != nil {
		return ""
	}

	truncated := len(data) > maxProviderErrorBodyBytes
	if truncated {
		data = data[:maxProviderErrorBodyBytes]
	}

	body := strings.TrimSpace(string(data))
	if body == "" {
		return ""
	}
	body = strings.Join(strings.Fields(body), " ")
	body = sensitiveLogValuePattern.ReplaceAllString(body, "${1}[REDACTED]")
	if truncated {
		body += " ...[truncated]"
	}
	return body
}
