package middleware

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestReadJSONBodyStringPreservesBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := `{"site_key":"demo","visitor_id":" visitor-1 ","content":"hello"}`
	req := httptest.NewRequest("POST", "/api/widget/messages", strings.NewReader(body))
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = req

	visitorID, ok := readJSONBodyString(c, "visitor_id")
	if !ok || visitorID != "visitor-1" {
		t.Fatalf("readJSONBodyString() = %q, %v; want visitor-1, true", visitorID, ok)
	}

	remaining, err := io.ReadAll(c.Request.Body)
	if err != nil {
		t.Fatalf("read restored body: %v", err)
	}
	if string(remaining) != body {
		t.Fatalf("body was consumed: got %q, want %q", remaining, body)
	}
}

func TestReadJSONBodyStringRejectsNonString(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"visitor_id":123}`))
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = req

	if value, ok := readJSONBodyString(c, "visitor_id"); ok || value != "" {
		t.Fatalf("readJSONBodyString() = %q, %v; want empty, false", value, ok)
	}
}
