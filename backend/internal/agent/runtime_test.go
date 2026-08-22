package agent

import (
	"encoding/json"
	"errors"
	"testing"

	"chatio-hub/backend/internal/model"
)

func TestExcludeMessageByID(t *testing.T) {
	messages := []model.Message{
		{ID: "previous", Content: "上一条"},
		{ID: "current", Content: "当前问题"},
	}

	filtered := excludeMessageByID(messages, "current")
	if len(filtered) != 1 {
		t.Fatalf("expected one historical message, got %d", len(filtered))
	}
	if filtered[0].ID != "previous" {
		t.Fatalf("unexpected message retained: %q", filtered[0].ID)
	}
	if len(messages) != 2 {
		t.Fatal("input slice must not be modified")
	}
}

func TestToolCallSignatureCanonicalizesJSON(t *testing.T) {
	first := toolCallSignature("knowledge_search", json.RawMessage(`{"query":"限流","top_k":5}`))
	second := toolCallSignature("knowledge_search", json.RawMessage(`{ "top_k": 5, "query": "限流" }`))
	if first != second {
		t.Fatalf("expected equivalent JSON arguments to share a signature: %q != %q", first, second)
	}

	different := toolCallSignature("knowledge_search", json.RawMessage(`{"query":"计费","top_k":5}`))
	if first == different {
		t.Fatal("different arguments must not share a signature")
	}
}

func TestContainsInternalToolProtocol(t *testing.T) {
	if !containsInternalToolProtocol(`<｜｜DSML｜｜tool_calls><｜｜DSML｜｜invoke name="knowledge_search">`) {
		t.Fatal("expected DSML tool protocol to be detected")
	}
	if containsInternalToolProtocol("Function Calling 的响应可能包含 tool_calls 字段。") {
		t.Fatal("normal documentation text must not be treated as protocol leakage")
	}
}

func TestResolveToolStatus(t *testing.T) {
	tests := []struct {
		name    string
		current string
		result  *ToolResult
		err     error
		want    string
	}{
		{name: "success", current: "success", result: &ToolResult{Success: true}, want: "success"},
		{name: "tool result failure", current: "success", result: &ToolResult{Success: false}, want: "error"},
		{name: "execution error", current: "success", result: &ToolResult{Success: true}, err: errors.New("failed"), want: "error"},
		{name: "nil result", current: "success", want: "error"},
		{name: "skipped remains skipped", current: "skipped", result: &ToolResult{Success: false}, want: "skipped"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveToolStatus(tt.current, tt.result, tt.err); got != tt.want {
				t.Fatalf("resolveToolStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExtractKnowledgeCountFromOutput(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   int
	}{
		{name: "results", output: "找到 5 条相关知识片段：\n\n1. 内容", want: 5},
		{name: "no results", output: "未找到相关知识。建议转人工处理或创建工单。", want: 0},
		{name: "unknown format", output: "知识库检索完成", want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractKnowledgeCountFromOutput(tt.output); got != tt.want {
				t.Fatalf("extractKnowledgeCountFromOutput() = %d, want %d", got, tt.want)
			}
		})
	}
}
