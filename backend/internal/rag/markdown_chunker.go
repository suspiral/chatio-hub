package rag

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// MarkdownChunkOptions controls the structure-aware preview chunker. Sizes are
// rune counts, not model-specific tokens; the ingestion step can add an exact
// tokenizer once the embedding model is fixed.
type MarkdownChunkOptions struct {
	TargetSize int
	MinSize    int
	MaxSize    int
	Overlap    int
}

// MarkdownChunk is an intermediate, storage-independent chunk. HeadingPath is
// kept separately so the importer can later decide whether to store it as
// metadata, prepend it to embedding input, or both.
type MarkdownChunk struct {
	Content        string   `json:"content"`
	HeadingPath    []string `json:"heading_path,omitempty"`
	CharacterCount int      `json:"character_count"`
}

type markdownSection struct {
	headingPath []string
	body        string
}

type markdownBlock struct {
	kind string
	text string
}

var (
	headingPattern        = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*$`)
	tableSeparatorPattern = regexp.MustCompile(`^\s*\|?(?:\s*:?-+:?\s*\|)+\s*$`)
	listLinePattern       = regexp.MustCompile(`^\s*(?:[-+*]|\d+[.)])\s+`)
)

func DefaultMarkdownChunkOptions() MarkdownChunkOptions {
	return MarkdownChunkOptions{
		TargetSize: 650,
		MinSize:    120,
		MaxSize:    900,
		Overlap:    80,
	}
}

// ChunkMarkdown performs deterministic, structure-aware Markdown splitting.
// It never calls an LLM and does not write to storage.
func ChunkMarkdown(title, text string, opts MarkdownChunkOptions) []MarkdownChunk {
	opts = normalizeMarkdownChunkOptions(opts)
	sections := splitMarkdownSections(title, text)
	chunks := make([]MarkdownChunk, 0)
	for _, section := range sections {
		pieces := chunkSection(section.body, opts)
		for _, piece := range pieces {
			piece = strings.TrimSpace(piece)
			if !hasMeaningfulMarkdownContent(piece) {
				continue
			}
			chunks = append(chunks, MarkdownChunk{
				Content:        piece,
				HeadingPath:    append([]string(nil), section.headingPath...),
				CharacterCount: utf8.RuneCountInString(piece),
			})
		}
	}
	chunks = mergeSmallAdjacentChunks(chunks, opts)
	for i := range chunks {
		chunks[i].Content = closeUnmatchedFence(chunks[i].Content)
		chunks[i].CharacterCount = utf8.RuneCountInString(chunks[i].Content)
	}
	return chunks
}

// hasMeaningfulMarkdownContent filters layout-only fragments such as a
// standalone horizontal rule. These fragments carry no retrieval value and
// otherwise become tiny chunks when they sit between Markdown sections.
func hasMeaningfulMarkdownContent(content string) bool {
	for _, line := range strings.Split(content, "\n") {
		compact := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(line), " ", ""), "\t", "")
		if compact == "" {
			continue
		}
		if len(compact) >= 3 {
			marker := compact[0]
			if marker == '-' || marker == '*' || marker == '_' {
				onlyMarkers := true
				for i := 1; i < len(compact); i++ {
					if compact[i] != marker {
						onlyMarkers = false
						break
					}
				}
				if onlyMarkers {
					continue
				}
			}
		}
		return true
	}
	return false
}

func normalizeMarkdownChunkOptions(opts MarkdownChunkOptions) MarkdownChunkOptions {
	defaults := DefaultMarkdownChunkOptions()
	if opts.TargetSize <= 0 {
		opts.TargetSize = defaults.TargetSize
	}
	if opts.MinSize <= 0 {
		opts.MinSize = defaults.MinSize
	}
	if opts.MaxSize <= 0 {
		opts.MaxSize = defaults.MaxSize
	}
	if opts.MaxSize < opts.TargetSize {
		opts.MaxSize = opts.TargetSize
	}
	if opts.MinSize > opts.TargetSize {
		opts.MinSize = opts.TargetSize / 2
	}
	if opts.Overlap < 0 || opts.Overlap >= opts.TargetSize {
		opts.Overlap = defaults.Overlap
	}
	return opts
}

// splitMarkdownSections recognizes headings only outside fenced code blocks.
// The document H1 is treated as metadata rather than a title-only section.
func splitMarkdownSections(title, text string) []markdownSection {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")
	var (
		sections      []markdownSection
		path          []string
		headingLevels [7]string
		body          strings.Builder
		fenceChar     byte
		fenceLength   int
	)
	flush := func() {
		content := strings.TrimSpace(body.String())
		if content != "" {
			sections = append(sections, markdownSection{
				headingPath: append([]string(nil), path...),
				body:        content,
			})
		}
		body.Reset()
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if marker, ok := markdownFenceMarker(trimmed); ok {
			if fenceChar == 0 {
				fenceChar, fenceLength = marker[0], len(marker)
			} else if marker[0] == fenceChar && len(marker) >= fenceLength {
				fenceChar, fenceLength = 0, 0
			}
			body.WriteString(line)
			body.WriteByte('\n')
			continue
		}

		if fenceChar == 0 {
			if match := headingPattern.FindStringSubmatch(trimmed); match != nil {
				flush()
				level := len(match[1])
				heading := cleanHeadingText(match[2])
				if level == 1 && strings.EqualFold(heading, strings.TrimSpace(title)) {
					for i := range headingLevels {
						headingLevels[i] = ""
					}
					path = nil
					continue
				}
				headingLevels[level] = heading
				for i := level + 1; i < len(headingLevels); i++ {
					headingLevels[i] = ""
				}
				path = path[:0]
				for i := 1; i <= level; i++ {
					if headingLevels[i] != "" {
						path = append(path, headingLevels[i])
					}
				}
				continue
			}
		}

		body.WriteString(line)
		body.WriteByte('\n')
	}
	flush()
	return sections
}

func cleanHeadingText(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, "*_`")
	return strings.TrimSpace(value)
}

