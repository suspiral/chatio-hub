package messaging

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// Redis Stream 配置
	aiReplyStream = "ai.reply.requested"
	aiWorkerGroup = "ai-workers"

	// 任务处理配置
	readBlockTime         = 2 * time.Second   // 每次阻塞读取的超时时间
	readCount             = 1                 // 每次读取的任务数量
	defaultPendingMinIdle = 120 * time.Second // Pending 任务的默认最小空闲时间
	pendingClaimCount     = 10                // 每次回收的 Pending 任务数量
	streamMaxLen          = 10000             // Stream 最大长度（近似裁剪）
)

// AIReplyHandler 是 AI 任务处理函数
// 返回 nil 表示成功，任务会被 ACK
// 返回 error 表示失败，任务保留在 Pending，等待后续重试或回收
type AIReplyHandler func(context.Context, AIReplyTask) error

// EnqueueAIReply 提交一个 AI 回复任务到队列
// 任务会被持久化到 Redis Stream，由 Worker 异步处理
// Stream 只保存任务元数据（ID、会话ID、消息ID），完整数据存储在 PostgreSQL 中
// 这样设计的好处：
// 1. 任务重试时总是读取最新的数据库状态
// 2. Stream 占用的内存小，可以保留更多历史任务用于监控
// 3. 避免 Redis 和数据库的数据不一致问题
func (c *Client) EnqueueAIReply(ctx context.Context, task AIReplyTask) error {
	_, err := c.redis.XAdd(ctx, &redis.XAddArgs{
		Stream: aiReplyStream,
		MaxLen: streamMaxLen,
		Approx: true, // 允许 Redis 在方便时裁剪，而非严格在每次插入时裁剪
		Values: map[string]any{
			"task_id":         task.TaskID,
			"conversation_id": task.ConversationID,
			"message_id":      task.MessageID,
			"retry_count":     task.RetryCount,
			"created_at":      time.Now().UTC().Format(time.RFC3339),
		},
	}).Result()
	return err
}

// ConsumeAIReplies 启动 AI 任务消费循环
// consumer 参数是消费者标识，用于区分不同的 Worker 实例
// handler 是任务处理函数，返回 nil 时任务会被 ACK，返回 error 时任务保留在 Pending
//
// 该方法会：
// 1. 自动创建或确认 Consumer Group 存在
// 2. 优先回收超时的 Pending 任务（处理 Worker 崩溃或重启的情况）
// 3. 阻塞读取新任务
// 4. 调用 handler 处理任务
// 5. 根据 handler 返回值决定是否 ACK
// 6. 响应 Context 取消信号，优雅退出
//
// 幂等性保证：
// 任务可能被重复投递（网络异常、Worker 重启等），幂等性由业务层保证：
// - WorkerService 在处理前检查 AssistantReplyExists
// - 数据库的唯一约束防止重复插入
// - 因此重复投递是安全的，不会产生重复回复
func (c *Client) ConsumeAIReplies(ctx context.Context, consumer string, handler AIReplyHandler) error {
	// 确保 Consumer Group 存在
	if err := c.ensureGroup(ctx); err != nil {
		return err
	}

	slog.Info("ai worker 队列就绪",
		"stream", aiReplyStream,
		"group", aiWorkerGroup,
		"consumer", consumer,
	)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// 优先回收超时的 Pending 任务
		// 这是处理 Worker 崩溃的恢复机制
		if err := c.reclaimPending(ctx, consumer, handler); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			slog.Error("回收 pending 任务失败", "err", err)
			// 继续执行，不因回收失败而中断消费
		}

		// 阻塞读取新任务
		deliveries, err := c.readTasks(ctx, consumer)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err == context.Canceled || err == context.DeadlineExceeded {
				return err
			}
			// NOGROUP 错误：Consumer Group 被删除，重新创建
			if isNoGroupError(err) {
				slog.Warn("consumer group 不存在，重新创建", "err", err)
				if err := c.ensureGroup(ctx); err != nil {
					return fmt.Errorf("重新创建 consumer group 失败: %w", err)
				}
				continue
			}
			// redis.Nil 表示没有新消息，继续等待
			if err == redis.Nil {
				continue
			}
			slog.Error("读取任务失败", "err", err)
			time.Sleep(time.Second) // 避免错误时忙等
			continue
		}

		// 处理读取到的任务
		c.processDeliveries(ctx, deliveries, handler)
	}
}

