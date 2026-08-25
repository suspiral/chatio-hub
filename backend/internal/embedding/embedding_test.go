package embedding

import (
	"context"
	"strings"
	"testing"
)

func TestOpenAIEmbeddingRejectsInvalidBaseURL(t *testing.T) {
	embedder := NewOpenAIEmbedding("test-key", "://invalid", "test-model", 768)
	if _, err := embedder.Embed(context.Background(), "测试文本"); err == nil {
		t.Fatal("无效 Base URL 应返回错误")
	}
}

func TestReadEmbeddingErrorBodyIsBounded(t *testing.T) {
	body := readEmbeddingErrorBody(strings.NewReader(strings.Repeat("x", maxEmbeddingErrorBody+1024)))
	if len(body) != maxEmbeddingErrorBody {
		t.Fatalf("错误响应长度 = %d，期望 %d", len(body), maxEmbeddingErrorBody)
	}
}
