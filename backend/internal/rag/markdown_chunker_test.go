package rag

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestChunkMarkdownTracksHeadingPathWithoutTitleOnlyChunk(t *testing.T) {
	text := `# Function Calling

简介内容。

## 使用流程

调用模型并处理工具结果。

### Python

运行 Python 示例。`

	chunks := ChunkMarkdown("Function Calling", text, MarkdownChunkOptions{
		TargetSize: 100,
		MinSize:    1,
		MaxSize:    140,
	})
	if len(chunks) != 3 {
		t.Fatalf("expected 3 content chunks, got %d: %#v", len(chunks), chunks)
	}
	if len(chunks[0].HeadingPath) != 0 || chunks[0].Content != "简介内容。" {
		t.Fatalf("document introduction mismatch: %#v", chunks[0])
	}
	if got := strings.Join(chunks[1].HeadingPath, " > "); got != "使用流程" {
		t.Fatalf("section path mismatch: %q", got)
	}
	if got := strings.Join(chunks[2].HeadingPath, " > "); got != "使用流程 > Python" {
		t.Fatalf("nested path mismatch: %q", got)
	}
}

func TestChunkMarkdownDoesNotTreatHeadingInsideFenceAsSection(t *testing.T) {
	text := "# 示例\n\n```bash\n# this is a shell comment\necho ok\n```"
	chunks := ChunkMarkdown("示例", text, MarkdownChunkOptions{
		TargetSize: 200,
		MinSize:    1,
		MaxSize:    240,
	})
	if len(chunks) != 1 {
		t.Fatalf("expected one code chunk, got %d", len(chunks))
	}
	if !strings.Contains(chunks[0].Content, "# this is a shell comment") {
		t.Fatalf("fenced heading-like line was lost: %q", chunks[0].Content)
	}
	if strings.Count(chunks[0].Content, "```") != 2 {
		t.Fatalf("code fence is unbalanced: %q", chunks[0].Content)
	}
}

func TestChunkMarkdownDoesNotTreatTripleBacktickInlineCodeAsFence(t *testing.T) {
	text := "# 示例\n\n## 格式\n\n```角色：xxx```\n``````Plain Text\n\n## 下一节\n\n下一节正文。"
	chunks := ChunkMarkdown("示例", text, MarkdownChunkOptions{
		TargetSize: 200,
		MinSize:    1,
		MaxSize:    240,
	})
	if len(chunks) != 2 {
		t.Fatalf("expected two sections, got %d: %#v", len(chunks), chunks)
	}
	if got := strings.Join(chunks[1].HeadingPath, " > "); got != "下一节" {
		t.Fatalf("heading after inline code was lost: %q", got)
	}
}

func TestChunkMarkdownSplitsLargeTableAndRepeatsHeader(t *testing.T) {
	var rows strings.Builder
	rows.WriteString("| 参数 | 描述 |\n| --- | --- |\n")
	for i := 0; i < 20; i++ {
		rows.WriteString("| parameter | 这是一段比较长的参数描述文字 |\n")
	}
	chunks := ChunkMarkdown("API", "# API\n\n## 请求参数\n\n"+rows.String(), MarkdownChunkOptions{
		TargetSize: 180,
		MinSize:    1,
		MaxSize:    220,
	})
	if len(chunks) < 2 {
		t.Fatalf("expected a large table to split, got %d chunk", len(chunks))
	}
	for i, chunk := range chunks {
		if !strings.HasPrefix(chunk.Content, "| 参数 | 描述 |\n| --- | --- |") {
			t.Errorf("chunk %d does not repeat table header: %q", i, chunk.Content)
		}
		if chunk.CharacterCount > 220 {
			t.Errorf("chunk %d exceeds max size: %d", i, chunk.CharacterCount)
		}
	}
}

func TestChunkMarkdownSplitsLargeCodeIntoBalancedFences(t *testing.T) {
	code := "# 示例\n\n```python\n" + strings.Repeat("print('hello world')\n", 80) + "```"
	chunks := ChunkMarkdown("示例", code, MarkdownChunkOptions{
		TargetSize: 180,
		MinSize:    1,
		MaxSize:    220,
	})
	if len(chunks) < 2 {
		t.Fatalf("expected large code block to split, got %d chunk", len(chunks))
	}
	for i, chunk := range chunks {
		if !strings.HasPrefix(chunk.Content, "```python\n") || !strings.HasSuffix(chunk.Content, "\n```") {
			t.Errorf("chunk %d has unbalanced code fence: %q", i, chunk.Content)
		}
		if chunk.CharacterCount > 220 {
			t.Errorf("chunk %d exceeds max size: %d", i, chunk.CharacterCount)
		}
	}
}

