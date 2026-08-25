package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// OpenAIEmbedding calls OpenAI's /v1/embeddings endpoint (also works with any
// OpenAI-compatible gateway). text-embedding-3-small/large support the
// `dimensions` parameter for Matryoshka truncation, so the configured dimension
// is forwarded; older models ignore it.
type OpenAIEmbedding struct {
	apiKey     string
	baseURL    string
	model      string
	dimensions int
}

func NewOpenAIEmbedding(apiKey, baseURL, model string, dimensions int) *OpenAIEmbedding {
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	if model == "" {
		model = "text-embedding-3-small"
	}
	if dimensions == 0 {
		dimensions = 1536
	}
	return &OpenAIEmbedding{
		apiKey:     apiKey,
		baseURL:    baseURL,
		model:      model,
		dimensions: dimensions,
	}
}

func (e *OpenAIEmbedding) ModelName() string { return e.model }
func (e *OpenAIEmbedding) Dimensions() int   { return e.dimensions }
func (e *OpenAIEmbedding) MaxBatchSize() int { return 64 }

func (e *OpenAIEmbedding) Embed(ctx context.Context, text string) ([]float32, error) {
	vecs, err := e.EmbedBatch(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(vecs) == 0 {
		return nil, fmt.Errorf("openai embedding returned no vector")
	}
	return vecs[0], nil
}

func (e *OpenAIEmbedding) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	reqBody := map[string]any{
		"model": e.model,
		"input": texts,
	}
	if e.dimensions > 0 {
		reqBody["dimensions"] = e.dimensions
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化 OpenAI embedding 请求: %w", err)
	}

	endpoint := strings.TrimRight(e.baseURL, "/") + "/v1/embeddings"
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("创建 OpenAI embedding 请求: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openai embedding request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("openai embedding error %d: %s", resp.StatusCode, readEmbeddingErrorBody(resp.Body))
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
