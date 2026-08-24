package messaging

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestRedis 创建测试专用的 Redis 客户端。
// 默认使用本机 Redis 的 15 号数据库，也可通过 REDIS_TEST_ADDR 指定地址。
func setupTestRedis(t *testing.T) *redis.Client {
	t.Helper()
	addr := os.Getenv("REDIS_TEST_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	client := redis.NewClient(&redis.Options{Addr: addr, DB: 15})
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("Redis 测试环境不可用（%s）：%v", addr, err)
	}

	require.NoError(t, client.Del(ctx, aiReplyStream).Err())
	_ = client.XGroupDestroy(ctx, aiReplyStream, aiWorkerGroup).Err()

	t.Cleanup(func() {
		_ = client.Del(context.Background(), aiReplyStream).Err()
		_ = client.XGroupDestroy(context.Background(), aiReplyStream, aiWorkerGroup).Err()
		_ = client.Close()
	})

	return client
}

// waitPendingCount 等待消费者组的 Pending 数量达到预期值，避免依赖固定休眠时间。
func waitPendingCount(t *testing.T, client *redis.Client, expected int64) {
	t.Helper()
	require.Eventually(t, func() bool {
		pending, err := client.XPending(context.Background(), aiReplyStream, aiWorkerGroup).Result()
		return err == nil && pending.Count == expected
	}, 3*time.Second, 20*time.Millisecond, "Pending 数量未变为 %d", expected)
}

// stopConsumer 取消消费者并等待其协程退出，避免测试清理队列时产生竞争。
func stopConsumer(t *testing.T, cancel context.CancelFunc, stopped <-chan struct{}) {
	t.Helper()
	cancel()
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Error("消费者未及时退出")
	}
}

// TestEnqueueAndConsume 测试任务提交、消费和确认的基本流程。
func TestEnqueueAndConsume(t *testing.T) {
	redisClient := setupTestRedis(t)
	client := NewClient(redisClient)
	ctx := context.Background()

	task := AIReplyTask{
		TaskID:         "task-1",
		ConversationID: "conv-1",
		MessageID:      "msg-1",
		RetryCount:     "0",
	}
	require.NoError(t, client.EnqueueAIReply(ctx, task))

	consumeCtx, cancelConsume := context.WithCancel(ctx)
	consumerStopped := make(chan struct{})
	defer stopConsumer(t, cancelConsume, consumerStopped)
	received := make(chan AIReplyTask, 1)
	go func() {
		defer close(consumerStopped)
		err := client.ConsumeAIReplies(consumeCtx, "test-consumer", func(_ context.Context, task AIReplyTask) error {
			received <- task
			return nil
		})
		if err != nil && err != context.Canceled {
			t.Logf("消费者退出：%v", err)
		}
	}()

	select {
	case receivedTask := <-received:
		assert.Equal(t, task.TaskID, receivedTask.TaskID)
		assert.Equal(t, task.ConversationID, receivedTask.ConversationID)
		assert.Equal(t, task.MessageID, receivedTask.MessageID)
	case <-time.After(3 * time.Second):
		t.Fatal("超时未收到任务")
	}

	waitPendingCount(t, redisClient, 0)
}

// TestHandlerFailureKeepsPending 测试处理失败时任务保留在 Pending。
func TestHandlerFailureKeepsPending(t *testing.T) {
	redisClient := setupTestRedis(t)
	client := NewClient(redisClient)
	ctx := context.Background()

	task := AIReplyTask{
		TaskID:         "task-fail",
		ConversationID: "conv-fail",
		MessageID:      "msg-fail",
		RetryCount:     "0",
	}
	require.NoError(t, client.EnqueueAIReply(ctx, task))

	consumeCtx, cancelConsume := context.WithCancel(ctx)
	consumerStopped := make(chan struct{})
	defer stopConsumer(t, cancelConsume, consumerStopped)
	processed := make(chan struct{})
	go func() {
		defer close(consumerStopped)
		err := client.ConsumeAIReplies(consumeCtx, "test-consumer", func(_ context.Context, _ AIReplyTask) error {
			close(processed)
			return assert.AnError
		})
		if err != nil && err != context.Canceled {
			t.Logf("消费者退出：%v", err)
		}
	}()

	select {
	case <-processed:
	case <-time.After(3 * time.Second):
		t.Fatal("超时未处理任务")
	}

	waitPendingCount(t, redisClient, 1)
}

