package websocket

import (
	"encoding/json"
	"strings"
	"testing"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/queue"
)

func TestBroadcastToClientsByTypeSeparatesTracePayloads(t *testing.T) {
	hub := NewHub()
	widget := &Client{conversationID: "conv-1", clientType: ClientTypeWidget, send: make(chan []byte, 1)}
	admin := &Client{conversationID: "conv-1", clientType: ClientTypeAdmin, send: make(chan []byte, 1)}
	hub.clients["conv-1"] = map[*Client]bool{widget: true, admin: true}

	hub.broadcastToClientsByType(queue.MessagePushEvent{
		ConversationID: "conv-1",
		MessageID:      "msg-1",
		Content:        "answer",
		SenderType:     "assistant",
		ReasoningTrace: &agent.ReasoningTrace{
			Steps: []agent.ReasoningStep{{
				Type:    "tool",
				Content: "sensitive result body",
				Data: map[string]interface{}{
					"tool_name":    "knowledge_search",
					"status":       "success",
					"success":      true,
					"result_count": 3,
					"api_key":      "must-not-leak",
				},
			}},
			TokenUsage: &agent.TokenUsage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15},
		},
	})

	widgetPayload := <-widget.send
	adminPayload := <-admin.send

	var widgetBody map[string]interface{}
	if err := json.Unmarshal(widgetPayload, &widgetBody); err != nil {
		t.Fatalf("unmarshal widget payload: %v", err)
	}
	if _, ok := widgetBody["processing_trace"]; !ok {
		t.Fatal("widget payload must contain processing_trace")
	}
	if _, ok := widgetBody["reasoning_trace"]; ok {
		t.Fatal("widget payload must not contain reasoning_trace")
	}
	widgetText := string(widgetPayload)
	for _, secret := range []string{"sensitive result body", "must-not-leak", "token_usage"} {
		if strings.Contains(widgetText, secret) {
			t.Fatalf("widget payload leaked %q: %s", secret, widgetText)
		}
	}

	var adminBody map[string]interface{}
	if err := json.Unmarshal(adminPayload, &adminBody); err != nil {
		t.Fatalf("unmarshal admin payload: %v", err)
	}
	if _, ok := adminBody["reasoning_trace"]; !ok {
		t.Fatal("admin payload must contain reasoning_trace")
	}
	if _, ok := adminBody["processing_trace"]; ok {
		t.Fatal("admin payload must not contain processing_trace")
	}
}
