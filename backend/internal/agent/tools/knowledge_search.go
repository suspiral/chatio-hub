package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"chatio-hub/backend/internal/agent"
)

// KnowledgeSearchTool 知识库检索工具
type KnowledgeSearchTool struct {
	searcher KnowledgeSearcher
}

func NewKnowledgeSearchTool(searcher KnowledgeSearcher) *KnowledgeSearchTool {
	return &KnowledgeSearchTool{searcher: searcher}
}

func (t *KnowledgeSearchTool) Name() string {
	return "knowledge_search"
}

func (t *KnowledgeSearchTool) Description() string {
	return "搜索知识库获取相关官方文档片段。产品功能、API 参数、计费价格、限流与 429、错误码、故障排查、知识库、Prompt、Function Calling、MCP、联网搜索等问题都应优先调用。返回结果会标注来源文档与片段，可在回复中引用；只有首轮结果明显缺少关键部分时才换一个更精确的查询补充搜索一次。"
}

func (t *KnowledgeSearchTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"query": {
				"type": "string",
				"description": "搜索关键词或问题描述"
			}
		},
		"required": ["query"]
	}`)
}

func (t *KnowledgeSearchTool) Execute(ctx context.Context, input json.RawMessage) (*agent.ToolResult, error) {
	var req struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &agent.ToolResult{Success: false, Content: "参数解析失败"}, nil
	}
	searchQuery := strings.TrimSpace(req.Query)
	if searchQuery == "" {
		return &agent.ToolResult{Success: false, Content: "请提供搜索关键词"}, nil
	}
	if t.searcher == nil {
		return &agent.ToolResult{Success: false, Content: "知识库检索未配置"}, nil
	}

	// 使用模型生成的查询执行混合检索，使补充调用可以细化搜索条件
	results, err := t.searcher.Retrieve(ctx, searchQuery, 5)
	if err != nil {
		return &agent.ToolResult{
			Success:  false,
			Content:  "知识库搜索失败",
			Metadata: map[string]any{"error": err.Error()},
		}, nil
	}

	if len(results) == 0 {
		return &agent.ToolResult{
			Success: true,
			Content: "未找到相关知识。必要时建议转人工处理。",
			Metadata: map[string]any{
				"result_count": 0,
			},
		}, nil
	}

	// 格式化结果，附带来源信息以便模型引用文档和片段
	var b strings.Builder
	fmt.Fprintf(&b, "找到 %d 条相关知识片段：\n\n", len(results))
	for i, r := range results {
		section := ""
		if len(r.HeadingPath) > 0 {
			section = " | 章节：" + strings.Join(r.HeadingPath, " > ")
		}
		fmt.Fprintf(&b, "%d. [来源：《%s》| 文档ID：%s%s | 第 %d 段 | 匹配方式：%s]\n%s\n\n",
			i+1, r.DocumentTitle, r.DocumentID, section, r.ChunkIndex+1, r.Source, r.Content)
	}
	b.WriteString("请在回复中基于以上片段作答,并在合适处引用来源。")

	return &agent.ToolResult{
		Success: true,
		Content: b.String(),
		Metadata: map[string]any{
			"result_count": len(results),
			"search_query": searchQuery,
		},
	}, nil
}
