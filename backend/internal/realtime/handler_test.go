package realtime

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"chatio-hub/backend/internal/model"
)

func TestWriteReplayedMessageUsesClientSpecificTrace(t *testing.T) {
	msg := model.Message{
		ID:         "message-1",
		Content:    "answer",
		SenderType: model.MessageSenderAssistant,
		CreatedAt:  time.Unix(1, 0).UTC(),
		ReasoningTrace: &model.ReasoningTrace{Steps: []model.ReasoningStep{{
			Type:    "reasoning",
			Content: "internal chain of thought",
		}}},
	}

	admin := httptest.NewRecorder()
	writeReplayedMessage(admin, "conversation-1", "admin", msg)
	if !strings.Contains(admin.Body.String(), `"reasoning_trace"`) {
		t.Fatalf("admin replay omitted reasoning trace: %s", admin.Body.String())
	}

	widget := httptest.NewRecorder()
	writeReplayedMessage(widget, "conversation-1", "widget", msg)
	body := widget.Body.String()
	if !strings.Contains(body, `"processing_trace"`) {
		t.Fatalf("widget replay omitted public processing trace: %s", body)
	}
	if strings.Contains(body, "internal chain of thought") || strings.Contains(body, `"reasoning_trace"`) {
		t.Fatalf("widget replay exposed admin trace: %s", body)
	}
}