func TestChunkMarkdownPlainTextUsesNaturalBoundaryAndOverlap(t *testing.T) {
	text := "# 说明\n\n" + strings.Repeat("这是第一句话。这是第二句话。", 30)
	opts := MarkdownChunkOptions{TargetSize: 120, MinSize: 1, MaxSize: 160, Overlap: 20}
	chunks := ChunkMarkdown("说明", text, opts)
	if len(chunks) < 2 {
		t.Fatalf("expected prose to split, got %d chunk", len(chunks))
	}
	for i, chunk := range chunks {
		if chunk.CharacterCount > opts.MaxSize {
			t.Errorf("chunk %d exceeds max size: %d", i, chunk.CharacterCount)
		}
		if utf8.RuneCountInString(chunk.Content) != chunk.CharacterCount {
			t.Errorf("chunk %d character count mismatch", i)
		}
	}
	left := []rune(chunks[0].Content)
	right := []rune(chunks[1].Content)
	if len(left) < opts.Overlap || len(right) < opts.Overlap {
		t.Fatal("chunks too short to verify overlap")
	}
	if string(left[len(left)-opts.Overlap:]) != string(right[:opts.Overlap]) {
		t.Error("expected consecutive prose chunks to retain overlap")
	}
}

func TestChunkMarkdownMergesSmallSiblingAndPreservesHeadings(t *testing.T) {
	text := `# 文档

## 请求参数

参数很少。

## 返回参数

这里是较长的返回参数说明，合并后仍然属于同一篇文档，并且两个章节标题都需要保留。`
	chunks := ChunkMarkdown("文档", text, MarkdownChunkOptions{
		TargetSize: 300,
		MinSize:    40,
		MaxSize:    400,
	})
	if len(chunks) != 1 {
		t.Fatalf("expected small sibling section to merge, got %d", len(chunks))
	}
	if !strings.Contains(chunks[0].Content, "## 请求参数") || !strings.Contains(chunks[0].Content, "## 返回参数") {
		t.Fatalf("merged chunk lost section headings: %q", chunks[0].Content)
	}
	if len(chunks[0].HeadingPath) != 0 {
		t.Fatalf("merged sibling path should be their common root: %#v", chunks[0].HeadingPath)
	}
}

func TestChunkMarkdownDoesNotMergeAcrossDifferentBranches(t *testing.T) {
	text := `# 文档

## A

### 小节

短内容。

## B

### 小节

这是 B 分支下的内容，不能与 A 分支合并。`
	chunks := ChunkMarkdown("文档", text, MarkdownChunkOptions{
		TargetSize: 300,
		MinSize:    100,
		MaxSize:    400,
	})
	if len(chunks) != 2 {
		t.Fatalf("expected separate branches to remain separate, got %d: %#v", len(chunks), chunks)
	}
}

func TestChunkMarkdownDropsStandaloneHorizontalRules(t *testing.T) {
	text := `# 文档

## 第一节

---

## 第二节

有效正文。`
	chunks := ChunkMarkdown("文档", text, MarkdownChunkOptions{
		TargetSize: 100,
		MinSize:    1,
		MaxSize:    140,
	})
	if len(chunks) != 1 {
		t.Fatalf("expected only the meaningful section, got %d: %#v", len(chunks), chunks)
	}
	if chunks[0].Content != "有效正文。" {
		t.Fatalf("unexpected content: %q", chunks[0].Content)
	}
}

func TestChunkMarkdownIsDeterministic(t *testing.T) {
	text := "# 标题\n\n## 第一节\n\n正文。\n\n## 第二节\n\n更多正文。"
	opts := DefaultMarkdownChunkOptions()
	first := ChunkMarkdown("标题", text, opts)
	second := ChunkMarkdown("标题", text, opts)
	if len(first) != len(second) {
		t.Fatalf("chunk count changed: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i].Content != second[i].Content || strings.Join(first[i].HeadingPath, "/") != strings.Join(second[i].HeadingPath, "/") {
			t.Fatalf("chunk %d is not deterministic", i)
		}
	}
}
