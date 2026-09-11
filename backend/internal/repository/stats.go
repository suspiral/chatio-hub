package repository

import (
	"context"
	"fmt"
	"time"

	"chatio-hub/backend/internal/model"
)

// GetDashboardStats 获取仪表盘统计数据
func (r *Repository) GetDashboardStats(ctx context.Context, days int) (*model.DashboardStats, error) {
	now := time.Now()
	stats := &model.DashboardStats{
		GeneratedAt: now.Format(time.RFC3339),
		Timezone:    "Asia/Shanghai",
		Days:        days,
		Summary: model.DashboardSummary{
			FirstTokenMedianMs: nil,
			CompletionMedianMs: nil,
		},
	}

	// 1. 获取每日趋势数据
	trend, err := r.getDailyTrend(ctx, days)
	if err != nil {
		return nil, fmt.Errorf("get daily trend: %w", err)
	}
	stats.Trend = trend

	// 计算汇总数据
	for _, day := range trend {
		stats.Summary.Conversations += day.Conversations
		stats.Summary.VisitorMessages += day.VisitorMessages
	}

	// 2. 获取 AI 回复统计
	succeeded, failed, err := r.getReplyStats(ctx, days)
	if err != nil {
		return nil, fmt.Errorf("get reply stats: %w", err)
	}
	stats.Summary.RepliesSucceeded = succeeded
	stats.Summary.RepliesFailed = failed

	// 3. 获取待接管会话
	pending, err := r.getPendingHandoffs(ctx)
	if err != nil {
		return nil, fmt.Errorf("get pending handoffs: %w", err)
	}
	stats.Pending = pending

	// 4. 获取知识库统计
	knowledge, err := r.getKnowledgeStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("get knowledge stats: %w", err)
	}
	stats.Knowledge = *knowledge

	return stats, nil
}

// getDailyTrend 获取每日会话和消息趋势
func (r *Repository) getDailyTrend(ctx context.Context, days int) ([]model.DailyTrend, error) {
	endDate := time.Now().In(time.FixedZone("CST", 8*3600))
	startDate := endDate.AddDate(0, 0, -days+1)

	// 查询会话数据
	conversationQuery := `
		SELECT
			DATE(created_at AT TIME ZONE 'Asia/Shanghai') AS date,
			COUNT(*) AS count
		FROM conversations
		WHERE created_at >= $1 AND deleted_at IS NULL
		GROUP BY DATE(created_at AT TIME ZONE 'Asia/Shanghai')
	`
	conversationRows, err := r.db.Query(ctx, conversationQuery, startDate)
	if err != nil {
		return nil, fmt.Errorf("query conversations: %w", err)
	}
	defer conversationRows.Close()

	conversationMap := make(map[string]int)
	for conversationRows.Next() {
		var date time.Time
		var count int
		if err := conversationRows.Scan(&date, &count); err != nil {
			return nil, fmt.Errorf("scan conversation row: %w", err)
		}
		conversationMap[date.Format("2006-01-02")] = count
	}

	// 查询访客消息数据
	messageQuery := `
		SELECT
			DATE(created_at AT TIME ZONE 'Asia/Shanghai') AS date,
			COUNT(*) AS count
		FROM messages
		WHERE sender_type = 'visitor' AND created_at >= $1 AND deleted_at IS NULL
		GROUP BY DATE(created_at AT TIME ZONE 'Asia/Shanghai')
	`
	messageRows, err := r.db.Query(ctx, messageQuery, startDate)
	if err != nil {
		return nil, fmt.Errorf("query messages: %w", err)
	}
	defer messageRows.Close()

	messageMap := make(map[string]int)
	for messageRows.Next() {
		var date time.Time
		var count int
		if err := messageRows.Scan(&date, &count); err != nil {
			return nil, fmt.Errorf("scan message row: %w", err)
		}
		messageMap[date.Format("2006-01-02")] = count
	}

	// 生成完整趋势（填充缺失日期为 0）
	trend := make([]model.DailyTrend, days)
	for i := 0; i < days; i++ {
		date := startDate.AddDate(0, 0, i)
		dateStr := date.Format("2006-01-02")
		trend[i] = model.DailyTrend{
			Date:            dateStr,
			Conversations:   conversationMap[dateStr],
			VisitorMessages: messageMap[dateStr],
		}
	}

	return trend, nil
}

// getReplyStats 获取 AI 回复成功/失败统计
func (r *Repository) getReplyStats(ctx context.Context, days int) (succeeded int, failed int, err error) {
	startDate := time.Now().In(time.FixedZone("CST", 8*3600)).AddDate(0, 0, -days+1)
	query := `
		SELECT status, COUNT(*) AS count
		FROM messages
		WHERE sender_type = 'assistant' AND created_at >= $1 AND deleted_at IS NULL
		GROUP BY status
	`
	rows, err := r.db.Query(ctx, query, startDate)
	if err != nil {
		return 0, 0, fmt.Errorf("query reply stats: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return 0, 0, fmt.Errorf("scan reply stats: %w", err)
		}
		if status == model.MessageStatusSent {
			succeeded = count
		} else if status == model.MessageStatusFailed {
			failed = count
		}
	}

	return succeeded, failed, nil
}

// getPendingHandoffs 获取待接管会话（前 3 个）
func (r *Repository) getPendingHandoffs(ctx context.Context) ([]model.PendingHandoff, error) {
	query := `
		SELECT id, title, COALESCE(handoff_reason, '') AS preview,
			EXTRACT(EPOCH FROM (NOW() - handoff_requested_at)) / 60 AS waiting_minutes
		FROM conversations
		WHERE status = $1 AND handoff_requested_at IS NOT NULL AND deleted_at IS NULL
		ORDER BY handoff_requested_at ASC
		LIMIT 3
	`
	rows, err := r.db.Query(ctx, query, model.ConversationStatusNeedsHuman)
	if err != nil {
		return nil, fmt.Errorf("query pending handoffs: %w", err)
	}
	defer rows.Close()

	var pending []model.PendingHandoff
	for rows.Next() {
		var p model.PendingHandoff
		if err := rows.Scan(&p.ID, &p.Title, &p.Preview, &p.WaitingMinutes); err != nil {
			return nil, fmt.Errorf("scan pending handoff: %w", err)
		}
		pending = append(pending, p)
	}

	if pending == nil {
		pending = []model.PendingHandoff{}
	}

	return pending, nil
}

// getKnowledgeStats 获取知识库状态统计
func (r *Repository) getKnowledgeStats(ctx context.Context) (*model.KnowledgeStats, error) {
	query := `
		SELECT status, COUNT(*) AS count
		FROM knowledge_documents
		WHERE deleted_at IS NULL
		GROUP BY status
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query knowledge stats: %w", err)
	}
	defer rows.Close()

	stats := &model.KnowledgeStats{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, fmt.Errorf("scan knowledge stats: %w", err)
		}
		stats.Total += count
		switch status {
		case "indexed":
			stats.Indexed = count
		case "indexing":
			stats.Indexing = count
		case "failed":
			stats.Failed = count
		}
	}

	return stats, nil
}
