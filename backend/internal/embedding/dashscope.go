package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// DashScopeEmbedding calls Aliyun DashScope (Bailian) /compatible-mode/v1/embeddings
// endpoint using OpenAI-compatible API. Supports text-embedding-v4 with configurable
// dimensions (768/1024/1536/2048). Recommended for China deployment (no VPN required).
type DashScopeEmbedding struct {
	apiKey     string
	model      string
	dimensions int
}

func NewDashScopeEmbedding(apiKey, model string, dimensions int) *DashScopeEmbedding {
	if model == "" {
		model = "text-embedding-v4" // Qwen3-Embedding, recommended by Aliyun
	}
	if dimensions == 0 {
		dimensions = 1024 // DashScope v4 default
	}
	return &DashScopeEmbedding{
		apiKey:     apiKey,
		model:      model,
		dimensions: dimensions,
	}
}

func (e *DashScopeEmbedding) ModelName() string { return e.model }
func (e *DashScopeEmbedding) Dimensions() int   { return e.dimensions }
func (e *DashScopeEmbedding) MaxBatchSize() int { return 10 }

func (e *DashScopeEmbedding) Embed(ctx context.Context, text string) ([]float32, error) {
	vecs, err := e.EmbedBatch(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(vecs) == 0 {
		return nil, fmt.Errorf("dashscope embedding returned no vector")
	}
	return vecs[0], nil
}

func (e *DashScopeEmbedding) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	reqBody := map[string]any{
		"model":           e.model,
		"input":           texts,
		"dimensions":      e.dimensions, // Top-level param for OpenAI-compatible API
		"encoding_format": "float",
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化 DashScope embedding 请求: %w", err)
	}

	// Use OpenAI-compatible endpoint (not DashScope native API)
	endpoint := "https://dashscope.aliyuncs.com/compatible-mode/v1/embeddings"
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("创建 DashScope embedding 请求: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("dashscope embedding request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("dashscope embedding error %d: %s", resp.StatusCode, readEmbeddingErrorBody(resp.Body))
	}

	var result struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	out := make([][]float32, len(result.Data))
	for i, d := range result.Data {
		out[i] = d.Embedding
	}
	return out, nil
}