func markdownFenceMarker(line string) (string, bool) {
	if len(line) < 3 || (line[0] != '`' && line[0] != '~') {
		return "", false
	}
	i := 1
	for i < len(line) && line[i] == line[0] {
		i++
	}
	if i < 3 {
		return "", false
	}
	// Ark's editor emits six backticks when two inline triple-backtick spans
	// touch inside complex table cells. The corpus contains no genuine fence
	// longer than three backticks, so treating this as inline avoids poisoning
	// the fence state for the rest of the document.
	if i >= 6 {
		return "", false
	}
	marker := line[:i]
	if strings.Contains(line[i:], marker) {
		return "", false
	}
	return marker, true
}

func chunkSection(body string, opts MarkdownChunkOptions) []string {
	blocks := splitMarkdownBlocks(body)
	var pieces []string
	for _, block := range blocks {
		pieces = append(pieces, splitOversizedBlock(block, opts)...)
	}
	return packMarkdownPieces(pieces, opts)
}

// splitMarkdownBlocks keeps fenced code and Markdown tables atomic before any
// size-based splitting. Other prose/list blocks break on blank lines.
func splitMarkdownBlocks(text string) []markdownBlock {
	lines := strings.Split(text, "\n")
	blocks := make([]markdownBlock, 0)
	for i := 0; i < len(lines); {
		if strings.TrimSpace(lines[i]) == "" {
			i++
			continue
		}
		trimmed := strings.TrimSpace(lines[i])
		if marker, ok := markdownFenceMarker(trimmed); ok {
			start := i
			i++
			for i < len(lines) {
				candidate, closing := markdownFenceMarker(strings.TrimSpace(lines[i]))
				i++
				if closing && candidate[0] == marker[0] && len(candidate) >= len(marker) {
					break
				}
			}
			blocks = append(blocks, markdownBlock{kind: "code", text: strings.Join(lines[start:i], "\n")})
			continue
		}
		if isTableStart(lines, i) {
			start := i
			i += 2
			for i < len(lines) && strings.Contains(lines[i], "|") && strings.TrimSpace(lines[i]) != "" {
				i++
			}
			blocks = append(blocks, markdownBlock{kind: "table", text: strings.Join(lines[start:i], "\n")})
			continue
		}

		start := i
		listBlock := listLinePattern.MatchString(lines[i])
		for i < len(lines) {
			if strings.TrimSpace(lines[i]) == "" {
				break
			}
			if i > start {
				if _, fenced := markdownFenceMarker(strings.TrimSpace(lines[i])); fenced || isTableStart(lines, i) {
					break
				}
				if listBlock && !listLinePattern.MatchString(lines[i]) && len(lines[i])-len(strings.TrimLeft(lines[i], " \t")) == 0 {
					break
				}
			}
			i++
		}
		kind := "prose"
		if listBlock {
			kind = "list"
		}
		blocks = append(blocks, markdownBlock{kind: kind, text: strings.Join(lines[start:i], "\n")})
	}
	return blocks
}

func isTableStart(lines []string, index int) bool {
	if index+1 >= len(lines) || !strings.Contains(lines[index], "|") {
		return false
	}
	return tableSeparatorPattern.MatchString(lines[index+1])
}

func splitOversizedBlock(block markdownBlock, opts MarkdownChunkOptions) []string {
	if utf8.RuneCountInString(block.text) <= opts.MaxSize {
		return []string{block.text}
	}
	switch block.kind {
	case "table":
		return splitMarkdownTable(block.text, opts.MaxSize)
	case "code":
		return splitFencedCode(block.text, opts.MaxSize)
	default:
		return splitMarkdownLinesWithOverlap(block.text, opts.TargetSize, opts.Overlap)
	}
}

