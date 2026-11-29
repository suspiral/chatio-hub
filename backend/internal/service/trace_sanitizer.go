package service

import (
	"fmt"

	"chatio-hub/backend/internal/model"
)

// SanitizeTrace 将管理员执行轨迹转换为 Widget 可以安全展示的公开轨迹。
// 转换过程会删除内部参数和原始结果，只保留面向访客的步骤摘要。
func SanitizeTrace(trace *model.ReasoningTrace) *model.PublicProcessingTrace {
	if trace == nil {
		return nil
	}

	publicSteps := make([]model.PublicProcessingStep, 0, len(trace.Steps))

	for _, step := range trace.Steps {
		publicStep := sanitizeStep(step)
		if publicStep != nil {
			publicSteps = append(publicSteps, *publicStep)
		}
	}

	return &model.PublicProcessingTrace{
		Steps:     publicSteps,
		TotalTime: trace.TotalTime,
	}
}

func sanitizeStep(step model.ReasoningStep) *model.PublicProcessingStep {
	switch step.Type {
	case "intent":
		return &model.PublicProcessingStep{
			Type:     "understanding",
			Title:    "理解问题",
			Status:   "success",
			Summary:  "分析用户问题意图",
			Duration: step.Duration,
		}

	case "memory":
		count := extractMemoryCount(step)
		summary := fmt.Sprintf("读取对话上下文（%d 条）", count)
		return &model.PublicProcessingStep{
			Type:     "search",
			Title:    "读取对话上下文",
			Status:   "success",
			Summary:  summary,
			Duration: step.Duration,
		}

	case "tool":
		return sanitizeToolStep(step)

	case "reasoning":
		return &model.PublicProcessingStep{
			Type:     "generating",
			Title:    "生成回答",
			Status:   "success",
			Summary:  "整合信息并生成回复",
			Duration: step.Duration,
		}

	case "generate":
		return &model.PublicProcessingStep{
			Type:     "generating",
			Title:    "已完成",
			Status:   "success",
			Summary:  "回答已生成",
			Duration: step.Duration,
		}

	default:
		// 未知步骤不对访客公开。
		return nil
	}
}

func sanitizeToolStep(step model.ReasoningStep) *model.PublicProcessingStep {
	// 工具名只用于白名单映射，不直接透传任意内部名称。
	toolName := "未知工具"
	if step.Data != nil {
		if name, ok := step.Data["tool_name"].(string); ok {
			toolName = name
		}
	}

	status := publicToolStatus(step)
	title, summary := mapToolToPublic(toolName, status, step)

	return &model.PublicProcessingStep{
		Type:     "tool",
		Title:    title,
		ToolName: publicToolName(toolName),
		Status:   status,
		Summary:  summary,
		Duration: step.Duration,
	}
}

// SanitizeStreamStep 将实时工具进度事件转换为面向客户端展示的安全结构。
// includeInternalToolName 为 false 时（Widget 端）仅保留白名单工具名与脱敏中文文案。
func SanitizeStreamStep(
	toolName string,
	status string,
	resultCount int,
	includeInternalToolName bool,
) (safeToolName, title, summary string) {
	safeToolName = publicToolName(toolName)
	if includeInternalToolName && safeToolName == "" {
		safeToolName = toolName
	}

	if status == "running" {
		switch toolName {
		case "knowledge_search":
			return safeToolName, "搜索知识库", "正在检索相关资料…"
		case "knowledge_list_documents":
			return safeToolName, "查看知识库目录", "正在浏览文档清单…"
		case "knowledge_read_document":
			return safeToolName, "精读知识文档", "正在读取文档上下文…"
		case "update_conversation_title":
			return safeToolName, "整理会话主题", "正在提炼会话标题…"
		case "get_current_time":
			return safeToolName, "获取当前时间", "正在查询当前时间…"
		case "calculator":
			return safeToolName, "执行计算", "正在计算结果…"
		case "validate_json_syntax":
			return safeToolName, "校验 JSON", "正在检查语法…"
		case "request_human_handoff":
			return safeToolName, "请求人工客服", "正在转接人工客服…"
		default:
			return safeToolName, "执行操作", "正在处理中…"
		}
	}

	step := model.ReasoningStep{
		Type: "tool",
		Data: map[string]any{
			"tool_name": toolName,
			"status":    status,
		},
	}
	if resultCount >= 0 {
		step.Data["result_count"] = resultCount
	}
	title, summary = mapToolToPublic(toolName, status, step)
	return safeToolName, title, summary
}

