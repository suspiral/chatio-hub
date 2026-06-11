package ai

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestProviderHTTPErrorRedactsSensitiveFields(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusUnauthorized,
		Body:       io.NopCloser(strings.NewReader(`{"error":"invalid key","api_key":"sk-test-secret"}`)),
	}

	err := providerHTTPError("anthropic", resp)
	got := err.Error()

	if !strings.Contains(got, "anthropic api returned status 401") {
		t.Fatalf("expected status in error, got %q", got)
	}
	if strings.Contains(got, "sk-test-secret") {
		t.Fatalf("expected secret to be redacted, got %q", got)
	}
	if !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("expected redaction marker, got %q", got)
	}
}

func TestProviderHTTPErrorTruncatesLargeBodies(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusBadRequest,
		Body:       io.NopCloser(strings.NewReader(strings.Repeat("x", maxProviderErrorBodyBytes+100))),
	}

	err := providerHTTPError("gemini", resp)
	got := err.Error()

	if !strings.Contains(got, "...[truncated]") {
		t.Fatalf("expected truncation marker, got %q", got)
	}
}