func splitMarkdownLinesWithOverlap(text string, target, overlap int) []string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) <= 1 {
		return splitTextWithOverlap(text, target, overlap)
	}
	atomic := make([]string, 0, len(lines))
	for _, line := range lines {
		if utf8.RuneCountInString(line) <= target {
			atomic = append(atomic, line)
			continue
		}
		atomic = append(atomic, splitTextWithOverlap(line, target, 0)...)
	}

	var (
		out     []string
		current []string
		size    int
	)
	flush := func() {
		if len(current) > 0 {
			out = append(out, strings.TrimSpace(strings.Join(current, "\n")))
		}
		current = nil
		size = 0
	}
	for _, line := range atomic {
		lineSize := utf8.RuneCountInString(line)
		separator := 0
		if len(current) > 0 {
			separator = 1
		}
		if len(current) > 0 && size+separator+lineSize > target {
			previous := append([]string(nil), current...)
			flush()
			carried := 0
			for i := len(previous) - 1; i >= 0; i-- {
				candidateSize := utf8.RuneCountInString(previous[i])
				if carried+candidateSize > overlap || candidateSize+lineSize+1 > target {
					break
				}
				current = append([]string{previous[i]}, current...)
				carried += candidateSize
			}
			size = utf8.RuneCountInString(strings.Join(current, "\n"))
		}
		if len(current) > 0 {
			size++
		}
		current = append(current, line)
		size += lineSize
	}
	flush()
	return out
}

func splitMarkdownTable(table string, maxSize int) []string {
	lines := strings.Split(table, "\n")
	if len(lines) < 3 {
		return splitTextWithOverlap(table, maxSize, 0)
	}
	header := lines[:2]
	headerSize := utf8.RuneCountInString(strings.Join(header, "\n")) + 1
	if headerSize >= maxSize {
		return splitTextWithOverlap(table, maxSize, 0)
	}
	var (
		out     []string
		current = append([]string(nil), header...)
		size    = headerSize
	)
	flush := func() {
		if len(current) > len(header) {
			out = append(out, strings.Join(current, "\n"))
		}
		current = append([]string(nil), header...)
		size = headerSize
	}
	for _, row := range lines[2:] {
		rowSize := utf8.RuneCountInString(row) + 1
		if size+rowSize > maxSize && len(current) > len(header) {
			flush()
		}
		if headerSize+rowSize > maxSize {
			for _, piece := range splitTextWithOverlap(row, maxSize-headerSize, 0) {
				out = append(out, strings.Join(append(append([]string(nil), header...), piece), "\n"))
			}
			continue
		}
		current = append(current, row)
		size += rowSize
	}
	flush()
	return out
}

func splitFencedCode(code string, maxSize int) []string {
	lines := strings.Split(code, "\n")
	if len(lines) < 2 {
		return splitTextWithOverlap(code, maxSize, 0)
	}
	opening := lines[0]
	closing := lines[len(lines)-1]
	if marker, ok := markdownFenceMarker(strings.TrimSpace(closing)); !ok || marker[0] != strings.TrimSpace(opening)[0] {
		closing = strings.Repeat(string(strings.TrimSpace(opening)[0]), 3)
		lines = append(lines, closing)
	}
	budget := maxSize - utf8.RuneCountInString(opening) - utf8.RuneCountInString(closing) - 2
	if budget < 50 {
		budget = maxSize
	}
	body := lines[1 : len(lines)-1]
	normalizedBody := make([]string, 0, len(body))
	for _, line := range body {
		if utf8.RuneCountInString(line) <= budget {
			normalizedBody = append(normalizedBody, line)
			continue
		}
		normalizedBody = append(normalizedBody, splitTextWithOverlap(line, budget, 0)...)
	}
	body = normalizedBody
	var out []string
	for len(body) > 0 {
		used := 0
		end := 0
		lastBlank := -1
		for end < len(body) {
			lineSize := utf8.RuneCountInString(body[end]) + 1
			if used+lineSize > budget && end > 0 {
				break
			}
			used += lineSize
			if strings.TrimSpace(body[end]) == "" {
				lastBlank = end
			}
			end++
			if used >= budget {
				break
			}
		}
		if lastBlank > 0 && end < len(body) && lastBlank >= end/2 {
			end = lastBlank + 1
		}
		out = append(out, opening+"\n"+strings.Join(body[:end], "\n")+"\n"+closing)
		body = body[end:]
	}
	return out
}

