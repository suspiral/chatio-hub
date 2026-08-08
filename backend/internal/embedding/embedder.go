package embedding

import "context"

// Embedder is the provider-agnostic interface for turning text into vectors.
// The RAG pipeline depends on this interface, not on any specific provider, so
// Jina / OpenAI / local models can be swapped via configuration without the
// retriever or chunker knowing which one is in use.
type Embedder interface {
	// Embed turns a single text into one vector.
	Embed(ctx context.Context, text string) ([]float32, error)
	// EmbedBatch turns multiple texts into vectors in one request. Providers
	// that support batch input use it to amortize HTTP overhead; the caller
	// must not depend on ordering guarantees beyond matching input order.
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
	// ModelName identifies the model that produced the vectors, persisted on
	// each chunk so the index can be rebuilt when the model changes.
	ModelName() string
	// Dimensions is the fixed vector length this embedder emits. The pgvector
	// column is created with this length, so it must be stable for the life of
	// the index.
	Dimensions() int
	// MaxBatchSize is the maximum number of input texts accepted in one API
	// request. Provider limits differ substantially (DashScope v4 allows 10),
	// so callers must not rely on one global batch size.
	MaxBatchSize() int
}
