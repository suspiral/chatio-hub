package realtime

import (
	"context"
	"strings"
	"testing"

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
