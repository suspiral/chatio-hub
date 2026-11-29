package worker

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/messaging"
)

const (
	streamFlushInterval = 80 * time.Millisecond
	streamFlushRunes    = 48
)

// streamEmitter 将模型的小粒度增量合并后再发布，避免每个 Token 都产生一条
// Redis Pub/Sub 消息。发布采用 best-effort 语义，失败不会中断模型生成。
type streamEmitter struct {
	mu             sync.Mutex
	publisher      messagePublisher
	conversationID string
	streamID       string
	pending        strings.Builder
	pendingRunes   int
	sequence       int
	lastFlush      time.Time
	started        bool
}

func newStreamEmitter(publisher messagePublisher, conversationID, streamID string) *streamEmitter {
	return &streamEmitter{
		publisher:      publisher,
		conversationID: conversationID,
		streamID:       streamID,
	}
}

func (e *streamEmitter) OnStarted(ctx context.Context) {
	e.mu.Lock()
	if e.started {
		e.mu.Unlock()
		return
	}
	e.started = true
	e.lastFlush = time.Now()
	e.mu.Unlock()

	if err := e.publisher.PublishStreamStarted(ctx, e.conversationID, e.streamID); err != nil {
		e.logPublishError("started", err)
	}
}

// OnStep 实现 agent.StepStreamObserver，把 Eino Callback 触发的工具进度实时推送给客户端。
func (e *streamEmitter) OnStep(ctx context.Context, event agent.StreamStepEvent) {
	if event.StepID == "" || event.ToolName == "" {
		return
	}
	e.OnStarted(ctx)
	step := messaging.StreamStep{
		StepID:      event.StepID,
		ToolName:    event.ToolName,
		Status:      event.Status,
		DurationMS:  event.DurationMS,
		ResultCount: event.ResultCount,
	}
	if err := e.publisher.PublishStreamStep(ctx, e.conversationID, e.streamID, step); err != nil {
		e.logPublishError("step", err)
	}
}

func (e *streamEmitter) OnDelta(ctx context.Context, delta string) {
	if delta == "" {
		return
	}
	e.mu.Lock()
	e.pending.WriteString(delta)
	e.pendingRunes += utf8.RuneCountInString(delta)
	shouldFlush := e.pendingRunes >= streamFlushRunes || time.Since(e.lastFlush) >= streamFlushInterval
	e.mu.Unlock()

	if shouldFlush {
		e.flush(ctx)
	}
}

func (e *streamEmitter) OnReset(ctx context.Context) {
	e.mu.Lock()
	e.pending.Reset()
	e.pendingRunes = 0
	e.lastFlush = time.Now()
	started := e.started
	e.mu.Unlock()

	if !started {
		return
	}
	if err := e.publisher.PublishStreamReset(ctx, e.conversationID, e.streamID); err != nil {
		e.logPublishError("reset", err)
	}
}

func (e *streamEmitter) Finish(ctx context.Context) {
	e.flush(ctx)
}

func (e *streamEmitter) Fail(ctx context.Context) {
	e.mu.Lock()
	e.pending.Reset()
	e.pendingRunes = 0
	started := e.started
	e.mu.Unlock()

	if !started {
		return
	}
	if err := e.publisher.PublishStreamFailed(ctx, e.conversationID, e.streamID); err != nil {
		e.logPublishError("failed", err)
	}
}

func (e *streamEmitter) flush(ctx context.Context) {
	e.mu.Lock()
	if e.pending.Len() == 0 {
		e.mu.Unlock()
		return
	}
	delta := e.pending.String()
	e.pending.Reset()
	e.pendingRunes = 0
	e.sequence++
	seq := e.sequence
	e.lastFlush = time.Now()
	e.mu.Unlock()

	if err := e.publisher.PublishStreamDelta(ctx, e.conversationID, e.streamID, seq, delta); err != nil {
		e.logPublishError("delta", err)
	}
}

func (e *streamEmitter) logPublishError(eventType string, err error) {
	slog.Warn("发布 AI 流式事件失败",
		"event_type", eventType,
		"conversation_id", e.conversationID,
		"stream_id", e.streamID,
		"err", err,
	)
}