// TestHandlerSuccessAcksTask 测试处理成功时任务被确认。
func TestHandlerSuccessAcksTask(t *testing.T) {
	redisClient := setupTestRedis(t)
	client := NewClient(redisClient)
	ctx := context.Background()

	task := AIReplyTask{
		TaskID:         "task-success",
		ConversationID: "conv-success",
		MessageID:      "msg-success",
		RetryCount:     "0",
	}
	require.NoError(t, client.EnqueueAIReply(ctx, task))

	consumeCtx, cancelConsume := context.WithCancel(ctx)
	consumerStopped := make(chan struct{})
	defer stopConsumer(t, cancelConsume, consumerStopped)
	processed := make(chan struct{})
	go func() {
		defer close(consumerStopped)
		err := client.ConsumeAIReplies(consumeCtx, "test-consumer", func(_ context.Context, _ AIReplyTask) error {
			close(processed)
			return nil
		})
		if err != nil && err != context.Canceled {
			t.Logf("消费者退出：%v", err)
		}
	}()

	select {
	case <-processed:
	case <-time.After(3 * time.Second):
		t.Fatal("超时未处理任务")
	}

	waitPendingCount(t, redisClient, 0)
}

// TestPendingReclaim 测试超时任务被其他消费者回收、处理并确认。
func TestPendingReclaim(t *testing.T) {
	redisClient := setupTestRedis(t)
	client := NewClient(redisClient)
	client.pendingMinIdle = 100 * time.Millisecond
	ctx := context.Background()

	task := AIReplyTask{
		TaskID:         "task-reclaim",
		ConversationID: "conv-reclaim",
		MessageID:      "msg-reclaim",
		RetryCount:     "0",
	}
	require.NoError(t, client.EnqueueAIReply(ctx, task))

	firstCtx, cancelFirst := context.WithCancel(ctx)
	firstReceived := make(chan struct{})
	firstStopped := make(chan struct{})
	defer stopConsumer(t, cancelFirst, firstStopped)
	go func() {
		defer close(firstStopped)
		_ = client.ConsumeAIReplies(firstCtx, "consumer-1", func(handlerCtx context.Context, _ AIReplyTask) error {
			close(firstReceived)
			<-handlerCtx.Done()
			return handlerCtx.Err()
		})
	}()

	select {
	case <-firstReceived:
	case <-time.After(3 * time.Second):
		t.Fatal("第一个消费者未收到任务")
	}
	stopConsumer(t, cancelFirst, firstStopped)
	waitPendingCount(t, redisClient, 1)
	time.Sleep(client.pendingMinIdle + 50*time.Millisecond)

	secondCtx, cancelSecond := context.WithCancel(ctx)
	secondStopped := make(chan struct{})
	defer stopConsumer(t, cancelSecond, secondStopped)
	reclaimed := make(chan AIReplyTask, 1)
	go func() {
		defer close(secondStopped)
		_ = client.ConsumeAIReplies(secondCtx, "consumer-2", func(_ context.Context, task AIReplyTask) error {
			reclaimed <- task
			return nil
		})
	}()

	select {
	case reclaimedTask := <-reclaimed:
		assert.Equal(t, task.TaskID, reclaimedTask.TaskID)
	case <-time.After(3 * time.Second):
		t.Fatal("第二个消费者未回收任务")
	}
	waitPendingCount(t, redisClient, 0)
}