// publicToolName 只公开产品允许访客识别的工具标识。
// 新增工具时必须在这里显式登记，避免意外暴露内部能力名称。
func publicToolName(toolName string) string {
	switch toolName {
	case "knowledge_search",
		"knowledge_list_documents",
		"knowledge_read_document",
		"update_conversation_title",
		"get_current_time",
		"calculator",
		"validate_json_syntax",
		"request_human_handoff":
		return toolName
	default:
		return ""
	}
}

func publicToolStatus(step model.ReasoningStep) string {
	if step.Data == nil {
		return "success"
	}
	if status, ok := step.Data["status"].(string); ok {
		switch status {
		case "error", "failed":
			return "failed"
		case "skipped":
			return "skipped"
		}
	}
	if success, ok := step.Data["success"].(bool); ok && !success {
		return "failed"
	}
	return "success"
}

func mapToolToPublic(toolName, status string, step model.ReasoningStep) (title, summary string) {
	if status == "skipped" {
		switch toolName {
		case "knowledge_search":
			return "搜索知识库", "已跳过重复搜索"
		case "knowledge_list_documents":
			return "查看知识库目录", "已跳过"
		case "knowledge_read_document":
			return "精读知识文档", "已跳过重复读取"
		case "update_conversation_title":
			return "整理会话主题", "已跳过"
		case "get_current_time":
			return "获取当前时间", "已跳过"
		case "calculator":
			return "执行计算", "已跳过"
		case "validate_json_syntax":
			return "校验 JSON", "已跳过"
		case "request_human_handoff":
			return "请求人工客服", "已跳过"
		default:
			return "执行操作", "已跳过"
		}
	}

	switch toolName {
	case "knowledge_search":
		if status == "failed" {
			return "搜索知识库", "搜索失败"
		}

		count := extractKnowledgeCount(step)
		if count > 0 {
			return "搜索知识库", fmt.Sprintf("找到 %d 条相关资料", count)
		}
		return "搜索知识库", "未找到相关资料"

	case "knowledge_list_documents":
		if status == "failed" {
			return "查看知识库目录", "查询失败"
		}
		return "查看知识库目录", "已浏览文档清单"

	case "knowledge_read_document":
		if status == "failed" {
			return "精读知识文档", "读取失败"
		}
		return "精读知识文档", "已读取文档上下文"

	case "update_conversation_title":
		if status == "failed" {
			return "整理会话主题", "更新失败"
		}
		return "整理会话主题", "已提炼会话主题"

	case "get_current_time":
		if status == "failed" {
			return "获取当前时间", "获取失败"
		}
		return "获取当前时间", "已获取当前时间"

	case "calculator":
		if status == "failed" {
			return "执行计算", "计算失败"
		}
		return "执行计算", "计算完成"

	case "validate_json_syntax":
		if status == "failed" {
			return "校验 JSON", "校验失败"
		}
		return "校验 JSON", "语法检查完成"

	case "request_human_handoff":
		if status == "failed" {
			return "请求人工客服", "转接失败"
		}
		return "请求人工客服", "已转接人工客服"

	default:
		if status == "failed" {
			return "执行操作", "执行失败"
		}
		return "执行操作", "工具调用完成"
	}
}

func extractMemoryCount(step model.ReasoningStep) int {
	if step.Data == nil {
		return 0
	}
	if count, ok := numericCount(step.Data["memory_count"]); ok {
		return count
	}

	if memories, ok := step.Data["memories"].([]interface{}); ok {
		return len(memories)
	}
	if memories, ok := step.Data["memories"].([]map[string]interface{}); ok {
		return len(memories)
	}

	return 0
}

func extractKnowledgeCount(step model.ReasoningStep) int {
	if step.Data == nil {
		return 0
	}

	// 兼容旧轨迹中的结果数组。
	if results, ok := step.Data["results"].([]interface{}); ok {
		return len(results)
	}

	// 优先读取当前轨迹使用的结果数量字段。
	if count, ok := numericCount(step.Data["result_count"]); ok {
		return count
	}

	return 0
}

func numericCount(value interface{}) (int, bool) {
	switch count := value.(type) {
	case int:
		return count, true
	case int32:
		return int(count), true
	case int64:
		return int(count), true
	case float32:
		return int(count), true
	case float64:
		return int(count), true
	default:
		return 0, false
	}
}
