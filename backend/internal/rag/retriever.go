package rag

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/repository"
)

// Retriever does hybrid knowledge retrieval: it runs vector and keyword search
// in parallel-ish fashion and fuses them with Reciprocal Rank Fusion so a chunk
// that matches both semantically and lexically outranks one that matches only
// one. When no embedder is configured it falls back to keyword-only so the app
// still works without a vector backend.
type Retriever struct {
	repos    *repository.Repository
	embedder embedding.Embedder

	// VectorThreshold is the max cosine distance for a vector hit to count.
	// 0.5 means "at least ~0.5 similar"; tune per model/dimension.
	VectorThreshold float64
	// RRFK is the RRF constant. 60 is the value from the original paper; higher
	// smooths rank differences, lower sharpens top ranks.
	RRFK int
}

func NewRetriever(repos *repository.Repository, embedder embedding.Embedder) *Retriever {
	return &Retriever{
		repos:           repos,
		embedder:        embedder,
		VectorThreshold: 0.5,
		RRFK:            60,
	}
}

// Retrieve returns up to limit chunks relevant to the query, fused across
// vector and keyword search. Each result carries provenance for citation.
func (r *Retriever) Retrieve(ctx context.Context, query string, limit int) ([]model.SearchResult, error) {
	if limit <= 0 {
		limit = 5
	}
	if r.embedder == nil {
		return r.keywordOnly(ctx, query, limit)
	}

	vec, err := r.embedder.Embed(ctx, query)
	if err != nil {
		// Embedding failure shouldn't break retrieval; degrade to keyword.
		return r.keywordOnly(ctx, query, limit)
	}

	// Over-fetch so fusion and per-document diversity have room to promote
	// cross-list hits without one long document filling the whole result set.
	fetchN := limit * 4
	if fetchN < 20 {
		fetchN = 20
	}

	vecResults, err := r.repos.SearchKnowledgeByVector(ctx, vec, fetchN, r.VectorThreshold)
	if err != nil {
		return nil, fmt.Errorf("vector search: %w", err)
	}
	kwResults, err := r.repos.SearchKnowledgeByKeyword(ctx, query, fetchN)
	if err != nil {
		return nil, fmt.Errorf("keyword search: %w", err)
	}

	fused := rrfFuse(vecResults, kwResults, r.RRFK)
	return diversifyResults(fused, limit, 2), nil
}

func (r *Retriever) keywordOnly(ctx context.Context, query string, limit int) ([]model.SearchResult, error) {
	results, err := r.repos.SearchKnowledgeByKeyword(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	for i := range results {
		results[i].Score = 1.0 / float64(r.RRFK+i+1)
		results[i].Source = "keyword"
	}
	return results, nil
}

// rrfFuse merges two ranked lists using Reciprocal Rank Fusion. Each list
// contributes 1/(k+rank+1) per item; an item in both lists gets the sum, which
// surfaces chunks that are both semantically and lexically relevant. Source is
// "vector"/"keyword" for single-list hits, "hybrid" for both.
func rrfFuse(vector, keyword []model.SearchResult, k int) []model.SearchResult {
	type entry struct {
		result model.SearchResult
		score  float64
		source string
	}
	merged := map[string]*entry{}
	keyOf := func(r model.SearchResult) string {
		return r.DocumentID + "#" + strconv.Itoa(r.ChunkIndex)
	}
	add := func(results []model.SearchResult, source string) {
		for rank, res := range results {
			e, ok := merged[keyOf(res)]
			if !ok {
				e = &entry{result: res, source: source}
				merged[keyOf(res)] = e
			} else if e.source != source {
				e.source = "hybrid"
			}
			e.score += 1.0 / float64(k+rank+1)
		}
	}
	add(vector, "vector")
	add(keyword, "keyword")

	out := make([]model.SearchResult, 0, len(merged))
	for _, e := range merged {
		e.result.Score = e.score
		e.result.Source = e.source
		out = append(out, e.result)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		// tie-break by chunk order for determinism
		return out[i].ChunkIndex < out[j].ChunkIndex
	})
	return out
}

func diversifyResults(results []model.SearchResult, limit, maxPerDocument int) []model.SearchResult {
	if limit <= 0 || maxPerDocument <= 0 {
		return []model.SearchResult{}
	}
	selected := make([]model.SearchResult, 0, min(limit, len(results)))
	perDocument := make(map[string]int)
	for _, result := range results {
		if perDocument[result.DocumentID] >= maxPerDocument {
			continue
		}
		selected = append(selected, result)
		perDocument[result.DocumentID]++
		if len(selected) >= limit {
			break
		}
	}
	return selected
}
