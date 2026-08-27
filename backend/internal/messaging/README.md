# Messaging 包

统一封装 Redis Stream 和 Pub/Sub 的消息基础设施。

## 架构

```
Service 层 → Messaging Client → Redis
Realtime 层 → Messaging Client → Redis
```

Messaging 包提供两个抽象：

1. **AI 任务队列**（Redis Stream）
   - `EnqueueAIReply()` - 提交 AI 回复任务
   - `ConsumeAIReplies()` - 消费任务，自动处理 Pending 回收和 ACK

2. **消息事件总线**（Redis Pub/Sub）
   - `PublishMessage()` - 发布普通完整消息事件
   - `PublishStreamStarted/Delta/Reset/Failed()` - 发布临时流式事件
   - `PublishMessageCompleted()` - 用持久化消息结束一次流式回答
   - `SubscribeMessages()` - 订阅消息事件

## 测试

### 前置条件

测试需要 Redis 运行在 `localhost:6379`。

**启动 Redis（Docker）：**
```bash
docker run -d --name redis-test -p 6379:6379 redis:7-alpine
```

**或使用项目 Docker Compose：**
```bash
cd ../../../
docker-compose up -d redis
```

### 运行测试

```bash
# 完整测试套件
go test ./internal/messaging -v

# 运行特定测试
go test ./internal/messaging -run TestHandlerSuccess -v

# 查看覆盖率
go test ./internal/messaging -cover
```

Redis 不可用时，依赖 Redis 的集成测试会标记为 `SKIP`，而不是失败。
验收时应使用 `-v -count=1` 查看每个用例的 `PASS/SKIP` 状态，不能仅根据包级别的 `ok` 判断集成测试已经执行。

### 测试覆盖

- ✅ 任务提交和消费基本流程
- ✅ Handler 成功时任务被 ACK
- ✅ Handler 失败时任务保留 Pending
- ✅ Pending 任务由其他消费者回收、处理并 ACK
- ✅ 使用 XAUTOCLAIM 游标跨多批回收 Pending 任务
- ✅ NOGROUP 错误后自动重建 Consumer Group
- ✅ 消息发布和订阅
- ✅ MessageEvent JSON 格式兼容性
- ✅ 多订阅者广播

### Pending 回收测试

生产环境的 Pending 超时为 120 秒。测试在同一个包内把测试客户端的超时缩短到毫秒级，
真实执行“进入 Pending → 超时 → 第二个消费者回收 → Handler 成功 → ACK”的完整路径，
不会改变生产环境默认值。另一个用例会创建超过单批上限的任务，验证 XAUTOCLAIM 游标能够扫描全部批次。

## 配置

### AI 任务队列

```go
const (
    aiReplyStream     = "ai.reply.requested"
    aiWorkerGroup     = "ai-workers"
    defaultPendingMinIdle = 120 * time.Second // Pending 默认超时时间
    pendingClaimCount     = 10                // 每次回收的任务数
)
```

### 消息事件

```go
const (
    messageChannel = "chatio.message.push"
)
```

## Redis 数据结构

### Stream: `ai.reply.requested`

任务字段：
- `task_id` - 任务唯一标识
- `conversation_id` - 会话 ID
- `message_id` - 消息 ID
- `retry_count` - 重试次数

Consumer Group: `ai-workers`

### Pub/Sub: `chatio.message.push`

消息格式：
```json
{
  "conversation_id": "conv-123",
  "message_id": "msg-456",
  "content": "回复内容",
  "sender_type": "assistant",
  "created_at": "2024-01-01T12:00:00Z",
  "reasoning_trace": {
    "steps": [...],
    "total_time": 1500
  }
}
```

## 故障恢复

### Worker 崩溃

1. 任务留在 Pending 状态
2. 新 Worker 启动后，每次轮询时调用 `reclaimPending()`
3. 使用 XAUTOCLAIM 扫描超时任务（120s+）
4. 回收的任务重新进入 Handler 处理
5. 成功后 ACK

### Consumer Group 被删除

1. XREADGROUP 返回 NOGROUP 错误
2. 自动调用 XGROUP CREATE 重建
3. 继续正常消费

### ACK 失败

- 不影响任务处理结果
- 任务会被重复投递
- 幂等性由 Service 层保证（`AssistantReplyExists` 检查）
