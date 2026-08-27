package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"chatio-hub/backend/internal/model"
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

func TestIsTransientProviderError(t *testing.T) {
	if !isTransientProviderError(io.EOF) {
		t.Fatal("expected EOF to be treated as transient")
	}
	if !isTransientProviderError(errors.New("connection reset by peer")) {
		t.Fatal("expected connection reset to be treated as transient")
	}
	if isTransientProviderError(errors.New("invalid api key")) {
		t.Fatal("expected validation/auth errors to be non-transient")
	}
}

func TestOpenAICompatibleSerializesToolArgumentsAsString(t *testing.T) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []struct {
				ToolCalls []struct {
					Function struct {
						Arguments any `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if len(payload.Messages) != 2 || len(payload.Messages[1].ToolCalls) != 1 {
			t.Fatalf("unexpected messages payload: %#v", payload.Messages)
		}
		arguments, ok := payload.Messages[1].ToolCalls[0].Function.Arguments.(string)
		if !ok {
			t.Fatalf("tool arguments must be a JSON string, got %T", payload.Messages[1].ToolCalls[0].Function.Arguments)
		}
		if arguments != `{"query":"火山方舟"}` {
			t.Fatalf("unexpected tool arguments: %q", arguments)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"done"}}],"usage":{}}`)
	}))
	defer server.Close()

	_, err := callOpenAICompatible(context.Background(), GenerateReplyRequest{
		ProviderSettings: model.AIProviderSettings{
			ProviderType: "openai_compatible",
			BaseURL:      server.URL,
			Model:        "test-model",
		},
		History: []Message{{
			Role: "assistant",
			ToolCalls: []ToolCall{{
				ID:   "call_1",
				Type: "function",
				Function: &ToolFunction{
					Name:      "knowledge_search",
					Arguments: `{"query":"火山方舟"}`,
				},
			}},
		}},
	})
	if err != nil {
		t.Fatalf("call provider: %v", err)
	}
}

func TestOpenAICompatibleStreamParsesContentAndUsage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Stream        bool `json:"stream"`
			StreamOptions struct {
				IncludeUsage bool `json:"include_usage"`
			} `json:"stream_options"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode stream request: %v", err)
		}
		if !payload.Stream || !payload.StreamOptions.IncludeUsage {
			t.Fatalf("unexpected stream options: %+v", payload)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"内部思考\",\"content\":\"你好\"}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"，世界\"}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":4}}\n\n")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	var deltas []string
	resp, err := callOpenAICompatibleStream(context.Background(), GenerateReplyRequest{
		ProviderSettings: model.AIProviderSettings{
			ProviderType: "openai_compatible",
			BaseURL:      server.URL,
			Model:        "test-model",
		},
	}, func(delta string) error {
		deltas = append(deltas, delta)
		return nil
	})
	if err != nil {
		t.Fatalf("call stream provider: %v", err)
	}
	if got := strings.Join(deltas, ""); got != "你好，世界" {
		t.Fatalf("streamed content = %q", got)
	}
	if strings.Contains(strings.Join(deltas, ""), "内部思考") {
		t.Fatal("reasoning_content must not be forwarded")
	}
	if resp.Content != "你好，世界" || resp.InputTokens != 12 || resp.OutputTokens != 4 {
		t.Fatalf("unexpected stream response: %+v", resp)
	}
}

func TestOpenAICompatibleStreamRejectsMalformedChunk(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {not-json}\n\n")
	}))
	defer server.Close()

	_, err := callOpenAICompatibleStream(context.Background(), GenerateReplyRequest{
		ProviderSettings: model.AIProviderSettings{
			ProviderType: "openai_compatible",
			BaseURL:      server.URL,
			Model:        "test-model",
		},
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "parse openai_compatible stream chunk") {
		t.Fatalf("expected malformed chunk error, got %v", err)
	}
}