// ensureGroup 确保 Consumer Group 存在
// 如果 Group 已存在（BUSYGROUP 错误），则忽略错误
func (c *Client) ensureGroup(ctx context.Context) error {
	err := c.redis.XGroupCreateMkStream(ctx, aiReplyStream, aiWorkerGroup, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return fmt.Errorf("创建 consumer group 失败: %w", err)
	}
	return nil
}

// readTasks 从 Stream 读取任务
// 阻塞等待新任务，直到有消息到达或超时
func (c *Client) readTasks(ctx context.Context, consumer string) ([]delivery, error) {
	streams, err := c.redis.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    aiWorkerGroup,
		Consumer: consumer,
		Streams:  []string{aiReplyStream, ">"},
		Count:    readCount,
		Block:    readBlockTime,
	}).Result()

	if err != nil {
		return nil, err
	}

	var deliveries []delivery
	for _, stream := range streams {
		for _, msg := range stream.Messages {
			deliveries = append(deliveries, delivery{
				id:   msg.ID,
				task: taskFromMessage(msg),
			})
		}
	}

	return deliveries, nil
}

// reclaimPending 回收并处理超时的 Pending 任务
// 当 Worker 崩溃或重启时，正在处理的任务会留在 Pending 状态
// 该方法使用 XAUTOCLAIM 的游标机制分批扫描所有超时任务
// 直到扫描完整个 Pending 列表为止
func (c *Client) reclaimPending(ctx context.Context, consumer string, handler AIReplyHandler) error {
	cursor := "0-0" // 从头开始扫描

	for {
		// 尝试回收一批 Pending 任务
		claimed, nextCursor, err := c.redis.XAutoClaim(ctx, &redis.XAutoClaimArgs{
			Stream:   aiReplyStream,
			Group:    aiWorkerGroup,
			Consumer: consumer,
			MinIdle:  c.pendingMinIdle,
			Start:    cursor,
			Count:    pendingClaimCount,
		}).Result()

		if err != nil && err != redis.Nil {
			return err
		}

		// 处理回收到的任务
		if len(claimed) > 0 {
			slog.Info("回收了超时的 pending 任务",
				"consumer", consumer,
				"count", len(claimed),
			)

			// 转换为 delivery 并处理
			var deliveries []delivery
			for _, msg := range claimed {
				deliveries = append(deliveries, delivery{
					id:   msg.ID,
					task: taskFromMessage(msg),
				})
			}

			// 处理回收的任务
			c.processDeliveries(ctx, deliveries, handler)
		}

		// 检查是否扫描完毕
		// nextCursor 为 "0-0" 表示已回到起点，扫描完成
		if nextCursor == "0-0" {
			return nil
		}

		// 继续下一批
		cursor = nextCursor
	}
}

// processDeliveries 处理一批任务投递
// 该方法是新任务和 Pending 任务的统一处理入口
func (c *Client) processDeliveries(ctx context.Context, deliveries []delivery, handler AIReplyHandler) {
	for _, d := range deliveries {
		if err := handler(ctx, d.task); err != nil {
			// Handler 失败，任务保留在 Pending，等待超时后被回收
			slog.Error("处理任务失败",
				"task_id", d.task.TaskID,
				"message_id", d.task.MessageID,
				"err", err,
			)
			continue
		}

		// Handler 成功，ACK 任务
		if err := c.ackTask(ctx, d.id); err != nil {
			// ACK 失败不影响任务处理结果，只会导致任务被重复投递
			// 幂等性由业务层保证，重复投递是安全的
			slog.Error("ack 任务失败",
				"task_id", d.task.TaskID,
				"message_id", d.task.MessageID,
				"delivery_id", d.id,
				"err", err,
			)
		}
	}
}

// ackTask 确认任务完成
func (c *Client) ackTask(ctx context.Context, messageID string) error {
	return c.redis.XAck(ctx, aiReplyStream, aiWorkerGroup, messageID).Err()
}

// taskFromMessage 从 Redis Stream 消息中提取任务数据
func taskFromMessage(msg redis.XMessage) AIReplyTask {
	return AIReplyTask{
		TaskID:         valueAsString(msg.Values["task_id"]),
		ConversationID: valueAsString(msg.Values["conversation_id"]),
		MessageID:      valueAsString(msg.Values["message_id"]),
		RetryCount:     valueAsString(msg.Values["retry_count"]),
	}
}

// valueAsString 将 Redis 返回的值转换为字符串
func valueAsString(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

// isNoGroupError 检查是否是 NOGROUP 错误
func isNoGroupError(err error) bool {
	if err == nil {
		return false
	}
	return err.Error() == "NOGROUP No such key 'ai.reply.requested' or consumer group 'ai-workers' in XREADGROUP with GROUP option"
}
