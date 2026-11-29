package ai

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cloudwego/eino-ext/components/model/claude"
	"github.com/cloudwego/eino-ext/components/model/gemini"
	"github.com/cloudwego/eino-ext/components/model/openai"
	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"google.golang.org/genai"

	"chatio-hub/backend/internal/model"
)

const (
	defaultProviderTimeout = 30 * time.Second
	defaultClaudeMaxTokens = 4096
)

// ModelFactory 负责根据配置构造 Eino 标准的 ToolCallingChatModel。
type ModelFactory interface {
	NewChatModel(ctx context.Context, settings model.AIProviderSettings) (einomodel.ToolCallingChatModel, error)
}

// EinoModelFactory 基于 CloudWeGo Eino 生态驱动 OpenAI 兼容、Claude、Gemini 与本地 Mock 模型。
type EinoModelFactory struct{}

// NewModelFactory 创建默认的 Eino 模型工厂。
func NewModelFactory() *EinoModelFactory {
	return &EinoModelFactory{}
}

// NewChatModel 根据数据库中的供应商配置创建对应的 Eino ChatModel。
func (f *EinoModelFactory) NewChatModel(
	ctx context.Context,
	settings model.AIProviderSettings,
) (einomodel.ToolCallingChatModel, error) {
	providerType := strings.TrimSpace(settings.ProviderType)
	if providerType == "" {
		providerType = "mock"
	}

	timeout := time.Duration(settings.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = defaultProviderTimeout
	}

	switch providerType {
	case "mock":
		return newMockChatModel(settings), nil

	case "openai_compatible":
		apiKey := strings.TrimSpace(settings.APIKey)
		if apiKey == "" {
			return nil, fmt.Errorf("openai_compatible requires api_key")
		}
		modelName := strings.TrimSpace(settings.Model)
		if modelName == "" {
			modelName = "gpt-4.1"
		}
		return openai.NewChatModel(ctx, &openai.ChatModelConfig{
			APIKey:  apiKey,
			BaseURL: strings.TrimSpace(settings.BaseURL),
			Model:   modelName,
			Timeout: timeout,
		})

	case "anthropic":
		apiKey := strings.TrimSpace(settings.APIKey)
		if apiKey == "" {
			return nil, fmt.Errorf("anthropic requires api_key")
		}
		modelName := strings.TrimSpace(settings.Model)
		if modelName == "" {
			modelName = "claude-3-5-sonnet-20241022"
		}
		cfg := &claude.Config{
			APIKey:         apiKey,
			Model:          modelName,
			MaxTokens:      defaultClaudeMaxTokens,
			RequestTimeout: timeout,
		}
		if baseURL := strings.TrimSpace(settings.BaseURL); baseURL != "" {
			cfg.BaseURL = &baseURL
		}
		return claude.NewChatModel(ctx, cfg)

	case "gemini":
		apiKey := strings.TrimSpace(settings.APIKey)
		if apiKey == "" {
			return nil, fmt.Errorf("gemini requires api_key")
		}
		modelName := strings.TrimSpace(settings.Model)
		if modelName == "" {
			modelName = "gemini-2.5-flash"
		}
		clientCfg := &genai.ClientConfig{
			APIKey:     apiKey,
			Backend:    genai.BackendGeminiAPI,
			HTTPClient: &http.Client{Timeout: timeout},
		}
		if baseURL := strings.TrimSpace(settings.BaseURL); baseURL != "" {
			clientCfg.HTTPOptions = genai.HTTPOptions{BaseURL: baseURL}
		}
		client, err := genai.NewClient(ctx, clientCfg)
		if err != nil {
			return nil, fmt.Errorf("init gemini client: %w", err)
		}
		return gemini.NewChatModel(ctx, &gemini.Config{
			Client: client,
			Model:  modelName,
		})

	default:
		return nil, fmt.Errorf("unsupported provider type: %s", providerType)
	}
}

