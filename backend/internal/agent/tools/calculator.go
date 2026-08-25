package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"strconv"
	"strings"

	"chatio-hub/backend/internal/agent"
)

const maxExpressionLength = 256

// CalculatorTool 计算受限的四则运算表达式。
type CalculatorTool struct{}

func NewCalculatorTool() *CalculatorTool {
	return &CalculatorTool{}
}

func (t *CalculatorTool) Name() string {
	return "calculator"
}

func (t *CalculatorTool) Description() string {
	return "精确计算只包含数字、括号和 +、-、*、/ 的算术表达式。需要进行金额、比例或普通四则运算时调用。"
}

func (t *CalculatorTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"expression": {
				"type": "string",
				"description": "四则运算表达式，例如 (123 * 0.8) + 10",
				"maxLength": 256
			}
		},
		"required": ["expression"]
	}`)
}

func (t *CalculatorTool) Execute(_ context.Context, input json.RawMessage) (*agent.ToolResult, error) {
	var req struct {
		Expression string `json:"expression"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &agent.ToolResult{Success: false, Error: "参数解析失败"}, nil
	}

	expression := strings.TrimSpace(req.Expression)
	if expression == "" {
		return &agent.ToolResult{Success: false, Error: "请提供计算表达式"}, nil
	}
	if len(expression) > maxExpressionLength {
		return &agent.ToolResult{Success: false, Error: "计算表达式过长"}, nil
	}

	expr, err := parser.ParseExpr(expression)
	if err != nil {
		return &agent.ToolResult{Success: false, Error: "计算表达式格式错误"}, nil
	}
	result, err := evaluateArithmetic(expr)
	if err != nil {
		return &agent.ToolResult{Success: false, Error: err.Error()}, nil
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return &agent.ToolResult{Success: false, Error: "计算结果超出有效范围"}, nil
	}

	content, err := json.Marshal(struct {
		Result float64 `json:"result"`
	}{Result: result})
	if err != nil {
		return nil, fmt.Errorf("序列化计算结果: %w", err)
	}

	return &agent.ToolResult{Success: true, Content: string(content)}, nil
}

func evaluateArithmetic(expr ast.Expr) (float64, error) {
	switch node := expr.(type) {
	case *ast.BasicLit:
		if node.Kind != token.INT && node.Kind != token.FLOAT {
			return 0, fmt.Errorf("仅支持数字和四则运算")
		}
		value, err := strconv.ParseFloat(node.Value, 64)
		if err != nil {
			return 0, fmt.Errorf("无法解析数字 %q", node.Value)
		}
		return value, nil

	case *ast.ParenExpr:
		return evaluateArithmetic(node.X)

	case *ast.UnaryExpr:
		value, err := evaluateArithmetic(node.X)
		if err != nil {
			return 0, err
		}
		switch node.Op {
		case token.ADD:
			return value, nil
		case token.SUB:
			return -value, nil
		default:
			return 0, fmt.Errorf("不支持运算符 %q", node.Op)
		}

	case *ast.BinaryExpr:
		left, err := evaluateArithmetic(node.X)
		if err != nil {
			return 0, err
		}
		right, err := evaluateArithmetic(node.Y)
		if err != nil {
			return 0, err
		}
		switch node.Op {
		case token.ADD:
			return left + right, nil
		case token.SUB:
			return left - right, nil
		case token.MUL:
			return left * right, nil
		case token.QUO:
			if right == 0 {
				return 0, fmt.Errorf("除数不能为零")
			}
			return left / right, nil
		default:
			return 0, fmt.Errorf("不支持运算符 %q", node.Op)
		}

	default:
		return 0, fmt.Errorf("仅支持数字、括号和四则运算")
	}
}
