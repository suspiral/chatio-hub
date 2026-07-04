package service

import (
	"context"
	"fmt"
	"log/slog"

	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/rag"
	"chatio-hub/backend/internal/repository"
)

// KnowledgeService manages the document knowledge base: creating documents,
// chunking + embedding them, and running hybrid retrieval for the agent.
type KnowledgeService struct {
	repos     *repository.Repository
	embedder  embedding.Embedder
	retriever *rag.Retriever
}

func NewKnowledgeService(repos *repository.Repository, embedder embedding.Embedder) *KnowledgeService {
	return &KnowledgeService{
		repos:     repos,
		embedder:  embedder,
		retriever: rag.NewRetriever(repos, embedder),
	}
}

type CreateDocumentInput struct {
	Title      string
	Content    string
	SourceType string
	SourceURL  string
}

// CreateDocument persists the document then synchronously chunks + embeds +
// stores it. Synchronous indexing avoids fire-and-forget goroutines (which the
// worker bug-fix pass already flagged as a hazard): the caller sees the final
// indexed/failed status in the returned document.
func (s *KnowledgeService) CreateDocument(ctx context.Context, input CreateDocumentInput) (*model.Document, error) {
	if input.Title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if input.Content == "" {
		return nil, fmt.Errorf("content is required")
	}
	if input.SourceType == "" {
		input.SourceType = "manual"
	}

	doc, err := s.repos.CreateDocument(ctx, model.Document{
		Title:      input.Title,
		Content:    input.Content,
		SourceType: input.SourceType,
		SourceURL:  input.SourceURL,
		Status:     "indexing",
	})
	if err != nil {
		return nil, err
	}

	if err := s.indexDocument(ctx, doc); err != nil {
		slog.Error("index document failed", "document_id", doc.ID, "err", err)
		if uerr := s.repos.UpdateDocumentStatus(ctx, doc.ID, "failed", 0, err.Error()); uerr != nil {
			slog.Error("update failed status", "document_id", doc.ID, "err", uerr)
		}
		doc.Status = "failed"
		doc.Error = err.Error()
		return doc, nil
	}
	doc.Status = "indexed"
	return doc, nil
}

// ReindexDocument clears existing chunks and re-runs chunking + embedding, used
// when the chunker or embedding model changes.
func (s *KnowledgeService) ReindexDocument(ctx context.Context, id string) (*model.Document, error) {
	doc, err := s.repos.GetDocument(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load document: %w", err)
	}
	if err := s.repos.DeleteChunksByDocument(ctx, id); err != nil {
		return nil, fmt.Errorf("clear old chunks: %w", err)
	}
	if err := s.repos.UpdateDocumentStatus(ctx, id, "indexing", doc.ChunkCount, ""); err != nil {
		return nil, err
	}
	doc.Status = "indexing"
	if err := s.indexDocument(ctx, doc); err != nil {
		slog.Error("reindex document failed", "document_id", id, "err", err)
		if uerr := s.repos.UpdateDocumentStatus(ctx, id, "failed", 0, err.Error()); uerr != nil {
			slog.Error("update failed status", "document_id", id, "err", uerr)
		}
		doc.Status = "failed"
		doc.Error = err.Error()
		return doc, nil
	}
	doc.Status = "indexed"
	return doc, nil
}

// indexDocument chunks the document content, embeds the chunks in batches, and
// stores them. It sets status=indexed on success; the caller sets failed on
// error. A document with no chunks (e.g. whitespace-only after trim) is marked
// indexed with chunk_count 0.
func (s *KnowledgeService) indexDocument(ctx context.Context, doc *model.Document) error {
	chunks := rag.ChunkText(doc.Content, rag.DefaultChunkOptions())
	if len(chunks) == 0 {
		return s.repos.UpdateDocumentStatus(ctx, doc.ID, "indexed", 0, "")
	}
	if s.embedder == nil {
		return fmt.Errorf("embedding not configured (set EMBEDDING_API_KEY)")
	}
	// The knowledge_chunks.embedding column is vector(768) in the migration.
	// A mismatched embedder (e.g. OpenAI text-embedding-3-small = 1536) would
	// fail at INSERT time with a confusing pgvector error; fail fast instead.
	const schemaEmbeddingDim = 768
	if s.embedder.Dimensions() != schemaEmbeddingDim {
		return fmt.Errorf("embedding dimensions %d does not match knowledge_chunks schema (%d); set EMBEDDING_DIMENSIONS=%d or ALTER the column", s.embedder.Dimensions(), schemaEmbeddingDim, schemaEmbeddingDim)
	}
	for i := range chunks {
		chunks[i].DocumentID = doc.ID
	}

	embeddings, err := s.embedBatch(ctx, chunks)
	if err != nil {
		return fmt.Errorf("embed chunks: %w", err)
	}
	if err := s.repos.CreateKnowledgeChunks(ctx, chunks, embeddings, s.embedder.ModelName(), s.embedder.Dimensions()); err != nil {
		return fmt.Errorf("store chunks: %w", err)
	}
	return s.repos.UpdateDocumentStatus(ctx, doc.ID, "indexed", len(chunks), "")
}

// embedBatch embeds chunks in groups of batchSize to respect provider request
// limits (OpenAI allows large batches; Jina is similar; 64 is a safe ceiling).
func (s *KnowledgeService) embedBatch(ctx context.Context, chunks []model.KnowledgeChunk) ([][]float32, error) {
	const batchSize = 64
	var all [][]float32
	for i := 0; i < len(chunks); i += batchSize {
		end := i + batchSize
		if end > len(chunks) {
			end = len(chunks)
		}
		texts := make([]string, end-i)
		for j, c := range chunks[i:end] {
			texts[j] = c.Content
		}
		vecs, err := s.embedder.EmbedBatch(ctx, texts)
		if err != nil {
			return nil, err
		}
		all = append(all, vecs...)
	}
	return all, nil
}

func (s *KnowledgeService) ListDocuments(ctx context.Context, page, pageSize int, status string) ([]model.Document, int, error) {
	return s.repos.ListDocuments(ctx, page, pageSize, status)
}

func (s *KnowledgeService) GetDocument(ctx context.Context, id string) (*model.Document, error) {
	return s.repos.GetDocument(ctx, id)
}

func (s *KnowledgeService) DeleteDocument(ctx context.Context, id string) error {
	return s.repos.DeleteDocument(ctx, id)
}

func (s *KnowledgeService) ListChunks(ctx context.Context, documentID string) ([]model.KnowledgeChunk, error) {
	return s.repos.ListChunksByDocument(ctx, documentID)
}

// Search runs hybrid retrieval for the agent's knowledge_search tool.
func (s *KnowledgeService) Search(ctx context.Context, query string, limit int) ([]model.SearchResult, error) {
	return s.retriever.Retrieve(ctx, query, limit)
}
