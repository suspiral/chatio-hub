package service

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"chatio-hub/backend/internal/rag"
)

type recordingEmbedder struct {
	dimensions int
	batchSize  int
	batches    []int
	badVector  bool
}

func (e *recordingEmbedder) Embed(context.Context, string) ([]float32, error) {
	return make([]float32, e.dimensions), nil
}

func (e *recordingEmbedder) EmbedBatch(_ context.Context, texts []string) ([][]float32, error) {
	e.batches = append(e.batches, len(texts))
	out := make([][]float32, len(texts))
	for i := range out {
		dimensions := e.dimensions
		if e.badVector && i == 0 {
			dimensions--
		}
		out[i] = make([]float32, dimensions)
	}
	return out, nil
}

func (e *recordingEmbedder) ModelName() string { return "test-embedding" }
func (e *recordingEmbedder) Dimensions() int   { return e.dimensions }
func (e *recordingEmbedder) MaxBatchSize() int { return e.batchSize }

func TestKnowledgeEmbedBatchRespectsProviderLimit(t *testing.T) {
	embedder := &recordingEmbedder{dimensions: 768, batchSize: 10}
	service := &KnowledgeService{embedder: embedder}
	texts := make([]string, 23)
	for i := range texts {
		texts[i] = fmt.Sprintf("chunk-%d", i)
	}

	vectors, err := service.embedBatch(context.Background(), texts)
	if err != nil {
		t.Fatalf("embed batch: %v", err)
	}
	if !reflect.DeepEqual(embedder.batches, []int{10, 10, 3}) {
		t.Fatalf("unexpected provider batches: %#v", embedder.batches)
	}
	if len(vectors) != len(texts) {
		t.Fatalf("got %d vectors, want %d", len(vectors), len(texts))
	}
}

func TestKnowledgeEmbedBatchRejectsWrongDimensions(t *testing.T) {
	embedder := &recordingEmbedder{dimensions: 768, batchSize: 10, badVector: true}
	service := &KnowledgeService{embedder: embedder}
	_, err := service.embedBatch(context.Background(), []string{"chunk"})
	if err == nil || !strings.Contains(err.Error(), "767 dimensions") {
		t.Fatalf("expected dimension validation error, got %v", err)
	}
}

func TestBuildKnowledgeEmbeddingTextIncludesDocumentAndHeading(t *testing.T) {
	text := buildKnowledgeEmbeddingText("火山方舟", rag.MarkdownChunk{
		HeadingPath: []string{"模型调用", "流式响应"},
		Content:     "这是正文。",
	})
	want := "文档：火山方舟\n章节：模型调用 > 流式响应\n\n这是正文。"
	if text != want {
		t.Fatalf("embedding text mismatch:\n%s", text)
	}
}