// TestPendingReclaimScansAllBatches 验证回收游标可以扫描超过单批上限的任务。
func TestPendingReclaimScansAllBatches(t *testing.T) {
	redisClient := setupTestRedis(t)
	client := NewClient(redisClient)
	client.pendingMinIdle = time.Hour
	ctx := context.Background()
	const taskCount = pendingClaimCount*2 + 5

	for i := 0; i < taskCount; i++ {
		require.NoError(t, client.EnqueueAIReply(ctx, AIReplyTask{
			TaskID:         fmt.Sprintf("task-batch-%d", i),
			ConversationID: "conv-batch",
			MessageID:      fmt.Sprintf("msg-batch-%d", i),
			RetryCount:     "0",
		}))
	}

	seedCtx, cancelSeed := context.WithCancel(ctx)
	seedStopped := make(chan struct{})
	defer stopConsumer(t, cancelSeed, seedStopped)
	var seeded atomic.Int32
	go func() {
		defer close(seedStopped)
		_ = client.ConsumeAIReplies(seedCtx, "consumer-seed", func(_ context.Context, _ AIReplyTask) error {
			if seeded.Add(1) == taskCount {
				cancelSeed()
			}
			return assert.AnError
		})
	}()

	select {
	case <-seedStopped:
	case <-time.After(5 * time.Second):
		cancelSeed()
		t.Fatal("未能建立完整的 Pending 测试数据")
	}
	waitPendingCount(t, redisClient, taskCount)
	client.pendingMinIdle = 50 * time.Millisecond
	time.Sleep(client.pendingMinIdle + 50*time.Millisecond)

	reclaimCtx, cancelReclaim := context.WithCancel(ctx)
	reclaimStopped := make(chan struct{})
	defer stopConsumer(t, cancelReclaim, reclaimStopped)
	processed := make(chan struct{}, taskCount)
	go func() {
		defer close(reclaimStopped)
		_ = client.ConsumeAIReplies(reclaimCtx, "consumer-reclaim", func(_ context.Context, _ AIReplyTask) error {
			processed <- struct{}{}
			return nil
		})
	}()

	for i := 0; i < taskCount; i++ {
		select {
		case <-processed:
		case <-time.After(5 * time.Second):
			t.Fatalf("只回收了 %d/%d 个任务", i, taskCount)
		}
	}
	waitPendingCount(t, redisClient, 0)
}

// TestNoGroupRecovery 测试消费者组被删除后能够自动重建并继续消费。
func TestNoGroupRecovery(t *testing.T) {
	redisClient := setupTestRedis(t)
	client := NewClient(redisClient)
	ctx := context.Background()
	consumeCtx, cancelConsume := context.WithCancel(ctx)
	consumerStopped := make(chan struct{})
	defer stopConsumer(t, cancelConsume, consumerStopped)
	received := make(chan AIReplyTask, 2)

	go func() {
		defer close(consumerStopped)
		_ = client.ConsumeAIReplies(consumeCtx, "test-consumer", func(_ context.Context, task AIReplyTask) error {
			received <- task
			return nil
		})
	}()

	first := AIReplyTask{TaskID: "task-before-delete", ConversationID: "conv-1", MessageID: "msg-1", RetryCount: "0"}
	require.NoError(t, client.EnqueueAIReply(ctx, first))
	select {
	case task := <-received:
		require.Equal(t, first.TaskID, task.TaskID)
	case <-time.After(3 * time.Second):
		t.Fatal("删除消费者组前未收到任务")
	}
	waitPendingCount(t, redisClient, 0)

	require.NoError(t, redisClient.XGroupDestroy(ctx, aiReplyStream, aiWorkerGroup).Err())
	second := AIReplyTask{TaskID: "task-after-delete", ConversationID: "conv-2", MessageID: "msg-2", RetryCount: "0"}
	require.NoError(t, client.EnqueueAIReply(ctx, second))

	deadline := time.After(5 * time.Second)
	for {
		select {
		case task := <-received:
			// 消费者组从头重建后可能重新投递第一条任务；
			// 业务层依靠幂等校验处理重复投递，此处继续等待新任务。
			if task.TaskID == second.TaskID {
				return
			}
			assert.Equal(t, first.TaskID, task.TaskID)
		case <-deadline:
			t.Fatal("消费者组重建后未收到新任务")
		}
	}
}
