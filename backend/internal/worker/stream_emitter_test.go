package worker

import (
	"context"
	"testing"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/model"
)

type recordedStreamEvent struct {
	eventType string
	sequence  int
	delta     string
	step      *messaging.StreamStep
}

type fakeMessagePublisher struct {
	events []recordedStreamEvent
}

func (p *fakeMessagePublisher) PublishMessage(context.Context, *model.Message) error {
	return nil
}

func (p *fakeMessagePublisher) PublishMessageCompleted(context.Context, string, *model.Message) error {
	return nil
}

func (p *fakeMessagePublisher) PublishStreamStarted(context.Context, string, string) error {
	p.events = append(p.events, recordedStreamEvent{eventType: "started"})
	return nil
}

func (p *fakeMessagePublisher) PublishStreamStep(_ context.Context, _, _ string, step messaging.StreamStep) error {
	copied := step
	p.events = append(p.events, recordedStreamEvent{eventType: "step", step: &copied})
	return nil
}

func (p *fakeMessagePublisher) PublishStreamDelta(_ context.Context, _, _ string, sequence int, delta string) error {
	p.events = append(p.events, recordedStreamEvent{eventType: "delta", sequence: sequence, delta: delta})
	return nil
}

func (p *fakeMessagePublisher) PublishStreamReset(context.Context, string, string) error {
	p.events = append(p.events, recordedStreamEvent{eventType: "reset"})
	return nil
}

func (p *fakeMessagePublisher) PublishStreamFailed(context.Context, string, string) error {
	p.events = append(p.events, recordedStreamEvent{eventType: "failed"})
	return nil
}

func TestStreamEmitterFlushesPendingDeltaBeforeCompletion(t *testing.T) {
	publisher := &fakeMessagePublisher{}
	emitter := newStreamEmitter(publisher, "conversation-1", "stream-1")
	ctx := context.Background()

	emitter.OnStarted(ctx)
	emitter.OnDelta(ctx, "较短的最终增量")
	if len(publisher.events) != 1 {
		t.Fatalf("delta should stay batched before Finish: %+v", publisher.events)
	}
	emitter.Finish(ctx)

	if len(publisher.events) != 2 {
		t.Fatalf("events = %+v", publisher.events)
	}
	delta := publisher.events[1]
	if delta.eventType != "delta" || delta.sequence != 1 || delta.delta != "较短的最终增量" {
		t.Fatalf("unexpected delta event: %+v", delta)
	}
}

func TestStreamEmitterResetDiscardsUnpublishedContent(t *testing.T) {
	publisher := &fakeMessagePublisher{}
	emitter := newStreamEmitter(publisher, "conversation-1", "stream-1")
	ctx := context.Background()

	emitter.OnStarted(ctx)
	emitter.OnDelta(ctx, "不能公开的内容")
	emitter.OnReset(ctx)
	emitter.OnDelta(ctx, "安全回答")
	emitter.Finish(ctx)

	if len(publisher.events) != 3 {
		t.Fatalf("events = %+v", publisher.events)
	}
	if publisher.events[1].eventType != "reset" {
		t.Fatalf("missing reset event: %+v", publisher.events)
	}
	if publisher.events[2].delta != "安全回答" {
		t.Fatalf("unexpected final delta: %+v", publisher.events[2])
	}
}

func TestStreamEmitterPublishesStepAndAutoStarts(t *testing.T) {
	publisher := &fakeMessagePublisher{}
	emitter := newStreamEmitter(publisher, "conversation-1", "stream-1")
	ctx := context.Background()

	emitter.OnStep(ctx, agent.StreamStepEvent{
		StepID:      "step-1",
		ToolName:    "knowledge_search",
		Status:      "running",
		ResultCount: -1,
	})
	emitter.OnStep(ctx, agent.StreamStepEvent{
		StepID:      "step-1",
		ToolName:    "knowledge_search",
		Status:      "success",
		DurationMS:  42,
		ResultCount: 3,
	})

	if len(publisher.events) != 3 {
		t.Fatalf("expected started + 2 step events, got %+v", publisher.events)
	}
	if publisher.events[0].eventType != "started" {
		t.Fatalf("first event = %q, want started", publisher.events[0].eventType)
	}
	if publisher.events[1].step == nil || publisher.events[1].step.Status != "running" {
		t.Fatalf("second event = %+v", publisher.events[1])
	}
	if publisher.events[2].step == nil || publisher.events[2].step.Status != "success" || publisher.events[2].step.ResultCount != 3 {
		t.Fatalf("third event = %+v", publisher.events[2])
	}
}
