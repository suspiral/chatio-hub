package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"

	"chatio-hub/backend/internal/model"
)

type recordingStreamObserver struct {
	started int
	resets  int
	content string
	steps   []StreamStepEvent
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

func (o *recordingStreamObserver) OnStep(_ context.Context, step StreamStepEvent) {
	o.steps = append(o.steps, step)
}

func TestRuntimeStreamsDirectAnswerWithoutTools(t *testing.T) {
	cm := &fakeChatModel{
		turns: []fakeTurn{
			{chunks: []string{"你好，", "这里是", "实时流式回答"}},
		},
	}
	observer := &recordingStreamObserver{}

	result, err := NewRuntime(cm, &fakeToolFactory{}).Run(context.Background(), RunRequest{
		ConversationID:     "conversation-direct",
		CurrentMessage:     model.Message{ID: "message-1", Content: "你好"},
		AIProviderSettings: model.AIProviderSettings{ProviderType: "anthropic", Model: "claude-test"},
		StreamObserver:     observer,
	})
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if result.Reply != "你好，这里是实时流式回答" || observer.content != result.Reply {
		t.Fatalf("reply = %q, streamed = %q", result.Reply, observer.content)
	}
	if observer.started != 1 || cm.streamCalls != 1 || cm.generateCalls != 0 {
		t.Fatalf("started=%d streamCalls=%d generateCalls=%d", observer.started, cm.streamCalls, cm.generateCalls)
	}
}

func TestRuntimeStreamsFinalAnswerInSinglePassAfterToolExecution(t *testing.T) {
	toolCalls := 0
	cm := &fakeChatModel{
		turns: []fakeTurn{
			{
				content:   "内部工具决策",
				toolCalls: []schema.ToolCall{makeToolCall("call-1", "tool_a", `{}`)},
			},
			{
				chunks: []string{"这是", "最终", "回答"},
			},
		},
	}
	factory := &fakeToolFactory{tools: []ToolRegistration{{
		Tool:     &countingTool{name: "tool_a", callCount: &toolCalls},
		MaxCalls: 2,
	}}}
	observer := &recordingStreamObserver{}

	result, err := NewRuntime(cm, factory).Run(context.Background(), RunRequest{
		ConversationID:     "conversation-1",
		CurrentMessage:     model.Message{ID: "message-1", Content: "测试工具流式回答"},
		AIProviderSettings: model.AIProviderSettings{ProviderType: "openai_compatible", Model: "test-model"},
		StreamObserver:     observer,
	})
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if result.Reply != "这是最终回答" || observer.content != result.Reply {
		t.Fatalf("reply = %q, streamed = %q", result.Reply, observer.content)
	}
	if strings.Contains(observer.content, "内部工具决策") {
		t.Fatalf("stream exposed an internal round: %q", observer.content)
	}
	// 一轮工具决策 + 一轮最终流式回答，共 2 次模型流调用，不再额外重复调用第 3 次
	if observer.started != 1 || cm.streamCalls != 2 || toolCalls != 1 {
		t.Fatalf("started=%d streamCalls=%d toolCalls=%d", observer.started, cm.streamCalls, toolCalls)
	}
	// 验证 Eino Callback 触发了实时工具进度（开始 -> 完成）
	if len(observer.steps) != 2 {
		t.Fatalf("expected 2 live step events (running + success), got %+v", observer.steps)
	}
	if observer.steps[0].ToolName != "tool_a" || observer.steps[0].Status != "running" {
		t.Fatalf("first live step = %+v", observer.steps[0])
	}
	if observer.steps[1].StepID != observer.steps[0].StepID || observer.steps[1].Status != "success" {
		t.Fatalf("second live step = %+v", observer.steps[1])
	}
}

func TestRuntimeResetsStreamWhenInternalProtocolAppears(t *testing.T) {
	cm := &fakeChatModel{
		turns: []fakeTurn{
			{chunks: []string{"即将回答", "<tool_", "call>secret"}},
			{chunks: []string{"安全的", "最终回答"}},
		},
	}
	observer := &recordingStreamObserver{}

	result, err := NewRuntime(cm, &fakeToolFactory{}).Run(context.Background(), RunRequest{
		ConversationID:     "conversation-leak",
		CurrentMessage:     model.Message{ID: "message-1", Content: "测试协议过滤"},
		AIProviderSettings: model.AIProviderSettings{ProviderType: "openai_compatible", Model: "test-model"},
		StreamObserver:     observer,
	})
	if err != nil {
		t.Fatalf("Runtime.Run failed: %v", err)
	}
	if observer.resets != 1 {
		t.Fatalf("reset count = %d, want 1", observer.resets)
	}
	if observer.content != "安全的最终回答" || result.Reply != observer.content {
		t.Fatalf("reply = %q, streamed = %q", result.Reply, observer.content)
	}
	if strings.Contains(observer.content, "secret") || strings.Contains(observer.content, "tool_call") {
		t.Fatalf("stream exposed internal protocol: %q", observer.content)
	}
}
