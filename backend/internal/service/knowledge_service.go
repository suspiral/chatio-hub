package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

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

// ReindexDocument safely re-runs chunking + embedding with transactional chunk replacement.
// The old chunks remain searchable until the new ones are committed, preventing search
// downtime if embedding fails mid-flight.
func (s *KnowledgeService) ReindexDocument(ctx context.Context, id string) (*model.Document, error) {
	doc, err := s.repos.GetDocument(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load document: %w", err)
	}

	// Step 1: Generate all chunks and embeddings in memory BEFORE touching the database
	drafts := rag.ChunkMarkdown(doc.Title, doc.Content, rag.DefaultMarkdownChunkOptions())

	// Mark as indexing early so UI shows progress
	if err := s.repos.UpdateDocumentStatus(ctx, id, "indexing", doc.ChunkCount, ""); err != nil {
		return nil, err
	}
	doc.Status = "indexing"

	if len(drafts) == 0 {
		// Document has no content to index - safe to clear chunks immediately
		if err := s.repos.DeleteChunksByDocument(ctx, id); err != nil {
			return nil, fmt.Errorf("clear old chunks: %w", err)
		}
		if err := s.repos.UpdateDocumentStatus(ctx, id, "indexed", 0, ""); err != nil {
			return nil, err
		}
		doc.Status = "indexed"
		doc.ChunkCount = 0
		return doc, nil
	}

	// Step 2: Generate embeddings BEFORE deleting old chunks
	if s.embedder == nil {
		return nil, fmt.Errorf("embedding not configured (set EMBEDDING_API_KEY)")
	}
	const schemaEmbeddingDim = 768
	if s.embedder.Dimensions() != schemaEmbeddingDim {
		return nil, fmt.Errorf("embedding dimensions %d does not match knowledge_chunks schema (%d); set EMBEDDING_DIMENSIONS=%d or ALTER the column", s.embedder.Dimensions(), schemaEmbeddingDim, schemaEmbeddingDim)
	}

	chunks := make([]model.KnowledgeChunk, len(drafts))
	embeddingTexts := make([]string, len(drafts))
	for i, draft := range drafts {
		chunks[i] = model.KnowledgeChunk{
			DocumentID:  doc.ID,
			Content:     draft.Content,
			HeadingPath: append([]string(nil), draft.HeadingPath...),
			ChunkIndex:  i,
			TokenCount:  utf8.RuneCountInString(draft.Content),
		}
		embeddingTexts[i] = buildKnowledgeEmbeddingText(doc.Title, draft)
	}

	embeddings, err := s.embedBatch(ctx, embeddingTexts)
	if err != nil {
		// Embedding failed - keep old chunks, mark document as failed
		slog.Error("reindex document failed during embedding", "document_id", id, "err", err)
		if uerr := s.repos.UpdateDocumentStatus(ctx, id, "failed", doc.ChunkCount, err.Error()); uerr != nil {
			slog.Error("update failed status", "document_id", id, "err", uerr)
		}
		doc.Status = "failed"
		doc.Error = err.Error()
		return doc, nil
	}

	// Step 3: Use transaction to atomically delete old chunks + insert new ones
	if err := s.repos.ReplaceDocumentChunks(ctx, id, chunks, embeddings, s.embedder.ModelName(), s.embedder.Dimensions()); err != nil {
		slog.Error("reindex document failed during chunk replacement", "document_id", id, "err", err)
		if uerr := s.repos.UpdateDocumentStatus(ctx, id, "failed", doc.ChunkCount, err.Error()); uerr != nil {
			slog.Error("update failed status", "document_id", id, "err", uerr)
		}
		doc.Status = "failed"
		doc.Error = err.Error()
		return doc, nil
	}

	// Step 4: Mark document as successfully indexed
	if err := s.repos.UpdateDocumentStatus(ctx, id, "indexed", len(chunks), ""); err != nil {
		return nil, err
	}
	doc.Status = "indexed"
	doc.ChunkCount = len(chunks)
	return doc, nil
}

// indexDocument chunks the document content, embeds the chunks in batches, and
// stores them. It sets status=indexed on success; the caller sets failed on
// error. A document with no chunks (e.g. whitespace-only after trim) is marked
// indexed with chunk_count 0.
func (s *KnowledgeService) indexDocument(ctx context.Context, doc *model.Document) error {
	drafts := rag.ChunkMarkdown(doc.Title, doc.Content, rag.DefaultMarkdownChunkOptions())
	if len(drafts) == 0 {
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
	chunks := make([]model.KnowledgeChunk, len(drafts))
	embeddingTexts := make([]string, len(drafts))
	for i, draft := range drafts {
		chunks[i] = model.KnowledgeChunk{
			DocumentID:  doc.ID,
			Content:     draft.Content,
			HeadingPath: append([]string(nil), draft.HeadingPath...),
			ChunkIndex:  i,
			TokenCount:  utf8.RuneCountInString(draft.Content),
		}
		embeddingTexts[i] = buildKnowledgeEmbeddingText(doc.Title, draft)
	}

	embeddings, err := s.embedBatch(ctx, embeddingTexts)
	if err != nil {
		return fmt.Errorf("embed chunks: %w", err)
	}
	if err := s.repos.CreateKnowledgeChunks(ctx, chunks, embeddings, s.embedder.ModelName(), s.embedder.Dimensions()); err != nil {
		return fmt.Errorf("store chunks: %w", err)
	}
	return s.repos.UpdateDocumentStatus(ctx, doc.ID, "indexed", len(chunks), "")
}

func buildKnowledgeEmbeddingText(title string, chunk rag.MarkdownChunk) string {
	parts := []string{"文档：" + strings.TrimSpace(title)}
	if len(chunk.HeadingPath) > 0 {
		parts = append(parts, "章节："+strings.Join(chunk.HeadingPath, " > "))
	}
	return strings.Join(parts, "\n") + "\n\n" + chunk.Content
}

// embedBatch respects each provider's request limit and validates every
// response before anything is written to PostgreSQL.
func (s *KnowledgeService) embedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	batchSize := s.embedder.MaxBatchSize()
	if batchSize <= 0 {
		batchSize = 1
	}
	var all [][]float32
	for i := 0; i < len(texts); i += batchSize {
		end := i + batchSize
		if end > len(texts) {
			end = len(texts)
		}
		vecs, err := s.embedder.EmbedBatch(ctx, texts[i:end])
		if err != nil {
			return nil, err
		}
		if len(vecs) != end-i {
			return nil, fmt.Errorf("embedding provider returned %d vectors for %d inputs", len(vecs), end-i)
		}
		for j, vector := range vecs {
			if len(vector) != s.embedder.Dimensions() {
				return nil, fmt.Errorf("embedding vector %d has %d dimensions, want %d", i+j, len(vector), s.embedder.Dimensions())
			}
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