// TestConnection 使用 Eino ChatModel 验证供应商连通性并返回简短响应文本。
func (f *EinoModelFactory) TestConnection(
	ctx context.Context,
	settings model.AIProviderSettings,
) (string, error) {
	cm, err := f.NewChatModel(ctx, settings)
	if err != nil {
		return "", err
	}
	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.UserMessage("Hello"),
	})
	if err != nil {
		return "", err
	}
	if resp == nil {
		return "", fmt.Errorf("empty response from model")
	}
	return resp.Content, nil
}

// mockChatModel 实现 Eino ToolCallingChatModel，用于无真实 API Key 的本地演示与离线单测。
type mockChatModel struct {
	modelName string
	tools     []*schema.ToolInfo
}

func newMockChatModel(settings model.AIProviderSettings) *mockChatModel {
	name := strings.TrimSpace(settings.Model)
	if name == "" {
		name = "mock-support-v1"
	}
	return &mockChatModel{modelName: name}
}

func (m *mockChatModel) Generate(
	_ context.Context,
	input []*schema.Message,
	_ ...einomodel.Option,
) (*schema.Message, error) {
	reply := buildMockReply(input)
	promptTokens := estimatePromptTokens(input)
	completionTokens := utf8.RuneCountInString(reply)
	return &schema.Message{
		Role:    schema.Assistant,
		Content: reply,
		ResponseMeta: &schema.ResponseMeta{
			FinishReason: "stop",
			Usage: &schema.TokenUsage{
				PromptTokens:     promptTokens,
				CompletionTokens: completionTokens,
				TotalTokens:      promptTokens + completionTokens,
			},
		},
	}, nil
}

func (m *mockChatModel) Stream(
	_ context.Context,
	input []*schema.Message,
	_ ...einomodel.Option,
) (*schema.StreamReader[*schema.Message], error) {
	reply := buildMockReply(input)
	promptTokens := estimatePromptTokens(input)
	completionTokens := utf8.RuneCountInString(reply)

	runes := []rune(reply)
	const chunkSize = 12
	chunks := make([]*schema.Message, 0, len(runes)/chunkSize+2)
	for start := 0; start < len(runes); start += chunkSize {
		end := start + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, &schema.Message{
			Role:    schema.Assistant,
			Content: string(runes[start:end]),
		})
	}
	chunks = append(chunks, &schema.Message{
		Role: schema.Assistant,
		ResponseMeta: &schema.ResponseMeta{
			FinishReason: "stop",
			Usage: &schema.TokenUsage{
				PromptTokens:     promptTokens,
				CompletionTokens: completionTokens,
				TotalTokens:      promptTokens + completionTokens,
			},
		},
	})

	return schema.StreamReaderFromArray(chunks), nil
}

func (m *mockChatModel) WithTools(tools []*schema.ToolInfo) (einomodel.ToolCallingChatModel, error) {
	copied := make([]*schema.ToolInfo, len(tools))
	copy(copied, tools)
	return &mockChatModel{
		modelName: m.modelName,
		tools:     copied,
	}, nil
}

func buildMockReply(input []*schema.Message) string {
	lastUser := ""
	for i := len(input) - 1; i >= 0; i-- {
		if input[i] != nil && input[i].Role == schema.User && strings.TrimSpace(input[i].Content) != "" {
			lastUser = strings.TrimSpace(input[i].Content)
			break
		}
	}
	if lastUser == "" {
		return "您好，我是 ChatioHub 本地演示助手。当前使用 Mock Provider，配置真实模型后即可体验完整问答与工具调用。"
	}
	return fmt.Sprintf("【Mock 演示回复】已收到您的问题：“%s”。当前运行在 Eino Mock Provider 模式，接入真实 API Key 后即可启用知识库检索与多工具协作。", lastUser)
}

func estimatePromptTokens(input []*schema.Message) int {
	total := 0
	for _, msg := range input {
		if msg != nil {
			total += utf8.RuneCountInString(msg.Content)
		}
	}
	if total == 0 {
		return 1
	}
	return total
}
