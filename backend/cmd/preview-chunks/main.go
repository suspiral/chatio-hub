package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"chatio-hub/backend/internal/rag"
)

type manifestDocument struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Category    string   `json:"category"`
	Source      string   `json:"source"`
	URL         string   `json:"url"`
	Breadcrumbs []string `json:"breadcrumbs"`
	Subcategory string   `json:"subcategory"`
}

type previewChunk struct {
	DocumentID     string   `json:"document_id"`
	DocumentTitle  string   `json:"document_title"`
	Category       string   `json:"category"`
	SourceURL      string   `json:"source_url"`
	ChunkIndex     int      `json:"chunk_index"`
	HeadingPath    []string `json:"heading_path,omitempty"`
	Content        string   `json:"content"`
	EmbeddingText  string   `json:"embedding_text"`
	CharacterCount int      `json:"character_count"`
}

type documentReport struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Category   string `json:"category"`
	ChunkCount int    `json:"chunk_count"`
	Characters int    `json:"characters"`
}

type previewReport struct {
	GeneratedAt         string                   `json:"generated_at"`
	Dataset             string                   `json:"dataset"`
	Options             rag.MarkdownChunkOptions `json:"options"`
	Documents           int                      `json:"documents"`
	Chunks              int                      `json:"chunks"`
	Characters          int                      `json:"characters"`
	EmbeddingCharacters int                      `json:"embedding_characters"`
	Minimum             int                      `json:"minimum"`
	P50                 int                      `json:"p50"`
	P95                 int                      `json:"p95"`
	Maximum             int                      `json:"maximum"`
	BelowMinimum        int                      `json:"below_minimum"`
	AboveMaximum        int                      `json:"above_maximum"`
	UnbalancedFences    int                      `json:"unbalanced_fences"`
	EmptyContent        int                      `json:"empty_content"`
	ByCategory          map[string]int           `json:"chunks_by_category"`
	LargestDocuments    []documentReport         `json:"largest_documents_by_chunk_count"`
}

func main() {
	dataset := flag.String("dataset", "../data/volcengine_ark", "raw dataset directory")
	output := flag.String("output", "../data/volcengine_ark_chunks_preview", "preview output directory")
	target := flag.Int("target", 650, "target chunk size in runes")
	minimum := flag.Int("min", 120, "minimum preferred chunk size in runes")
	maximum := flag.Int("max", 900, "maximum chunk size in runes")
	overlap := flag.Int("overlap", 80, "overlap for oversized prose blocks")
	limit := flag.Int("limit", 0, "maximum documents to process; 0 means all")
	flag.Parse()

	opts := rag.MarkdownChunkOptions{
		TargetSize: *target,
		MinSize:    *minimum,
		MaxSize:    *maximum,
		Overlap:    *overlap,
	}
	if err := run(*dataset, *output, *limit, opts); err != nil {
		fmt.Fprintln(os.Stderr, "preview chunks:", err)
		os.Exit(1)
	}
}

