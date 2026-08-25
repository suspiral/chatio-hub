package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestCurrentTimeToolUsesRequestedTimezone(t *testing.T) {
	tool := &CurrentTimeTool{
		now: func() time.Time {
			return time.Date(2026, time.August, 25, 14, 45, 0, 0, time.UTC)
		},
	}

	result, err := tool.Execute(context.Background(), json.RawMessage(`{"timezone":"Asia/Shanghai"}`))
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !result.Success {
		t.Fatalf("Execute() result = %+v", result)
	}

	var payload struct {
		Datetime string `json:"datetime"`
		Timezone string `json:"timezone"`
	}
	if err := json.Unmarshal([]byte(result.Content), &payload); err != nil {
		t.Fatalf("解析结果失败: %v", err)
	}
	if payload.Datetime != "2026-08-25 22:45:00" {
		t.Fatalf("datetime = %q", payload.Datetime)
	}
	if payload.Timezone != "Asia/Shanghai" {
		t.Fatalf("timezone = %q", payload.Timezone)
	}
}

func TestCurrentTimeToolRejectsInvalidTimezone(t *testing.T) {
	tool := NewCurrentTimeTool()
	result, err := tool.Execute(context.Background(), json.RawMessage(`{"timezone":"Mars/Base"}`))
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if result.Success || !strings.Contains(result.Error, "无效时区") {
		t.Fatalf("Execute() result = %+v", result)
	}
}

func TestCalculatorToolEvaluatesArithmetic(t *testing.T) {
	tool := NewCalculatorTool()
	result, err := tool.Execute(context.Background(), json.RawMessage(`{"expression":"(123 * 0.8) + 10"}`))
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !result.Success {
		t.Fatalf("Execute() result = %+v", result)
	}

	var payload struct {
		Result float64 `json:"result"`
	}
	if err := json.Unmarshal([]byte(result.Content), &payload); err != nil {
		t.Fatalf("解析结果失败: %v", err)
	}
	if payload.Result != 108.4 {
		t.Fatalf("result = %v", payload.Result)
	}
}

func TestCalculatorToolRejectsUnsafeOrInvalidExpressions(t *testing.T) {
	tool := NewCalculatorTool()
	tests := []struct {
		name       string
		expression string
		wantError  string
	}{
		{name: "除以零", expression: "1 / 0", wantError: "除数不能为零"},
		{name: "函数调用", expression: "print(1)", wantError: "仅支持数字、括号和四则运算"},
		{name: "比较运算", expression: "1 > 0", wantError: "不支持运算符"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, err := json.Marshal(map[string]string{"expression": tt.expression})
			if err != nil {
				t.Fatal(err)
			}
			result, err := tool.Execute(context.Background(), input)
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if result.Success || !strings.Contains(result.Error, tt.wantError) {
				t.Fatalf("Execute() result = %+v", result)
			}
		})
	}
}

func TestValidateJSONSyntaxTool(t *testing.T) {
	tool := NewValidateJSONSyntaxTool()

	t.Run("合法对象", func(t *testing.T) {
		input, err := json.Marshal(map[string]string{"content": `{"model":"deepseek-chat"}`})
		if err != nil {
			t.Fatal(err)
		}
		result, err := tool.Execute(context.Background(), input)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		var payload struct {
			Valid bool   `json:"valid"`
			Type  string `json:"type"`
		}
		if err := json.Unmarshal([]byte(result.Content), &payload); err != nil {
			t.Fatal(err)
		}
		if !result.Success || !payload.Valid || payload.Type != "object" {
			t.Fatalf("Execute() result = %+v, payload = %+v", result, payload)
		}
	})

	t.Run("多余逗号", func(t *testing.T) {
		input, err := json.Marshal(map[string]string{"content": `{"model":"deepseek-chat",}`})
		if err != nil {
			t.Fatal(err)
		}
		result, err := tool.Execute(context.Background(), input)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		var payload struct {
			Valid  bool   `json:"valid"`
			Error  string `json:"error"`
			Offset int64  `json:"offset"`
		}
		if err := json.Unmarshal([]byte(result.Content), &payload); err != nil {
			t.Fatal(err)
		}
		if !result.Success || payload.Valid || payload.Error == "" || payload.Offset == 0 {
			t.Fatalf("Execute() result = %+v, payload = %+v", result, payload)
		}
	})
}
