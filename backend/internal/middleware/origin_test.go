package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidateOriginBodyFallbackPreservesJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := NewSiteOriginValidator(func(context.Context, string) ([]string, error) {
		return nil, nil
	})
	router := gin.New()
	router.POST("/widget", validator.ValidateOrigin(), func(c *gin.Context) {
		var body struct {
			SiteKey string `json:"site_key"`
			Content string `json:"content"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.String(http.StatusBadRequest, err.Error())
			return
		}
		c.JSON(http.StatusOK, body)
	})

	req := httptest.NewRequest(http.MethodPost, "/widget", strings.NewReader(`{"site_key":"demo","content":"hello"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"content":"hello"`) {
		t.Fatalf("handler did not receive restored body: %s", resp.Body.String())
	}
}

func TestValidateOriginRejectsDisallowedOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := NewSiteOriginValidator(func(context.Context, string) ([]string, error) {
		return []string{"https://allowed.example"}, nil
	})
	router := gin.New()
	router.GET("/widget", validator.ValidateOrigin(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/widget?site_key=demo", nil)
	req.Header.Set("Origin", "https://blocked.example")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusForbidden)
	}
	if strings.Contains(resp.Body.String(), "allowed.example") || strings.Contains(resp.Body.String(), "allowed_origins") {
		t.Fatalf("403 response leaked allowed_origins: %s", resp.Body.String())
	}
}

func TestValidateOriginAllowsEquivalentLoopbackOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := NewSiteOriginValidator(func(context.Context, string) ([]string, error) {
		return []string{"http://localhost:5173"}, nil
	})
	router := gin.New()
	router.GET("/widget", validator.ValidateOrigin(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/widget?site_key=demo", nil)
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d, body = %s", resp.Code, http.StatusNoContent, resp.Body.String())
	}
}

func TestValidateOriginRejectsLoopbackWithDifferentPort(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := NewSiteOriginValidator(func(context.Context, string) ([]string, error) {
		return []string{"http://localhost:5173"}, nil
	})
	router := gin.New()
	router.GET("/widget", validator.ValidateOrigin(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/widget?site_key=demo", nil)
	req.Header.Set("Origin", "http://127.0.0.1:3000")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusForbidden)
	}
	if strings.Contains(resp.Body.String(), "allowed.example") || strings.Contains(resp.Body.String(), "allowed_origins") {
		t.Fatalf("403 response leaked allowed_origins: %s", resp.Body.String())
	}
}