func splitTextWithOverlap(text string, target, overlap int) []string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) == 0 {
		return nil
	}
	if target <= 0 {
		target = 1
	}
	if overlap < 0 || overlap >= target {
		overlap = 0
	}
	if len(runes) <= target {
		return []string{string(runes)}
	}
	var out []string
	for start := 0; start < len(runes); {
		end := start + target
		if end >= len(runes) {
			out = append(out, strings.TrimSpace(string(runes[start:])))
			break
		}
		floor := start + target*2/3
		if floor < end {
			for i := end; i >= floor; i-- {
				if isTextBoundary(runes[i-1]) {
					end = i
					break
				}
			}
		}
		piece := strings.TrimSpace(string(runes[start:end]))
		if piece != "" {
			out = append(out, piece)
		}
		next := end - overlap
		if next <= start {
			next = end
		}
		start = next
	}
	return out
}

func isTextBoundary(value rune) bool {
	switch value {
	case '\n', '。', '！', '？', '；', '.', '!', '?', ';':
		return true
	default:
		return false
	}
}

func closeUnmatchedFence(content string) string {
	var marker string
	for _, line := range strings.Split(content, "\n") {
		candidate, ok := markdownFenceMarker(strings.TrimSpace(line))
		if !ok {
			continue
		}
		if marker == "" {
			marker = candidate
		} else if candidate[0] == marker[0] && len(candidate) >= len(marker) {
			marker = ""
		}
	}
	if marker == "" {
		return content
	}
	return strings.TrimRight(content, "\n") + "\n" + marker
}

func packMarkdownPieces(pieces []string, opts MarkdownChunkOptions) []string {
	var (
		out     []string
		current []string
		size    int
	)
	flush := func() {
		if len(current) > 0 {
			out = append(out, strings.TrimSpace(strings.Join(current, "\n\n")))
		}
		current = nil
		size = 0
	}
	for _, piece := range pieces {
		piece = strings.TrimSpace(piece)
		if piece == "" {
			continue
		}
		pieceSize := utf8.RuneCountInString(piece)
		separator := 0
		if len(current) > 0 {
			separator = 2
		}
		combined := size + separator + pieceSize
		if len(current) > 0 && combined > opts.TargetSize && size >= opts.MinSize {
			flush()
			combined = pieceSize
		}
		if len(current) > 0 && combined > opts.MaxSize {
			flush()
		}
		current = append(current, piece)
		size += separator + pieceSize
	}
	flush()
	return out
}

func mergeSmallAdjacentChunks(chunks []MarkdownChunk, opts MarkdownChunkOptions) []MarkdownChunk {
	if len(chunks) < 2 {
		return chunks
	}
	out := make([]MarkdownChunk, 0, len(chunks))
	for _, chunk := range chunks {
		if len(out) > 0 {
			previous := &out[len(out)-1]
			if previous.CharacterCount < opts.MinSize || chunk.CharacterCount < opts.MinSize {
				if merged, ok := mergeRelatedChunks(*previous, chunk, opts.MaxSize); ok {
					*previous = merged
					continue
				}
			}
		}
		out = append(out, chunk)
	}
	return out
}

func mergeRelatedChunks(left, right MarkdownChunk, maxSize int) (MarkdownChunk, bool) {
	common := commonHeadingPrefix(left.HeadingPath, right.HeadingPath)
	leftRemainder := len(left.HeadingPath) - len(common)
	rightRemainder := len(right.HeadingPath) - len(common)
	// Merge pieces in the same section, sibling sections, or a root
	// introduction with its first top-level section. Do not cross branches.
	related := (leftRemainder == 0 && rightRemainder == 0) ||
		(leftRemainder == 1 && rightRemainder == 1) ||
		(leftRemainder == 0 && len(left.HeadingPath) == 0 && rightRemainder == 1) ||
		(rightRemainder == 0 && len(right.HeadingPath) == 0 && leftRemainder == 1)
	if !related {
		return MarkdownChunk{}, false
	}

	leftContent := addHeadingForMerge(left, len(common))
	rightContent := addHeadingForMerge(right, len(common))
	content := strings.TrimSpace(leftContent + "\n\n" + rightContent)
	size := utf8.RuneCountInString(content)
	if size > maxSize {
		return MarkdownChunk{}, false
	}
	return MarkdownChunk{
		Content:        content,
		HeadingPath:    common,
		CharacterCount: size,
	}, true
}

func addHeadingForMerge(chunk MarkdownChunk, commonLength int) string {
	if commonLength >= len(chunk.HeadingPath) {
		return chunk.Content
	}
	heading := strings.Join(chunk.HeadingPath[commonLength:], " > ")
	return "## " + heading + "\n\n" + chunk.Content
}

func equalHeadingPath(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func commonHeadingPrefix(left, right []string) []string {
	limit := len(left)
	if len(right) < limit {
		limit = len(right)
	}
	common := make([]string, 0, limit)
	for i := 0; i < limit && left[i] == right[i]; i++ {
		common = append(common, left[i])
	}
	return common
}
