package middleware

import (
	"io"
	"net/http"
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

func TestBodySizeLimitBytesEnforcesCustomLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/small", BodySizeLimit(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	router.POST("/knowledge", BodySizeLimitBytes(MaxKnowledgeBodySize), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	payload := strings.Repeat("a", MaxBodySize+1024)

	reqSmall := httptest.NewRequest("POST", "/small", strings.NewReader(payload))
	respSmall := httptest.NewRecorder()
	router.ServeHTTP(respSmall, reqSmall)
	if respSmall.Code != 413 {
		t.Fatalf("small endpoint status = %d, want 413", respSmall.Code)
	}

	reqKnowledge := httptest.NewRequest("POST", "/knowledge", strings.NewReader(payload))
	respKnowledge := httptest.NewRecorder()
	router.ServeHTTP(respKnowledge, reqKnowledge)
	if respKnowledge.Code != 200 {
		t.Fatalf("knowledge endpoint status = %d, want 200", respKnowledge.Code)
	}
}
