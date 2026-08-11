package rag

import (
	"testing"

	"chatio-hub/backend/internal/model"
)

func mkResult(doc string, idx int, content string) model.SearchResult {
	return model.SearchResult{DocumentID: doc, ChunkIndex: idx, Content: content}
}

func TestRRFFuse_OverlapWins(t *testing.T) {
	// chunk A#0 appears in both lists; it must outrank single-list hits.
	vector := []model.SearchResult{
		mkResult("A", 0, "vec only A0"), // rank 0 in vector
		mkResult("B", 0, "vec only B0"), // rank 1
	}
	keyword := []model.SearchResult{
		mkResult("A", 0, "vec only A0"), // also rank 0 in keyword → hybrid
		mkResult("C", 0, "kw only C0"),  // rank 1
	}
	fused := rrfFuse(vector, keyword, 60)
	if len(fused) != 3 {
		t.Fatalf("expected 3 fused results, got %d", len(fused))
	}
	// A0 should be first (appears in both)
	if fused[0].DocumentID != "A" || fused[0].ChunkIndex != 0 {
		t.Errorf("expected A0 first, got %s#%d", fused[0].DocumentID, fused[0].ChunkIndex)
	}
	if fused[0].Source != "hybrid" {
		t.Errorf("A0 should be hybrid, got %s", fused[0].Source)
	}
	// A0 score = 1/61 + 1/61 = 2/61; B0 = 1/62; so A0 > B0
	if fused[0].Score <= fused[1].Score {
		t.Errorf("hybrid hit should outrank single-list hit: %v vs %v", fused[0].Score, fused[1].Score)
	}
}

func TestRRFFuse_SingleListSources(t *testing.T) {
	vector := []model.SearchResult{mkResult("A", 0, "a")}
	keyword := []model.SearchResult{mkResult("B", 0, "b")}
	fused := rrfFuse(vector, keyword, 60)
	byDoc := map[string]string{}
	for _, r := range fused {
		byDoc[r.DocumentID] = r.Source
	}
	if byDoc["A"] != "vector" {
		t.Errorf("A should be vector, got %s", byDoc["A"])
	}
	if byDoc["B"] != "keyword" {
		t.Errorf("B should be keyword, got %s", byDoc["B"])
	}
}

func TestRRFFuse_EmptyInputs(t *testing.T) {
	if got := rrfFuse(nil, nil, 60); len(got) != 0 {
		t.Errorf("nil inputs should produce empty, got %d", len(got))
	}
	vector := []model.SearchResult{mkResult("A", 0, "a")}
	fused := rrfFuse(vector, nil, 60)
	if len(fused) != 1 || fused[0].Source != "vector" {
		t.Errorf("vector-only should yield one vector hit, got %+v", fused)
	}
}

func TestRRFFuse_RankHigherScoresMore(t *testing.T) {
	// rank 0 should score higher than rank 2 in the same list
	vector := []model.SearchResult{
		mkResult("A", 0, "a"), // rank 0
		mkResult("B", 0, "b"), // rank 1
		mkResult("C", 0, "c"), // rank 2
	}
	fused := rrfFuse(vector, nil, 60)
	if fused[0].DocumentID != "A" {
		t.Errorf("rank 0 should be first, got %s", fused[0].DocumentID)
	}
	if fused[0].Score <= fused[2].Score {
		t.Errorf("rank 0 should outscore rank 2: %v vs %v", fused[0].Score, fused[2].Score)
	}
}

func TestDiversifyResultsLimitsChunksPerDocument(t *testing.T) {
	results := []model.SearchResult{
		mkResult("A", 0, "a0"),
		mkResult("A", 1, "a1"),
		mkResult("A", 2, "a2"),
		mkResult("B", 0, "b0"),
		mkResult("C", 0, "c0"),
	}

	got := diversifyResults(results, 4, 2)
	if len(got) != 4 {
		t.Fatalf("expected four results, got %d", len(got))
	}
	if got[0].DocumentID != "A" || got[1].DocumentID != "A" || got[2].DocumentID != "B" || got[3].DocumentID != "C" {
		t.Fatalf("unexpected diversified order: %+v", got)
	}
}
