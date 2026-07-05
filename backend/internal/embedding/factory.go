package embedding

import (
	"fmt"

	"chatio-hub/backend/internal/config"
)

// NewFromConfig picks the embedder implementation based on cfg.Provider.
//
// It returns (nil, nil) — not an error — when no API key is configured. The
// RAG pipeline treats a nil embedder as "vector search disabled" so the rest
// of the app (chat, admin) still runs without a vector backend, which is
// useful for local dev and for deployments that only use keyword search.
func NewFromConfig(cfg config.EmbeddingConfig) (Embedder, error) {
	if cfg.APIKey == "" {
		return nil, nil
	}
	switch cfg.Provider {
	case "jina", "":
		return NewJinaEmbedding(cfg.APIKey, cfg.Dimensions), nil
	case "openai":
		return NewOpenAIEmbedding(cfg.APIKey, cfg.BaseURL, cfg.Model, cfg.Dimensions), nil
	case "dashscope":
		return NewDashScopeEmbedding(cfg.APIKey, cfg.Model, cfg.Dimensions), nil
	default:
		return nil, fmt.Errorf("unknown embedding provider: %q (want jina, openai, or dashscope)", cfg.Provider)
	}
}
