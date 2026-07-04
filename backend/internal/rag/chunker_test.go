package rag

import (
	"strings"
	"testing"
)

func TestChunkText_EmptyReturnsNil(t *testing.T) {
	if got := ChunkText("", DefaultChunkOptions()); got != nil {
		t.Errorf("empty text should return nil, got %d chunks", len(got))
	}
	if got := ChunkText("   \n  ", DefaultChunkOptions()); got != nil {
		t.Errorf("whitespace-only should return nil, got %d chunks", len(got))
	}
}

func TestChunkText_ShortTextSingleChunk(t *testing.T) {
	text := "这是一段短文本,不需要切分。"
	chunks := ChunkText(text, DefaultChunkOptions())
	if len(chunks) != 1 {
		t.Fatalf("short text should produce 1 chunk, got %d", len(chunks))
	}
	if chunks[0].Content != text {
		t.Errorf("content mismatch: %q", chunks[0].Content)
	}
	if chunks[0].ChunkIndex != 0 {
		t.Errorf("first chunk index should be 0, got %d", chunks[0].ChunkIndex)
	}
	if chunks[0].TokenCount == 0 {
		t.Error("token count should be non-zero")
	}
}

func TestChunkText_LongTextSliced(t *testing.T) {
	text := strings.Repeat("退款政策说明。", 200) // ~1400 runes
	chunks := ChunkText(text, ChunkOptions{TargetSize: 500, Overlap: 50})
	if len(chunks) < 3 {
		t.Fatalf("expected >=3 chunks, got %d", len(chunks))
	}
	for i, c := range chunks {
		if c.ChunkIndex != i {
			t.Errorf("chunk %d has index %d", i, c.ChunkIndex)
		}
		if c.TokenCount > 500 {
			t.Errorf("chunk %d too big: %d tokens", i, c.TokenCount)
		}
	}
}

func TestChunkText_MarkdownHeadingsSplitSections(t *testing.T) {
	text := "# 退款政策\n我们支持7天无理由退款。\n\n# 配送说明\n全国包邮,顺丰发货。"
	chunks := ChunkText(text, ChunkOptions{TargetSize: 500, Overlap: 50})
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks (one per heading), got %d", len(chunks))
	}
	if !strings.Contains(chunks[0].Content, "退款政策") {
		t.Error("first chunk should contain 退款政策")
	}
	if !strings.Contains(chunks[1].Content, "配送说明") {
		t.Error("second chunk should contain 配送说明")
	}
}

func TestChunkText_OverlapKeepsContext(t *testing.T) {
	// 600 a's + X + 600 b's; the tail of chunk N must reappear at the head of N+1.
	text := strings.Repeat("a", 600) + "X" + strings.Repeat("b", 600)
	chunks := ChunkText(text, ChunkOptions{TargetSize: 500, Overlap: 50})
	if len(chunks) < 2 {
		t.Fatalf("expected >=2 chunks, got %d", len(chunks))
	}
	end := []rune(chunks[0].Content)
	start := []rune(chunks[1].Content)
	if len(end) < 50 || len(start) < 50 {
		t.Fatalf("chunks too short to verify overlap: %d, %d", len(end), len(start))
	}
	if string(end[len(end)-50:]) != string(start[:50]) {
		t.Error("overlap not preserved between consecutive chunks")
	}
}

func TestChunkText_DefaultOptionsWhenZero(t *testing.T) {
	chunks := ChunkText("hello world", ChunkOptions{})
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk with default opts, got %d", len(chunks))
	}
}

func TestChunkText_OverlapClampedWhenTooLarge(t *testing.T) {
	// overlap >= targetSize would divide-by-zero or step<=0; should be clamped.
	text := strings.Repeat("x", 1200)
	chunks := ChunkText(text, ChunkOptions{TargetSize: 100, Overlap: 200})
	if len(chunks) < 2 {
		t.Fatalf("expected >=2 chunks, got %d", len(chunks))
	}
}
