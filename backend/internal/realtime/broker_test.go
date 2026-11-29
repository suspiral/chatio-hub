package realtime

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"chatio-hub/backend/internal/messaging"
)

func TestBrokerForwardsStreamDeltaWithoutReplayID(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	subscriber := &Subscriber{
		ID:             "widget-1",
		ConversationID: "conversation-1",
		ClientType:     "widget",
		Events:         make(chan Event, 1),
		ctx:            ctx,
		cancel:         cancel,
	}
	broker := &Broker{
		subscribers: map[string]map[*Subscriber]bool{
			"conversation-1": {subscriber: true},
		},
	}

	broker.broadcastToConversation(messaging.MessageEvent{
		Type:           messaging.MessageEventDelta,
		ConversationID: "conversation-1",
		StreamID:       "stream-1",
		Sequence:       2,
		Delta:          "回答增量",
	})

	event := <-subscriber.Events
	if event.ID != "" {
		t.Fatalf("transient delta must not have replay ID, got %q", event.ID)
	}
	if event.Event != string(messaging.MessageEventDelta) {
		t.Fatalf("event type = %q", event.Event)
	}
	if !strings.Contains(event.Data, `"delta":"回答增量"`) || strings.Contains(event.Data, "reasoning_trace") {
		t.Fatalf("unexpected delta payload: %s", event.Data)
	}
}

func TestBrokerConcurrentBroadcastAndUnsubscribeNoPanic(t *testing.T) {
	broker := NewBroker(nil)
	defer broker.Close()

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		sub := broker.Subscribe("conversation-race", "widget", "")
		wg.Add(2)
		go func(s *Subscriber) {
			defer wg.Done()
			for j := 0; j < 30; j++ {
				broker.broadcastToConversation(messaging.MessageEvent{
					Type:           messaging.MessageEventDelta,
					ConversationID: "conversation-race",
					StreamID:       "stream-race",
					Sequence:       j + 1,
					Delta:          "chunk",
				})
			}
		}(sub)
		go func(s *Subscriber) {
			defer wg.Done()
			broker.Unsubscribe(s)
		}(sub)
	}
	wg.Wait()

	// Close 后再次 Unsubscribe 不应阻塞
	sub := broker.Subscribe("conversation-after-close", "admin", "")
	broker.Close()
	broker.Unsubscribe(sub)
}

type flakySubscriber struct {
	attempts atomic.Int32
	ready    chan struct{}
}

func (f *flakySubscriber) SubscribeMessages(ctx context.Context, handler messaging.MessageHandler) error {
	attempt := f.attempts.Add(1)
	if attempt == 1 {
		return errors.New("redis connection reset")
	}
	handler(messaging.MessageEvent{
		Type:           messaging.MessageEventDelta,
		ConversationID: "conversation-reconnect",
		StreamID:       "stream-1",
		Sequence:       1,
		Delta:          "重连后消息",
	})
	select {
	case <-f.ready:
	default:
		close(f.ready)
	}
	<-ctx.Done()
	return ctx.Err()
}

func TestBrokerReconnectsAfterSubscribeError(t *testing.T) {
	flaky := &flakySubscriber{ready: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	broker := &Broker{
		subscribers: make(map[string]map[*Subscriber]bool),
		subscriber:  flaky,
		ctx:         ctx,
		cancel:      cancel,
		retryBase:   5 * time.Millisecond,
	}
	sub := broker.Subscribe("conversation-reconnect", "widget", "")
	go broker.subscribeToMessages()
	defer broker.Close()

	select {
	case event := <-sub.Events:
		if !strings.Contains(event.Data, `"delta":"重连后消息"`) {
			t.Fatalf("unexpected reconnected event: %s", event.Data)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for broker to reconnect and deliver event")
	}

	if flaky.attempts.Load() < 2 {
		t.Fatalf("expected reconnect attempts >= 2, got %d", flaky.attempts.Load())
	}
}

func TestBrokerSanitizesStreamStepForWidgetAndKeepsAdminDetail(t *testing.T) {
	broker := NewBroker(nil)
	defer broker.Close()

	widgetSub := broker.Subscribe("conversation-step", "widget", "")
	adminSub := broker.Subscribe("conversation-step", "admin", "")

	broker.broadcastToConversation(messaging.MessageEvent{
		Type:           messaging.MessageEventStep,
		ConversationID: "conversation-step",
		StreamID:       "stream-1",
		Step: &messaging.StreamStep{
			StepID:   "step-1",
			ToolName: "internal_secret_tool",
			Status:   "running",
		},
	})

	widgetEvent := <-widgetSub.Events
	if widgetEvent.Event != string(messaging.MessageEventStep) {
		t.Fatalf("widget event = %q", widgetEvent.Event)
	}
	if strings.Contains(widgetEvent.Data, "internal_secret_tool") {
		t.Fatalf("widget step leaked internal tool name: %s", widgetEvent.Data)
	}
	if !strings.Contains(widgetEvent.Data, "正在处理中") {
		t.Fatalf("widget step missing sanitized summary: %s", widgetEvent.Data)
	}

	adminEvent := <-adminSub.Events
	if !strings.Contains(adminEvent.Data, "internal_secret_tool") {
		t.Fatalf("admin step should preserve tool name: %s", adminEvent.Data)
	}
}
