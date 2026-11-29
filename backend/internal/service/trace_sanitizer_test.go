package service

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"chatio-hub/backend/internal/model"
)

func TestSanitizeTrace_NilInput(t *testing.T) {
	result := SanitizeTrace(nil)
	if result != nil {
		t.Errorf("SanitizeTrace(nil) should return nil, got %+v", result)
	}
}

func TestSanitizeTrace_EmptySteps(t *testing.T) {
	trace := &model.ReasoningTrace{
		Steps:     []model.ReasoningStep{},
		TotalTime: 1000,
	}

	result := SanitizeTrace(trace)

	if result == nil {
		t.Fatal("SanitizeTrace should not return nil for empty steps")
	}
	if len(result.Steps) != 0 {
		t.Errorf("Expected 0 steps, got %d", len(result.Steps))
	}
	if result.TotalTime != 1000 {
		t.Errorf("Expected TotalTime=1000, got %d", result.TotalTime)
	}
}

func TestSanitizeTrace_IntentStep(t *testing.T) {
	trace := &model.ReasoningTrace{
		Steps: []model.ReasoningStep{
			{
				Type:      "intent",
				Timestamp: time.Now(),
				Title:     "Intent Analysis",
				Content:   "User wants pricing info",
				Duration:  500,
			},
		},
		TotalTime: 500,
	}

	result := SanitizeTrace(trace)

	if len(result.Steps) != 1 {
		t.Fatalf("Expected 1 step, got %d", len(result.Steps))
	}

	step := result.Steps[0]
	if step.Type != "understanding" {
		t.Errorf("Expected type=understanding, got %s", step.Type)
	}
	if step.Title != "理解问题" {
		t.Errorf("Expected title=理解问题, got %s", step.Title)
	}
	if step.Status != "success" {
		t.Errorf("Expected status=success, got %s", step.Status)
	}
	if step.Duration != 500 {
		t.Errorf("Expected duration=500, got %d", step.Duration)
	}
}

func TestSanitizeTrace_MemoryStep(t *testing.T) {
	trace := &model.ReasoningTrace{
		Steps: []model.ReasoningStep{
			{
				Type:      "memory",
				Timestamp: time.Now(),
				Title:     "Load Memory",
				Content:   "Loaded context",
				Data: map[string]interface{}{
					"memory_count": 3,
					"memories": []map[string]interface{}{
						map[string]interface{}{"content": "memory 1"},
						map[string]interface{}{"content": "memory 2"},
						map[string]interface{}{"content": "memory 3"},
					},
				},
				Duration: 300,
			},
		},
		TotalTime: 300,
	}

	result := SanitizeTrace(trace)

	if len(result.Steps) != 1 {
		t.Fatalf("Expected 1 step, got %d", len(result.Steps))
	}

	step := result.Steps[0]
	if step.Type != "search" {
		t.Errorf("Expected type=search, got %s", step.Type)
	}
	if step.Title != "读取对话上下文" {
		t.Errorf("Expected title=读取对话上下文, got %s", step.Title)
	}
	if step.Summary != "读取对话上下文（3 条）" {
		t.Errorf("Expected summary with count=3, got %s", step.Summary)
	}
}

func TestSanitizeTrace_KnowledgeSearchTool(t *testing.T) {
	tests := []struct {
		name        string
		resultCount interface{}
		wantSummary string
	}{
		{
			name:        "with results array",
			resultCount: []interface{}{1, 2, 3, 4, 5},
			wantSummary: "找到 5 条相关资料",
		},
		{
			name:        "with result_count int",
			resultCount: 3,
			wantSummary: "找到 3 条相关资料",
		},
		{
			name:        "no results",
			resultCount: nil,
			wantSummary: "未找到相关资料",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := map[string]interface{}{
				"tool_name": "knowledge_search",
				"status":    "success",
			}

			if results, ok := tt.resultCount.([]interface{}); ok {
				data["results"] = results
			} else if count, ok := tt.resultCount.(int); ok {
				data["result_count"] = count
			}

			trace := &model.ReasoningTrace{
				Steps: []model.ReasoningStep{
					{
						Type:     "tool",
						Title:    "Search Knowledge",
						Content:  "Searching...",
						Data:     data,
						Duration: 1500,
					},
				},
				TotalTime: 1500,
			}

			result := SanitizeTrace(trace)

			if len(result.Steps) != 1 {
				t.Fatalf("Expected 1 step, got %d", len(result.Steps))
			}

			step := result.Steps[0]
			if step.Type != "tool" {
				t.Errorf("Expected type=tool, got %s", step.Type)
			}
			if step.Title != "搜索知识库" {
				t.Errorf("Expected title=搜索知识库, got %s", step.Title)
			}
			if step.Summary != tt.wantSummary {
				t.Errorf("Expected summary=%s, got %s", tt.wantSummary, step.Summary)
			}
			if step.Status != "success" {
				t.Errorf("Expected status=success, got %s", step.Status)
			}
		})
	}
}

