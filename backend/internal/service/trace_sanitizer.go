package service

import (
	"fmt"
	"strings"

	"chatio-hub/backend/internal/model"
)

// SanitizeTrace converts an admin-level ReasoningTrace to a PublicProcessingTrace
// suitable for widget/visitor consumption. It removes sensitive data, simplifies
// step types, and provides user-friendly summaries.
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
		// Skip unknown step types
		return nil
	}
}

func sanitizeToolStep(step model.ReasoningStep) *model.PublicProcessingStep {
	// Extract tool name from data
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
		Status:   status,
		Summary:  summary,
		Duration: step.Duration,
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
		case "get_current_time":
			return "获取当前时间", "已跳过"
		case "calculator":
			return "执行计算", "已跳过"
		case "validate_json_syntax":
			return "校验 JSON", "已跳过"
		case "create_ticket":
			return "创建服务工单", "已跳过"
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

	case "create_ticket":
		if status == "failed" {
			return "创建服务工单", "创建失败"
		}

		ticketNumber := extractTicketNumber(step)
		if ticketNumber != "" {
			return "创建服务工单", fmt.Sprintf("工单编号: %s", ticketNumber)
		}
		return "创建服务工单", "已创建工单"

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

	// Check for results array
	if results, ok := step.Data["results"].([]interface{}); ok {
		return len(results)
	}

	// Check for result_count field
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

func extractTicketNumber(step model.ReasoningStep) string {
	if step.Data == nil {
		return ""
	}

	if ticketNum, ok := step.Data["ticket_number"].(string); ok {
		return ticketNum
	}

	// Fallback: extract from content
	if strings.Contains(step.Content, "工单") {
		// Simple extraction, can be improved
		return ""
	}

	return ""
}
