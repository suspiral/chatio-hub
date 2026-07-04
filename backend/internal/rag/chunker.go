package rag

import (
	"strings"
	"unicode/utf8"

	"chatio-hub/backend/internal/model"
)

// ChunkOptions controls how ChunkText splits a document. Sizes are counted in
// runes (UTF-8 code points), which is a reasonable proxy for tokens across
// mixed CJK/Latin text without pulling in a tokenizer dependency.
type ChunkOptions struct {
	TargetSize int // preferred chunk length; sections longer than this are sliced
	Overlap    int // runes shared between consecutive slices so cuts don't sever context
}

// DefaultChunkOptions targets ~500 runes per chunk with a 50-rune overlap,
// which keeps each chunk a few paragraphs and lets a sentence straddling a cut
// appear in both chunks.
func DefaultChunkOptions() ChunkOptions {
	return ChunkOptions{TargetSize: 500, Overlap: 50}
}

// ChunkText splits text into retrievable KnowledgeChunk values (without IDs or
// document_id — the caller assigns those). It first breaks at markdown heading
// boundaries so a section stays together, then slices any oversized section by
// TargetSize with Overlap.
func ChunkText(text string, opts ChunkOptions) []model.KnowledgeChunk {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if opts.TargetSize <= 0 {
		opts = DefaultChunkOptions()
	}
	if opts.Overlap < 0 || opts.Overlap >= opts.TargetSize {
		opts.Overlap = opts.TargetSize / 5
	}

	var chunks []model.KnowledgeChunk
	idx := 0
	for _, section := range splitByMarkdownHeadings(text) {
		section = strings.TrimSpace(section)
		if section == "" {
			continue
		}
		if utf8.RuneCountInString(section) <= opts.TargetSize {
			chunks = append(chunks, makeChunk(section, idx))
			idx++
			continue
		}
		for _, piece := range sliceWithOverlap(section, opts.TargetSize, opts.Overlap) {
			piece = strings.TrimSpace(piece)
			if piece == "" {
				continue
			}
			chunks = append(chunks, makeChunk(piece, idx))
			idx++
		}
	}
	return chunks
}

func makeChunk(content string, idx int) model.KnowledgeChunk {
	return model.KnowledgeChunk{
		Content:    content,
		ChunkIndex: idx,
		TokenCount: utf8.RuneCountInString(content),
	}
}

// splitByMarkdownHeadings splits text into sections, each starting at a line
// whose first non-space character is '#'. The heading line stays with its
// section. Text before the first heading forms its own section.
func splitByMarkdownHeadings(text string) []string {
	lines := strings.Split(text, "\n")
	var sections []string
	var current strings.Builder
	flush := func() {
		if current.Len() > 0 {
			sections = append(sections, current.String())
			current.Reset()
		}
	}
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") {
			flush()
		}
		current.WriteString(line)
		current.WriteString("\n")
	}
	flush()
	return sections
}

// sliceWithOverlap cuts a long string into pieces of ~targetSize runes, each
// overlapping the previous by `overlap` runes.
func sliceWithOverlap(text string, targetSize, overlap int) []string {
	runes := []rune(text)
	if len(runes) == 0 {
		return nil
	}
	step := targetSize - overlap
	if step <= 0 {
		step = targetSize
	}
	var pieces []string
	for i := 0; i < len(runes); i += step {
		end := i + targetSize
		if end > len(runes) {
			end = len(runes)
		}
		pieces = append(pieces, string(runes[i:end]))
		if end >= len(runes) {
			break
		}
	}
	return pieces
}
