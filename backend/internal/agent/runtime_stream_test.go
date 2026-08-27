package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/model"
)

type fakeStreamAttempt struct {
	chunks []string
	result string
}

type fakeStreamingProvider struct {
	responses      []fakeResponse
	responseIndex  int
	streamAttempts []fakeStreamAttempt
	streamIndex    int
}

func (f *fakeStreamingProvider) GenerateReply(
	context.Context,
	ai.GenerateReplyRequest,
) (*ai.GenerateReplyResponse, error) {
	if f.responseIndex >= len(f.responses) {
		return &ai.GenerateReplyResponse{Content: "非流式草稿"}, nil
	}
	response := f.responses[f.responseIndex]
	f.responseIndex++
	return &ai.GenerateReplyResponse{
		Content:      response.content,
		ToolCalls:    response.toolCalls,
		InputTokens:  10,
		OutputTokens: 5,
	}, nil
}

func (f *fakeStreamingProvider) GenerateReplyStream(
	_ context.Context,
	_ ai.GenerateReplyRequest,
	onDelta ai.StreamDeltaHandler,
) (*ai.GenerateReplyResponse, error) {
	attempt := f.streamAttempts[f.streamIndex]
	f.streamIndex++
	for _, chunk := range attempt.chunks {
		if err := onDelta(chunk); err != nil {
			return nil, err
		}
	}
	return &ai.GenerateReplyResponse{
		Content:      attempt.result,
		InputTokens:  20,
		OutputTokens: 8,
	}, nil
}

type recordingStreamObserver struct {
	started int
	resets  int
	content string
}

func (o *recordingStreamObserver) OnStarted(context.Context) {
	o.started++
}

func (o *recordingStreamObserver) OnDelta(_ context.Context, delta string) {
	o.content += delta
}

func (o *recordingStreamObserver) OnReset(context.Context) {
	o.resets++
	o.content = ""
}

func TestRuntimeStreamsOnlyFinalAnswerAfterToolExecution(t *testing.T) {
	toolCalls := 0
	provider := &fakeStreamingProvider{
		responses: []fakeResponse{
			{
				content: "内部工具决策",
				toolCalls: []ai.ToolCall{{
					ID:        "call-1",
					Name:      "tool_a",
					Arguments: json.RawMessage(`{}`),
				}},
			},
			{content: "这是一段不应推送的非流式草稿"},
		},
		streamAttempts: []fakeStreamAttempt{{
			chunks: []string{"这是", "最终", "回答"},
			result: "这是最终回答",
		}},
	}
	factory := &fakeToolFactory{tools: []ToolRegistration{{
		Tool:              &countingTool{name: "tool_a", callCount: &toolCalls},
		MaxCalls:          2,
		ForceFinalOnLimit: false,
	}}}
	observer := &recordingStreamObserver{}

	result, err := NewRuntime(provider, factory).Run(context.Background(), RunRequest{
		ConversationID: "conversation-1",
		CurrentMessage: model.Message{ID: "message-1", Content: "测试工具流式回答"},
		AIProviderSettings: model.AIProviderSettings{
			ProviderType: "openai_compatible",
			Model:        "test-model",
		},
		StreamObserver: observer,
	})
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if result.Reply != "这是最终回答" || observer.content != result.Reply {
		t.Fatalf("reply = %q, streamed = %q", result.Reply, observer.content)
	}
	if strings.Contains(observer.content, "内部工具决策") || strings.Contains(observer.content, "非流式草稿") {
		t.Fatalf("stream exposed an internal round: %q", observer.content)
	}
	if observer.started != 1 || provider.streamIndex != 1 || toolCalls != 1 {
		t.Fatalf("started=%d streams=%d tool_calls=%d", observer.started, provider.streamIndex, toolCalls)
	}
}

func TestRuntimeResetsStreamWhenInternalProtocolAppears(t *testing.T) {
	provider := &fakeStreamingProvider{
		streamAttempts: []fakeStreamAttempt{
			{
				chunks: []string{"即将回答", "<tool_", "call>secret"},
				result: "即将回答<tool_call>secret",
			},
			{
				chunks: []string{"安全的", "最终回答"},
				result: "安全的最终回答",
			},
		},
	}
	observer := &recordingStreamObserver{}
	runtime := NewRuntime(provider, &fakeToolFactory{})

	resp, err := runtime.generateFinalReplyStream(
		context.Background(),
		provider,
		model.AIProviderSettings{ProviderType: "openai_compatible", Model: "test-model"},
		"system",
		nil,
		observer,
	)
	if err != nil {
		t.Fatalf("generate final stream: %v", err)
	}
	if observer.resets != 1 {
		t.Fatalf("reset count = %d, want 1", observer.resets)
	}
	if observer.content != "安全的最终回答" || resp.Content != observer.content {
		t.Fatalf("reply = %q, streamed = %q", resp.Content, observer.content)
	}
	if strings.Contains(observer.content, "secret") || strings.Contains(observer.content, "tool_call") {
		t.Fatalf("stream exposed internal protocol: %q", observer.content)
	}
}