func TestSanitizeTrace_HandoffTool(t *testing.T) {
	trace := &model.ReasoningTrace{
		Steps: []model.ReasoningStep{
			{
				Type:    "tool",
				Title:   "Request Handoff",
				Content: "Handoff requested",
				Data: map[string]interface{}{
					"tool_name": "request_human_handoff",
					"status":    "success",
				},
				Duration: 200,
			},
		},
		TotalTime: 200,
	}

	result := SanitizeTrace(trace)

	step := result.Steps[0]
	if step.Title != "请求人工客服" {
		t.Errorf("Expected title=请求人工客服, got %s", step.Title)
	}
	if step.Summary != "已转接人工客服" {
		t.Errorf("Expected summary=已转接人工客服, got %s", step.Summary)
	}
}

func TestSanitizeTrace_UtilityTools(t *testing.T) {
	tests := []struct {
		name        string
		toolName    string
		status      string
		wantTitle   string
		wantSummary string
	}{
		{name: "当前时间成功", toolName: "get_current_time", status: "success", wantTitle: "获取当前时间", wantSummary: "已获取当前时间"},
		{name: "当前时间失败", toolName: "get_current_time", status: "error", wantTitle: "获取当前时间", wantSummary: "获取失败"},
		{name: "计算成功", toolName: "calculator", status: "success", wantTitle: "执行计算", wantSummary: "计算完成"},
		{name: "计算失败", toolName: "calculator", status: "failed", wantTitle: "执行计算", wantSummary: "计算失败"},
		{name: "JSON 校验成功", toolName: "validate_json_syntax", status: "success", wantTitle: "校验 JSON", wantSummary: "语法检查完成"},
		{name: "JSON 校验跳过", toolName: "validate_json_syntax", status: "skipped", wantTitle: "校验 JSON", wantSummary: "已跳过"},
		{name: "知识目录查询成功", toolName: "knowledge_list_documents", status: "success", wantTitle: "查看知识库目录", wantSummary: "已浏览文档清单"},
		{name: "知识全文精读成功", toolName: "knowledge_read_document", status: "success", wantTitle: "精读知识文档", wantSummary: "已读取文档上下文"},
		{name: "会话主题更新成功", toolName: "update_conversation_title", status: "success", wantTitle: "整理会话主题", wantSummary: "已提炼会话主题"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trace := &model.ReasoningTrace{Steps: []model.ReasoningStep{{
				Type: "tool",
				Data: map[string]interface{}{
					"tool_name": tt.toolName,
					"status":    tt.status,
				},
			}}}
			result := SanitizeTrace(trace)
			if len(result.Steps) != 1 {
				t.Fatalf("steps = %d", len(result.Steps))
			}
			step := result.Steps[0]
			if step.Title != tt.wantTitle || step.Summary != tt.wantSummary {
				t.Fatalf("step = %+v", step)
			}
			if step.ToolName != tt.toolName {
				t.Fatalf("tool_name = %q, want %q", step.ToolName, tt.toolName)
			}
		})
	}
}

func TestSanitizeTrace_UnknownToolNameIsHidden(t *testing.T) {
	trace := &model.ReasoningTrace{Steps: []model.ReasoningStep{{
		Type: "tool",
		Data: map[string]interface{}{
			"tool_name": "internal_account_lookup",
			"status":    "success",
		},
	}}}

	step := SanitizeTrace(trace).Steps[0]
	if step.ToolName != "" {
		t.Fatalf("未知工具名不应公开，实际为 %q", step.ToolName)
	}
	if step.Title != "执行操作" || step.Summary != "工具调用完成" {
		t.Fatalf("未知工具应使用通用文案，实际为 %+v", step)
	}
}

func TestSanitizeTrace_FailedTool(t *testing.T) {
	trace := &model.ReasoningTrace{
		Steps: []model.ReasoningStep{
			{
				Type:    "tool",
				Title:   "Tool Call",
				Content: "Failed",
				Data: map[string]interface{}{
					"tool_name": "knowledge_search",
					"status":    "failed",
				},
				Duration: 100,
			},
		},
		TotalTime: 100,
	}

	result := SanitizeTrace(trace)

	step := result.Steps[0]
	if step.Status != "failed" {
		t.Errorf("Expected status=failed, got %s", step.Status)
	}
	if step.Summary != "搜索失败" {
		t.Errorf("Expected failed summary, got %s", step.Summary)
	}
}