func run(dataset, output string, limit int, opts rag.MarkdownChunkOptions) error {
	datasetPath, err := filepath.Abs(dataset)
	if err != nil {
		return fmt.Errorf("resolve dataset: %w", err)
	}
	outputPath, err := filepath.Abs(output)
	if err != nil {
		return fmt.Errorf("resolve output: %w", err)
	}

	documents, err := loadManifest(filepath.Join(datasetPath, "documents.json"))
	if err != nil {
		return err
	}
	if limit > 0 && limit < len(documents) {
		documents = documents[:limit]
	}
	if err := os.MkdirAll(outputPath, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	chunksPath := filepath.Join(outputPath, "chunks.jsonl")
	chunksFile, err := os.Create(chunksPath)
	if err != nil {
		return fmt.Errorf("create chunks output: %w", err)
	}
	writer := bufio.NewWriterSize(chunksFile, 1<<20)
	encoder := json.NewEncoder(writer)
	encoder.SetEscapeHTML(false)

	report := previewReport{
		GeneratedAt: time.Now().UTC().Truncate(time.Second).Format(time.RFC3339),
		Dataset:     datasetPath,
		Options:     opts,
		ByCategory:  make(map[string]int),
	}
	var lengths []int
	for _, document := range documents {
		rawPath := filepath.Join(datasetPath, "raw", document.ID+".md")
		content, readErr := os.ReadFile(rawPath)
		if readErr != nil {
			chunksFile.Close()
			return fmt.Errorf("read %s: %w", rawPath, readErr)
		}
		drafts := rag.ChunkMarkdown(document.Title, string(content), opts)
		docReport := documentReport{
			ID:         document.ID,
			Title:      document.Title,
			Category:   document.Category,
			ChunkCount: len(drafts),
			Characters: utf8.RuneCount(content),
		}
		report.LargestDocuments = append(report.LargestDocuments, docReport)
		report.Documents++
		for index, draft := range drafts {
			embeddingText := buildEmbeddingText(document, draft)
			item := previewChunk{
				DocumentID:     document.ID,
				DocumentTitle:  document.Title,
				Category:       document.Category,
				SourceURL:      document.URL,
				ChunkIndex:     index,
				HeadingPath:    draft.HeadingPath,
				Content:        draft.Content,
				EmbeddingText:  embeddingText,
				CharacterCount: draft.CharacterCount,
			}
			if err := encoder.Encode(item); err != nil {
				chunksFile.Close()
				return fmt.Errorf("write chunk %s#%d: %w", document.ID, index, err)
			}
			report.Chunks++
			report.Characters += draft.CharacterCount
			report.EmbeddingCharacters += utf8.RuneCountInString(embeddingText)
			report.ByCategory[document.Category]++
			lengths = append(lengths, draft.CharacterCount)
			if strings.TrimSpace(draft.Content) == "" {
				report.EmptyContent++
			}
			if draft.CharacterCount < opts.MinSize {
				report.BelowMinimum++
			}
			if draft.CharacterCount > opts.MaxSize {
				report.AboveMaximum++
			}
			if !balancedFences(draft.Content) {
				report.UnbalancedFences++
			}
		}
	}
	if err := writer.Flush(); err != nil {
		chunksFile.Close()
		return fmt.Errorf("flush chunks output: %w", err)
	}
	if err := chunksFile.Close(); err != nil {
		return fmt.Errorf("close chunks output: %w", err)
	}

	populateLengthStats(&report, lengths)
	sort.Slice(report.LargestDocuments, func(i, j int) bool {
		return report.LargestDocuments[i].ChunkCount > report.LargestDocuments[j].ChunkCount
	})
	if len(report.LargestDocuments) > 20 {
		report.LargestDocuments = report.LargestDocuments[:20]
	}
	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encode report: %w", err)
	}
	if err := os.WriteFile(filepath.Join(outputPath, "report.json"), append(reportBytes, '\n'), 0o644); err != nil {
		return fmt.Errorf("write report: %w", err)
	}

	fmt.Printf("documents=%d chunks=%d below_min=%d above_max=%d unbalanced_fences=%d\n",
		report.Documents, report.Chunks, report.BelowMinimum, report.AboveMaximum, report.UnbalancedFences)
	fmt.Printf("lengths min=%d p50=%d p95=%d max=%d\n", report.Minimum, report.P50, report.P95, report.Maximum)
	fmt.Printf("output=%s\n", outputPath)
	return nil
}

func loadManifest(path string) ([]manifestDocument, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read document manifest: %w", err)
	}
	var documents []manifestDocument
	if err := json.Unmarshal(content, &documents); err != nil {
		return nil, fmt.Errorf("decode document manifest: %w", err)
	}
	if len(documents) == 0 {
		return nil, fmt.Errorf("document manifest is empty")
	}
	return documents, nil
}

func buildEmbeddingText(document manifestDocument, chunk rag.MarkdownChunk) string {
	var parts []string
	parts = append(parts, "文档："+document.Title)
	if len(chunk.HeadingPath) > 0 {
		parts = append(parts, "章节："+strings.Join(chunk.HeadingPath, " > "))
	}
	if document.Category != "" {
		parts = append(parts, "分类："+document.Category)
	}
	return strings.Join(parts, "\n") + "\n\n" + chunk.Content
}

func populateLengthStats(report *previewReport, lengths []int) {
	if len(lengths) == 0 {
		return
	}
	sort.Ints(lengths)
	report.Minimum = lengths[0]
	report.P50 = lengths[(len(lengths)-1)*50/100]
	report.P95 = lengths[(len(lengths)-1)*95/100]
	report.Maximum = lengths[len(lengths)-1]
}

func balancedFences(content string) bool {
	var fenceChar byte
	var fenceLength int
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) < 3 || (trimmed[0] != '`' && trimmed[0] != '~') {
			continue
		}
		length := 1
		for length < len(trimmed) && trimmed[length] == trimmed[0] {
			length++
		}
		if length < 3 {
			continue
		}
		if length >= 6 {
			continue
		}
		marker := trimmed[:length]
		if strings.Contains(trimmed[length:], marker) {
			continue
		}
		if fenceChar == 0 {
			fenceChar, fenceLength = trimmed[0], length
		} else if trimmed[0] == fenceChar && length >= fenceLength {
			fenceChar, fenceLength = 0, 0
		}
	}
	return fenceChar == 0
}
