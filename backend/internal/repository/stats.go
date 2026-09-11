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
	start, end, err := dashboardWindow(now, days)
	if err != nil {
		return nil, err
	}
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
	trend, err := r.getDailyTrend(ctx, days, start, end)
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
	succeeded, failed, err := r.getReplyStats(ctx, start, end)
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
func (r *Repository) getDailyTrend(ctx context.Context, days int, startDate, endDate time.Time) ([]model.DailyTrend, error) {

	// 查询会话数据
	conversationQuery := `
		SELECT
			DATE(created_at AT TIME ZONE 'Asia/Shanghai') AS date,
			COUNT(*) AS count
		FROM conversations
		WHERE created_at >= $1 AND created_at < $2 AND deleted_at IS NULL
		GROUP BY DATE(created_at AT TIME ZONE 'Asia/Shanghai')
	`
	conversationRows, err := r.db.Query(ctx, conversationQuery, startDate, endDate)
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
	if err := conversationRows.Err(); err != nil {
		return nil, fmt.Errorf("读取会话趋势失败: %w", err)
	}

	// 查询访客消息数据
	messageQuery := `
		SELECT
			DATE(created_at AT TIME ZONE 'Asia/Shanghai') AS date,
			COUNT(*) AS count
		FROM messages
		WHERE sender_type = 'visitor' AND created_at >= $1 AND created_at < $2 AND deleted_at IS NULL
		GROUP BY DATE(created_at AT TIME ZONE 'Asia/Shanghai')
	`
	messageRows, err := r.db.Query(ctx, messageQuery, startDate, endDate)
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
	if err := messageRows.Err(); err != nil {
		return nil, fmt.Errorf("读取消息趋势失败: %w", err)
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
func (r *Repository) getReplyStats(ctx context.Context, startDate, endDate time.Time) (succeeded int, failed int, err error) {
	query := `
		SELECT status, COUNT(*) AS count
		FROM messages
		WHERE sender_type = 'assistant' AND created_at >= $1 AND created_at < $2 AND deleted_at IS NULL
		GROUP BY status
	`
	rows, err := r.db.Query(ctx, query, startDate, endDate)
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

	return succeeded, failed, rows.Err()
}

// getPendingHandoffs 获取待接管会话（前 3 个）
func (r *Repository) getPendingHandoffs(ctx context.Context) ([]model.PendingHandoff, error) {
	query := `
		SELECT id, title, COALESCE(handoff_reason, '') AS preview,
			GREATEST(0, EXTRACT(EPOCH FROM (NOW() - handoff_requested_at)) / 60)::double precision AS waiting_minutes
		FROM conversations
		WHERE status = $1 AND handoff_requested_at IS NOT NULL AND deleted_at IS NULL
		ORDER BY handoff_requested_at ASC, id ASC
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

	return pending, rows.Err()
}

// getKnowledgeStats 获取知识库状态统计
func (r *Repository) getKnowledgeStats(ctx context.Context) (*model.KnowledgeStats, error) {
	query := `
		SELECT status, COUNT(*) AS count
		FROM documents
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

	return stats, rows.Err()
}

// dashboardWindow 按北京时间自然日取起点，所有区间统计共享同一截止时刻。
// 使用固定 UTC+8，不依赖容器是否安装系统时区数据库。
func dashboardWindow(now time.Time, days int) (time.Time, time.Time, error) {
	if days != 7 && days != 30 {
		return time.Time{}, time.Time{}, fmt.Errorf("统计范围只能为 7 或 30 天")
	}
	end := now.In(time.FixedZone("Asia/Shanghai", 8*3600))
	start := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, end.Location()).AddDate(0, 0, 1-days)
	return start, end, nil
}