func TestSanitizeTrace_FalseSuccessFlagIsFailed(t *testing.T) {
	trace := &model.ReasoningTrace{Steps: []model.ReasoningStep{{
		Type: "tool",
		Data: map[string]interface{}{
			"tool_name": "request_human_handoff",
			"status":    "success",
			"success":   false,
		},
	}}}

	step := SanitizeTrace(trace).Steps[0]
	if step.Status != "failed" || step.Summary != "转接失败" {
		t.Fatalf("unexpected public failure step: %+v", step)
	}
}

func TestSanitizeTrace_SkippedTool(t *testing.T) {
	trace := &model.ReasoningTrace{Steps: []model.ReasoningStep{{
		Type: "tool",
		Data: map[string]interface{}{
			"tool_name": "knowledge_search",
			"status":    "skipped",
			"success":   false,
		},
	}}}

	step := SanitizeTrace(trace).Steps[0]
	if step.Status != "skipped" || step.Summary != "已跳过重复搜索" {
		t.Fatalf("unexpected public skipped step: %+v", step)
	}
}

func TestSanitizeTrace_MultipleSteps(t *testing.T) {
	trace := &model.ReasoningTrace{
		Steps: []model.ReasoningStep{
			{Type: "intent", Duration: 100},
			{Type: "memory", Duration: 200, Data: map[string]interface{}{"memories": []interface{}{1, 2}}},
			{Type: "tool", Duration: 1500, Data: map[string]interface{}{"tool_name": "knowledge_search", "result_count": 5}},
			{Type: "generate", Duration: 800},
		},
		TotalTime: 2600,
	}

	result := SanitizeTrace(trace)

	if len(result.Steps) != 4 {
		t.Fatalf("Expected 4 steps, got %d", len(result.Steps))
	}

	if result.TotalTime != 2600 {
		t.Errorf("Expected TotalTime=2600, got %d", result.TotalTime)
	}

	// Verify step types
	expectedTypes := []string{"understanding", "search", "tool", "generating"}
	for i, expected := range expectedTypes {
		if result.Steps[i].Type != expected {
			t.Errorf("Step %d: expected type=%s, got %s", i, expected, result.Steps[i].Type)
		}
	}
}

func TestSanitizeTrace_UnknownStepTypeSkipped(t *testing.T) {
	trace := &model.ReasoningTrace{
		Steps: []model.ReasoningStep{
			{Type: "intent", Duration: 100},
			{Type: "unknown_type", Duration: 200},
			{Type: "generate", Duration: 300},
		},
		TotalTime: 600,
	}

	result := SanitizeTrace(trace)

	// Unknown step should be skipped
	if len(result.Steps) != 2 {
		t.Fatalf("Expected 2 steps (unknown skipped), got %d", len(result.Steps))
	}
}

func TestSanitizeTrace_NoSensitiveDataLeaked(t *testing.T) {
	trace := &model.ReasoningTrace{
		Steps: []model.ReasoningStep{
			{
				Type:    "tool",
				Title:   "Search",
				Content: "INTERNAL: API key xyz123, user context: sensitive data",
				Data: map[string]interface{}{
					"tool_name":       "knowledge_search",
					"api_key":         "secret_key",
					"internal_params": map[string]interface{}{"user_id": 12345},
					"result_count":    3,
				},
				Duration: 1000,
			},
		},
		TotalTime: 1000,
	}

	result := SanitizeTrace(trace)

	step := result.Steps[0]

	// Verify no sensitive fields in summary
	if len(step.Summary) > 100 {
		t.Errorf("Summary too long, may contain sensitive data: %s", step.Summary)
	}

	// Summary should only contain safe info
	if step.Summary != "找到 3 条相关资料" {
		t.Errorf("Unexpected summary (may leak data): %s", step.Summary)
	}

	payload, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("序列化公开轨迹失败: %v", err)
	}
	serialized := string(payload)
	for _, sensitive := range []string{"secret_key", "internal_params", "xyz123", "user_id"} {
		if strings.Contains(serialized, sensitive) {
			t.Fatalf("公开轨迹泄露敏感字段 %q: %s", sensitive, serialized)
		}
	}
	if !strings.Contains(serialized, `"tool_name":"knowledge_search"`) {
		t.Fatalf("公开轨迹缺少安全工具名: %s", serialized)
	}
}
