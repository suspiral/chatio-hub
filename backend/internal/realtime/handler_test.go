package realtime

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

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

func TestAdminSSEAuthSupportsHeaderAndBearer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/events", AdminSSEAuth("secret-token"), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	cases := []struct {
		name       string
		headerName string
		headerVal  string
		wantCode   int
	}{
		{"missing token", "", "", http.StatusUnauthorized},
		{"wrong token", "X-Admin-Token", "wrong", http.StatusForbidden},
		{"valid header token", "X-Admin-Token", "secret-token", http.StatusNoContent},
		{"valid bearer token", "Authorization", "Bearer secret-token", http.StatusNoContent},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/events", nil)
			if tc.headerName != "" {
				req.Header.Set(tc.headerName, tc.headerVal)
			}
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)
			if resp.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d, body = %s", resp.Code, tc.wantCode, resp.Body.String())
			}
		})
	}
}
