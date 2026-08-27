package messaging

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chatio-hub/backend/internal/model"
)

// waitSubscriberCount 等待 Redis 确认指定数量的订阅者已经建立连接。
func waitSubscriberCount(t *testing.T, client *redis.Client, expected int64) {
	t.Helper()
	require.Eventually(t, func() bool {
		counts, err := client.PubSubNumSub(context.Background(), messageChannel).Result()
		return err == nil && counts[messageChannel] >= expected
	}, 3*time.Second, 20*time.Millisecond, "订阅者数量未达到 %d", expected)
}

// TestPublishAndSubscribeMessages 测试消息发布和订阅。
func TestPublishAndSubscribeMessages(t *testing.T) {
	redisClient := setupTestRedis(t)
	client := NewClient(redisClient)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	received := make(chan MessageEvent, 1)
	go func() {
		err := client.SubscribeMessages(ctx, func(event MessageEvent) {
			received <- event
		})
		if err != nil && err != context.Canceled && err != context.DeadlineExceeded {
			t.Logf("订阅者退出：%v", err)
		}
	}()
	waitSubscriberCount(t, redisClient, 1)

	message := &model.Message{
		ID:             "msg-1",
		ConversationID: "conv-1",
		Content:        "测试消息",
		SenderType:     "assistant",
		CreatedAt:      time.Now(),
		ReasoningTrace: &model.ReasoningTrace{
			Steps: []model.ReasoningStep{{
				Type:      "retrieval",
				Timestamp: time.Now(),
				Title:     "知识检索",
				Content:   "检索到 3 条相关文档",
			}},
			TotalTime: 1500,
		},
	}
	require.NoError(t, client.PublishMessage(ctx, message))

	select {
	case event := <-received:
		assert.Equal(t, message.ID, event.MessageID)
		assert.Equal(t, message.ConversationID, event.ConversationID)
		assert.Equal(t, message.Content, event.Content)
		assert.Equal(t, message.SenderType, event.SenderType)
		require.NotNil(t, event.ReasoningTrace)
		require.Len(t, event.ReasoningTrace.Steps, 1)
		assert.Equal(t, "retrieval", event.ReasoningTrace.Steps[0].Type)
	case <-time.After(3 * time.Second):
		t.Fatal("超时未收到消息")
	}
}

// TestMessageEventJSONFormat 测试消息事件的 JSON 格式兼容性。
func TestMessageEventJSONFormat(t *testing.T) {
	event := MessageEvent{
		ConversationID: "conv-123",
		MessageID:      "msg-456",
		Content:        "你好",
		SenderType:     "assistant",
		CreatedAt:      "2024-01-01T12:00:00Z",
		ReasoningTrace: &model.ReasoningTrace{
			Steps: []model.ReasoningStep{{
				Type:      "thinking",
				Timestamp: time.Now(),
				Title:     "分析问题",
				Content:   "理解用户意图",
			}},
			TotalTime: 2000,
		},
	}

	data, err := json.Marshal(event)
	require.NoError(t, err)

	var raw map[string]interface{}
	require.NoError(t, json.Unmarshal(data, &raw))
	assert.Equal(t, "conv-123", raw["conversation_id"])
	assert.Equal(t, "msg-456", raw["message_id"])
	assert.Equal(t, "你好", raw["content"])
	assert.Equal(t, "assistant", raw["sender_type"])
	assert.Equal(t, "2024-01-01T12:00:00Z", raw["created_at"])

	trace, ok := raw["reasoning_trace"].(map[string]interface{})
	require.True(t, ok, "reasoning_trace 应为对象")
	steps, ok := trace["steps"].([]interface{})
	require.True(t, ok, "steps 应为数组")
	require.Len(t, steps, 1)
	step, ok := steps[0].(map[string]interface{})
	require.True(t, ok, "step 应为对象")
	assert.Equal(t, "thinking", step["type"])
	assert.Equal(t, "分析问题", step["title"])

	var decoded MessageEvent
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, event.MessageID, decoded.MessageID)
	assert.Equal(t, event.Content, decoded.Content)
}

func TestStreamDeltaEventJSONFormat(t *testing.T) {
	event := MessageEvent{
		Type:           MessageEventDelta,
		ConversationID: "conv-stream",
		StreamID:       "task-1",
		Sequence:       3,
		Delta:          "部分回答",
	}

	data, err := json.Marshal(event)
	require.NoError(t, err)

	var decoded MessageEvent
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, MessageEventDelta, decoded.Type)
	assert.Equal(t, "conv-stream", decoded.ConversationID)
	assert.Equal(t, "task-1", decoded.StreamID)
	assert.Equal(t, 3, decoded.Sequence)
	assert.Equal(t, "部分回答", decoded.Delta)
	assert.Empty(t, decoded.ReasoningTrace)
}

// TestPublishMessageWithoutTrace 测试发布不含执行轨迹的消息。
func TestPublishMessageWithoutTrace(t *testing.T) {
	redisClient := setupTestRedis(t)
	client := NewClient(redisClient)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	received := make(chan MessageEvent, 1)
	go func() {
		_ = client.SubscribeMessages(ctx, func(event MessageEvent) {
			received <- event
		})
	}()
	waitSubscriberCount(t, redisClient, 1)

	message := &model.Message{
		ID:             "msg-no-trace",
		ConversationID: "conv-no-trace",
		Content:        "普通消息",
		SenderType:     "user",
		CreatedAt:      time.Now(),
	}
	require.NoError(t, client.PublishMessage(ctx, message))

	select {
	case event := <-received:
		assert.Equal(t, message.ID, event.MessageID)
		assert.Equal(t, message.Content, event.Content)
		assert.Nil(t, event.ReasoningTrace)
	case <-time.After(3 * time.Second):
		t.Fatal("超时未收到消息")
	}
}

// TestMultipleSubscribers 测试多个订阅者都能收到同一条消息。
func TestMultipleSubscribers(t *testing.T) {
	redisClient := setupTestRedis(t)
	client := NewClient(redisClient)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	received1 := make(chan MessageEvent, 1)
	received2 := make(chan MessageEvent, 1)
	go func() {
		_ = client.SubscribeMessages(ctx, func(event MessageEvent) {
			received1 <- event
		})
	}()
	go func() {
		_ = client.SubscribeMessages(ctx, func(event MessageEvent) {
			received2 <- event
		})
	}()
	waitSubscriberCount(t, redisClient, 2)

	message := &model.Message{
		ID:             "msg-broadcast",
		ConversationID: "conv-broadcast",
		Content:        "广播消息",
		SenderType:     "assistant",
		CreatedAt:      time.Now(),
	}
	require.NoError(t, client.PublishMessage(ctx, message))

	timeout := time.After(3 * time.Second)
	for i := 0; i < 2; i++ {
		select {
		case event := <-received1:
			assert.Equal(t, message.ID, event.MessageID)
		case event := <-received2:
			assert.Equal(t, message.ID, event.MessageID)
		case <-timeout:
			t.Fatalf("超时：只收到 %d/2 条消息", i)
		}
	}
}
