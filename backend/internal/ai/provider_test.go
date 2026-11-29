package ai

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"

	"chatio-hub/backend/internal/model"
)

func TestModelFactoryMockGenerateAndStream(t *testing.T) {
	factory := NewModelFactory()
	cm, err := factory.NewChatModel(context.Background(), model.AIProviderSettings{
		ProviderType: "mock",
		Model:        "mock-v1",
	})
	if err != nil {
		t.Fatalf("NewChatModel(mock) failed: %v", err)
	}

	input := []*schema.Message{schema.UserMessage("如何部署 ChatioHub")}
	resp, err := cm.Generate(context.Background(), input)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if !strings.Contains(resp.Content, "如何部署 ChatioHub") {
		t.Fatalf("unexpected mock reply: %q", resp.Content)
	}
	if resp.ResponseMeta == nil || resp.ResponseMeta.Usage == nil || resp.ResponseMeta.Usage.TotalTokens <= 0 {
		t.Fatalf("expected mock token usage, got %+v", resp.ResponseMeta)
	}

	reader, err := cm.Stream(context.Background(), input)
	if err != nil {
		t.Fatalf("Stream failed: %v", err)
	}
	defer reader.Close()

	var streamed strings.Builder
	var usage *schema.TokenUsage
	for {
		chunk, recvErr := reader.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			t.Fatalf("Stream Recv failed: %v", recvErr)
		}
		streamed.WriteString(chunk.Content)
		if chunk.ResponseMeta != nil && chunk.ResponseMeta.Usage != nil {
			usage = chunk.ResponseMeta.Usage
		}
	}
	if streamed.String() != resp.Content {
		t.Fatalf("streamed = %q, want %q", streamed.String(), resp.Content)
	}
	if usage == nil || usage.TotalTokens <= 0 {
		t.Fatalf("expected stream token usage, got %+v", usage)
	}
}

func TestModelFactoryValidatesRequiredSettings(t *testing.T) {
	factory := NewModelFactory()

	cases := []struct {
		name     string
		settings model.AIProviderSettings
	}{
		{name: "openai missing key", settings: model.AIProviderSettings{ProviderType: "openai_compatible"}},
		{name: "anthropic missing key", settings: model.AIProviderSettings{ProviderType: "anthropic"}},
		{name: "gemini missing key", settings: model.AIProviderSettings{ProviderType: "gemini"}},
		{name: "unsupported provider", settings: model.AIProviderSettings{ProviderType: "unknown_provider"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := factory.NewChatModel(context.Background(), tc.settings); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestModelFactoryConstructsRealProviderDrivers(t *testing.T) {
	factory := NewModelFactory()
	ctx := context.Background()

	providers := []model.AIProviderSettings{
		{
			ProviderType:   "openai_compatible",
			BaseURL:        "https://api.deepseek.com/v1",
			Model:          "deepseek-chat",
			APIKey:         "test-key",
			TimeoutSeconds: 15,
		},
		{
			ProviderType:   "anthropic",
			BaseURL:        "https://api.anthropic.com",
			Model:          "claude-3-5-sonnet-20241022",
			APIKey:         "test-key",
			TimeoutSeconds: 15,
		},
		{
			ProviderType:   "gemini",
			Model:          "gemini-2.5-flash",
			APIKey:         "test-key",
			TimeoutSeconds: 15,
		},
	}

	for _, settings := range providers {
		t.Run(settings.ProviderType, func(t *testing.T) {
			cm, err := factory.NewChatModel(ctx, settings)
			if err != nil {
				t.Fatalf("NewChatModel(%s) failed: %v", settings.ProviderType, err)
			}
			if cm == nil {
				t.Fatalf("NewChatModel(%s) returned nil", settings.ProviderType)
			}
		})
	}
}
