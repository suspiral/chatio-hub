# Backend 架构指南

## 📂 目录结构

```
backend/
├── cmd/                    # 可执行程序
│   ├── server/            # HTTP API 服务器
│   ├── worker/            # AI 任务处理器
│   ├── generate-embeddings/  # 向量生成工具
│   ├── import-ark-docs/   # 文档导入工具
│   └── preview-chunks/    # 分块预览工具
│
├── internal/              # 内部业务逻辑
│   ├── agent/            # AI Agent 运行时 🤖
│   ├── ai/               # AI Provider 抽象
│   ├── api/              # HTTP 路由
│   ├── config/           # 配置管理
│   ├── embedding/        # 向量化服务
│   ├── middleware/       # HTTP 中间件
│   ├── model/            # 数据模型
│   ├── queue/            # 消息队列
│   ├── rag/              # RAG 检索
│   ├── repository/       # 数据访问层
│   ├── service/          # 业务逻辑层
│   ├── storage/          # 存储客户端
│   └── websocket/        # WebSocket 管理
│
└── migrations/           # 数据库迁移
```

---

## 🎯 核心架构

### 两个进程

```
┌─────────────────┐         ┌─────────────────┐
│  cmd/server     │         │  cmd/worker     │
│  HTTP API       │         │  AI 处理器       │
│  WebSocket      │         │                 │
└────────┬────────┘         └────────┬────────┘
         │                           │
         ├──► Redis Stream ──────────┤
         │    (任务队列)              │
         │                           │
         ├──◄ Redis Pub/Sub ─────────┤
         │    (事件广播)              │
         │                           │
         └──► PostgreSQL ◄───────────┘
              (数据存储)
```

### 请求流程

```
访客发消息
    ↓
Server: POST /api/widget/messages
    ↓
写入 PostgreSQL (status=pending)
    ↓
发布任务到 Redis Stream
    ↓
Worker: XReadGroup 消费任务
    ↓
调用 AI Agent 生成回复
    ↓
写入 PostgreSQL (assistant 消息)
    ↓
广播到 Redis Pub/Sub
    ↓
Server: 推送到 WebSocket 客户端
    ↓
访客收到回复
```

---

## 📦 模块详解

### 1. **cmd/** - 可执行程序

#### **cmd/server/main.go** - HTTP 服务器

```go
func main() {
    cfg := config.Load()
    
    // 连接数据库和 Redis
    db := storage.NewPostgresPool(ctx, cfg.PostgresDSN)
    redis := storage.NewRedisClient(ctx, cfg.Redis)
    
    // 启动 HTTP 服务器
    router := api.NewRouter(api.RouterConfig{
        Postgres: db,
        Redis:    redis,
    })
    
    server := &http.Server{
        Addr:    ":8080",
        Handler: router,
    }
    
    server.ListenAndServe()
}
```

**职责**：
- ✅ Widget API (访客发送消息)
- ✅ Admin API (管理后台)
- ✅ WebSocket 实时推送
- ✅ 发布任务到队列

---

#### **cmd/worker/main.go** - AI 任务处理器

```go
func main() {
    cfg := config.Load()
    
    db := storage.NewPostgresPool(ctx, cfg.PostgresDSN)
    redis := storage.NewRedisClient(ctx, cfg.Redis)
    
    workerService := service.NewWorkerService(db, redis)
    
    // 消费 Redis Stream 任务
    workerService.Run(ctx, redis, "worker-1")
}
```

**职责**：
- ✅ 从 Redis Stream 消费任务
- ✅ 调用 AI Agent 生成回复
- ✅ 写入数据库
- ✅ 广播完成事件

**为什么独立进程？**
- 🚀 可水平扩展（多个 Worker 并行）
- 🛡️ 故障隔离（崩溃不影响 HTTP）
- ⏱️ 长时间 AI 调用不阻塞请求

---

#### **cmd/generate-embeddings/main.go** - 向量生成工具

```bash
# 为所有文档生成向量
go run cmd/generate-embeddings/main.go
```

**使用场景**：
- 初始化知识库
- 重建向量索引
- 迁移数据

---

#### **cmd/import-ark-docs/main.go** - 文档导入工具

```bash
# 导入火山方舟文档
go run cmd/import-ark-docs/main.go
```

自动完成：
1. 创建文档
2. Markdown 分块
3. 生成向量
4. 存入数据库

---

#### **cmd/preview-chunks/main.go** - 分块预览工具

```bash
# 预览分块效果
go run cmd/preview-chunks/main.go docs/api.md

=== Chunk 1 (tokens: 245) ===
# API 设计规范
...

=== Chunk 2 (tokens: 312) ===
## 认证机制
...
```

**用途**：调试分块算法

---

### 2. **internal/agent/** - AI Agent 运行时 🤖

**核心职责**：管理 AI 对话流程

#### **agent/runtime.go** - Agent 执行引擎

```go
type Runtime struct {
    repos    *repository.Repository
    ai       ai.Provider
    embedder embedding.Embedder
}

func (r *Runtime) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
    // 1. 构建对话上下文
    messages := r.buildContext(ctx, req.ConversationID)
    
    // 2. RAG 检索知识库
    knowledge := r.retrieveKnowledge(ctx, req.VisitorMessage)
    
    // 3. 注入 System Prompt
    systemPrompt := buildSystemPrompt(knowledge)
    
    // 4. 调用 AI
    response := r.ai.Chat(ctx, messages)
    
    // 5. 处理 Tool Calls
    if response.ToolCalls != nil {
        toolResults := r.executeTools(response.ToolCalls)
        // 继续对话...
    }
    
    return &RunResult{
        Reply:          response.Content,
        ReasoningTrace: trace,
    }, nil
}
```

**执行流程**：

```
用户消息
  ↓
构建上下文 (最近 20 条消息)
  ↓
RAG 检索知识库
  ↓
注入 System Prompt
  ↓
调用 AI
  ↓
处理 Tool Calls (如果有)
  ↓
返回回复
```

---

#### **agent/tools.go** - Tool 注册

```go
var toolRegistry = []Tool{
    SearchKnowledgeTool{},    // 搜索知识库
    HandoffToHumanTool{},     // 转人工
}

type Tool interface {
    Schema() ToolSchema
    Execute(ctx context.Context, args map[string]any) (string, error)
}
```

**可用工具**：
- ✅ `search_knowledge` - 搜索知识库
- ✅ `handoff_to_human` - 转人工客服

---

#### **agent/memory/** - 对话记忆

```go
// 提取对话中的关键信息
func ExtractMemory(messages []Message) Memory {
    // - 用户偏好
    // - 已解决问题
    // - 重要事实
}

// 检索相关记忆
func RetrieveMemory(ctx context.Context, conversationID string) []Memory {
    // 返回该会话的历史记忆
}
```

**用途**：长对话上下文压缩

---

### 3. **internal/ai/** - AI Provider 抽象

**核心职责**：统一不同 AI 服务商接口

#### **ai/provider.go** - 统一接口

```go
type Provider interface {
    Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
    SupportTools() bool
}
```

**支持的 Provider**：
- ✅ OpenAI (GPT-4, GPT-3.5)
- ✅ 火山方舟 (豆包系列)
- ✅ 通义千问 (Qwen)

**切换 Provider**：修改配置即可，代码无需改动

```env
AI_PROVIDER=ark
ARK_API_KEY=your-api-key
ARK_MODEL=ep-xxx
```

---

### 4. **internal/api/** - HTTP 路由层

#### **api/router.go** - 路由注册

```go
func NewRouter(cfg RouterConfig) *gin.Engine {
    router := gin.New()
    
    // Widget 路由
    widget := router.Group("/api/widget")
    {
        widget.POST("/conversations", widgetHandler.CreateConversation)
        widget.POST("/messages", widgetHandler.CreateMessage)
        widget.GET("/ws/:conversation_id", websocket.HandleWebSocket(...))
    }
    
    // Admin 路由
    admin := router.Group("/api/admin")
    admin.Use(middleware.AdminToken(cfg.AdminToken))
    {
        admin.GET("/conversations", adminHandler.ListConversations)
        admin.POST("/conversations/:id/messages", adminHandler.SendMessage)
        admin.GET("/ws/:conversation_id", websocket.HandleWebSocket(...))
    }
    
    return router
}
```

---

#### **api/widget_handler.go** - Widget API

```go
// 创建会话
func (h *WidgetHandler) CreateConversation(c *gin.Context) {
    conv := h.service.CreateConversation(ctx, req)
    c.JSON(200, conv)
}

// 发送消息
func (h *WidgetHandler) CreateMessage(c *gin.Context) {
    message := h.service.CreateMessage(ctx, req)
    
    // 发布 AI 任务到 Redis Stream
    h.queue.Enqueue(ctx, AIReplyTask{
        ConversationID: message.ConversationID,
        MessageID:      message.ID,
    })
    
    c.JSON(200, message)
}
```

---

#### **api/admin_handler.go** - Admin API

```go
// 列出所有会话
func (h *AdminHandler) ListConversations(c *gin.Context) {
    conversations := h.service.ListConversations(ctx)
    c.JSON(200, conversations)
}

// Admin 发送消息
func (h *AdminHandler) SendMessage(c *gin.Context) {
    message := h.service.SendMessage(ctx, req)
    
    // 广播消息推送
    PublishMessagePush(ctx, h.redis, message, nil)
    
    c.JSON(200, message)
}
```

---

### 5. **internal/embedding/** - 向量化服务

**核心职责**：将文本转换为向量

#### **embedding/embedder.go** - 统一接口

```go
type Embedder interface {
    Embed(ctx context.Context, text string) ([]float32, error)
    EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
}
```

**支持的服务**：
- ✅ OpenAI (text-embedding-ada-002)
- ✅ Jina AI (jina-embeddings-v2)
- ✅ 阿里云 DashScope

---

### 6. **internal/rag/** - RAG 检索

#### **rag/retriever.go** - 混合检索

```go
func (r *Retriever) Search(ctx context.Context, query string, topK int) []Chunk {
    // 1. 向量检索 (pgvector)
    vectorResults := r.vectorSearch(ctx, query, topK*2)
    
    // 2. 关键词检索 (PostgreSQL FTS)
    keywordResults := r.keywordSearch(ctx, query, topK*2)
    
    // 3. RRF 融合排序
    finalResults := rrfMerge(vectorResults, keywordResults, topK)
    
    return finalResults
}
```

**检索策略**：
- 🎯 向量检索 (语义相似度)
- 🎯 关键词检索 (精确匹配)
- 🎯 RRF 融合排序 (Reciprocal Rank Fusion)

---

#### **rag/chunker.go** - 文档分块

```go
type Chunker interface {
    Chunk(content string) []string
}

// Markdown 分块器
type MarkdownChunker struct {
    maxTokens int  // 默认 512
}

func (c *MarkdownChunker) Chunk(content string) []string {
    // 1. 按标题分段
    // 2. 递归合并小段
    // 3. 拆分超长段
    // 4. 保持上下文重叠
}
```

**分块原则**：
- 按标题结构分段
- 保持语义完整
- 控制 token 数量 (~512)
- 20% 重叠避免丢失上下文

---

### 7. **internal/queue/** - 消息队列

#### **queue/ai_queue.go** - Redis Stream 封装

```go
type AIQueue struct {
    redis *redis.Client
}

// 发布任务
func (q *AIQueue) Enqueue(ctx context.Context, task AIReplyTask) error {
    return q.redis.XAdd(ctx, &redis.XAddArgs{
        Stream: "ai.reply.requested",
        Values: map[string]any{
            "task_id":         task.TaskID,
            "conversation_id": task.ConversationID,
            "message_id":      task.MessageID,
        },
    }).Err()
}

// 认领 pending 任务
func (q *AIQueue) ClaimPending(ctx context.Context, consumer string, minIdle time.Duration, count int64) ([]redis.XMessage, error) {
    return q.redis.XAutoClaim(ctx, &redis.XAutoClaimArgs{
        Stream:   "ai.reply.requested",
        Group:    "ai-workers",
        Consumer: consumer,
        MinIdle:  minIdle,
        Count:    count,
    }).Val()
}
```

---

#### **queue/message_push.go** - Pub/Sub 事件

```go
type MessagePushEvent struct {
    ConversationID string
    MessageID      string
    Content        string
    SenderType     string
    CreatedAt      string
    ReasoningTrace *agent.ReasoningTrace
}

const MessagePushChannel = "message.pushed"
```

---

### 8. **internal/repository/** - 数据访问层

**核心职责**：封装所有数据库操作

#### **repository/repository.go** - 主仓库

```go
type Repository struct {
    db            *pgxpool.Pool
    encryptionKey string
}

// 会话操作
func (r *Repository) CreateConversation(ctx context.Context, req CreateConversationRequest) (*Conversation, error)
func (r *Repository) GetConversation(ctx context.Context, id string) (*Conversation, error)
func (r *Repository) ListConversations(ctx context.Context) ([]Conversation, error)

// 消息操作
func (r *Repository) CreateMessage(ctx context.Context, msg Message) (*Message, error)
func (r *Repository) GetMessage(ctx context.Context, id string) (*Message, error)
func (r *Repository) ListRecentMessages(ctx context.Context, conversationID string, limit int) ([]Message, error)

// 知识库操作
func (r *Repository) CreateDocument(ctx context.Context, doc Document) (*Document, error)
func (r *Repository) CreateChunk(ctx context.Context, chunk Chunk) (*Chunk, error)
func (r *Repository) SearchChunks(ctx context.Context, embedding []float32, limit int) ([]Chunk, error)
```

**原则**：
- ✅ 所有 SQL 都在 repository 层
- ✅ Service 层不直接写 SQL
- ✅ 统一错误处理
- ✅ 敏感数据加密

---

#### **repository/knowledge.go** - 知识库操作

```go
// 向量检索 (pgvector)
func (r *Repository) VectorSearch(ctx context.Context, embedding []float32, limit int) ([]Chunk, error) {
    query := `
        SELECT id, document_id, content, chunk_index
        FROM knowledge_chunks
        ORDER BY embedding <-> $1
        LIMIT $2
    `
    // <-> 是 pgvector 的余弦距离操作符
    rows, err := r.db.Query(ctx, query, pgvector.NewVector(embedding), limit)
    // ...
}

// 关键词检索 (PostgreSQL FTS)
func (r *Repository) KeywordSearch(ctx context.Context, query string, limit int) ([]Chunk, error) {
    sql := `
        SELECT id, document_id, content, chunk_index,
               ts_rank(search_vector, websearch_to_tsquery('english', $1)) as rank
        FROM knowledge_chunks
        WHERE search_vector @@ websearch_to_tsquery('english', $1)
        ORDER BY rank DESC
        LIMIT $2
    `
    rows, err := r.db.Query(ctx, sql, query, limit)
    // ...
}
```

---

### 9. **internal/service/** - 业务逻辑层

**核心职责**：编排业务流程

#### **service/widget_service.go** - Widget 业务

```go
type WidgetService struct {
    repos *repository.Repository
    queue *queue.AIQueue
    redis *redis.Client
}

// 创建消息并触发 AI 回复
func (s *WidgetService) CreateMessage(ctx context.Context, req CreateMessageRequest) (*Message, error) {
    // 1. 写数据库
    tx, _ := s.repos.DB.Begin(ctx)
    message := s.repos.CreateMessage(ctx, tx, Message{
        ConversationID: req.ConversationID,
        SenderType:     "visitor",
        Content:        req.Content,
        Status:         "sent",
    })
    s.repos.UpdateConversationStatus(ctx, tx, req.ConversationID, "pending")
    tx.Commit(ctx)
    
    // 2. 发布任务到 Redis Stream
    s.queue.Enqueue(ctx, queue.AIReplyTask{
        TaskID:         uuid.New().String(),
        ConversationID: req.ConversationID,
        MessageID:      message.ID,
    })
    
    return message, nil
}
```

---

#### **service/worker_service.go** - Worker 业务

```go
type WorkerService struct {
    repos   *repository.Repository
    queue   *queue.AIQueue
    redis   *redis.Client
    runtime *agent.Runtime
}

// 消费队列任务
func (s *WorkerService) Run(ctx context.Context, redisClient *redis.Client, consumer string) error {
    s.queue.EnsureGroup(ctx)  // 确保消费者组存在
    
    for {
        // 1. 恢复 pending 任务
        s.recoverPendingMessages(ctx, redisClient, consumer, 60*time.Second)
        
        // 2. 阻塞读取新任务
        streams, _ := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
            Group:    "ai-workers",
            Consumer: consumer,
            Streams:  []string{"ai.reply.requested", ">"},
            Count:    1,
            Block:    2 * time.Second,
        }).Result()
        
        for _, stream := range streams {
            for _, message := range stream.Messages {
                task := queue.TaskFromMessage(message)
                
                // 3. 处理任务
                s.HandleTask(ctx, task)
                
                // 4. ACK 确认
                redisClient.XAck(ctx, "ai.reply.requested", "ai-workers", message.ID)
            }
        }
    }
}

// 处理单个任务
func (s *WorkerService) HandleTask(ctx context.Context, task queue.AIReplyTask) error {
    // 1. 检查是否已回复
    exists, _ := s.repos.AssistantReplyExists(ctx, task.MessageID)
    if exists {
        return nil  // 幂等性
    }
    
    // 2. 调用 AI Agent
    result, err := s.runtime.Run(ctx, agent.RunRequest{
        ConversationID: task.ConversationID,
        MessageID:      task.MessageID,
    })
    if err != nil {
        // 重试逻辑
        return s.retryOrFallback(ctx, task, err)
    }
    
    // 3. 写数据库
    assistantMsg, _ := s.repos.CreateMessage(ctx, Message{
        ConversationID:   task.ConversationID,
        SenderType:       "assistant",
        Content:          result.Reply,
        ReasoningTrace:   result.Trace,
        Status:           "sent",
    })
    
    // 4. 广播完成事件
    PublishMessagePush(ctx, s.redis, assistantMsg, result.Trace)
    
    return nil
}
```

---

#### **service/trace_sanitizer.go** - 轨迹清洗

```go
// Admin 看到完整轨迹
type ReasoningTrace struct {
    Steps []ReasoningStep
    TokenUsage *TokenUsage
    TotalTime int
}

// Widget 只看到简化版
type PublicProcessingTrace struct {
    Status     string  // "thinking", "searching", "complete"
    Steps      []PublicStep
    TotalTime  int
}

// 清洗敏感信息
func SanitizeTrace(trace *ReasoningTrace) *PublicProcessingTrace {
    publicSteps := []PublicStep{}
    for _, step := range trace.Steps {
        publicSteps = append(publicSteps, PublicStep{
            Type:  step.Type,
            Title: step.Title,
            // ❌ 不包含 Data (包含 prompt、tool args 等)
        })
    }
    return &PublicProcessingTrace{
        Status: "complete",
        Steps:  publicSteps,
    }
}
```

---

### 10. **internal/websocket/** - WebSocket 管理

#### **websocket/hub.go** - 连接池

```go
type Hub struct {
    clients map[string]map[*Client]bool  // conversationID -> clients
    mu      sync.RWMutex
}

func (h *Hub) Register(client *Client) {
    h.mu.Lock()
    if _, ok := h.clients[client.conversationID]; !ok {
        h.clients[client.conversationID] = make(map[*Client]bool)
    }
    h.clients[client.conversationID][client] = true
    h.mu.Unlock()
}

func (h *Hub) Unregister(client *Client) {
    h.mu.Lock()
    delete(h.clients[client.conversationID], client)
    if len(h.clients[client.conversationID]) == 0 {
        delete(h.clients, client.conversationID)
    }
    h.mu.Unlock()
}
```

---

#### **websocket/pubsub.go** - Pub/Sub 监听

```go
func (h *Hub) SubscribeToMessagePush(ctx context.Context, redisClient *redis.Client) {
    pubsub := redisClient.Subscribe(ctx, "message.pushed")
    defer pubsub.Close()
    
    for msg := range pubsub.Channel() {
        var event queue.MessagePushEvent
        json.Unmarshal([]byte(msg.Payload), &event)
        
        // 根据客户端类型推送不同内容
        h.broadcastToClientsByType(event)
    }
}

func (h *Hub) broadcastToClientsByType(event queue.MessagePushEvent) {
    h.mu.RLock()
    clients := h.clients[event.ConversationID]
    h.mu.RUnlock()
    
    for client := range clients {
        if client.clientType == ClientTypeWidget {
            // Widget: 清洗后的轨迹
            payload := map[string]any{
                "type":             "new_message",
                "message":          event.Message,
                "processing_trace": SanitizeTrace(event.ReasoningTrace),
            }
            client.send <- json.Marshal(payload)
        } else {
            // Admin: 完整轨迹
            payload := map[string]any{
                "type":            "new_message",
                "message":         event.Message,
                "reasoning_trace": event.ReasoningTrace,
            }
            client.send <- json.Marshal(payload)
        }
    }
}
```

---

### 11. **internal/storage/** - 存储客户端

#### **storage/postgres.go**

```go
func NewPostgresPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
    config, _ := pgxpool.ParseConfig(dsn)
    pool, err := pgxpool.NewWithConfig(ctx, config)
    return pool, err
}
```

---

#### **storage/redis.go**

```go
func NewRedisClient(ctx context.Context, cfg config.RedisConfig) (*redis.Client, error) {
    client := redis.NewClient(&redis.Options{
        Addr:     cfg.Addr,
        Password: cfg.Password,
        DB:       cfg.DB,
    })
    return client, client.Ping(ctx).Err()
}
```

---

#### **storage/encryption.go** - 敏感数据加密

```go
func Encrypt(plaintext string, key string) (string, error) {
    // AES-256-GCM 加密
    // 用于 AI Provider API Key 等敏感配置
}

func Decrypt(ciphertext string, key string) (string, error) {
    // 解密
}
```

---

### 12. **internal/model/** - 数据模型

```go
// model/types.go

type Conversation struct {
    ID          string
    VisitorID   string
    SiteKey     string
    Status      ConversationStatus  // active, pending, closed
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type Message struct {
    ID               string
    ConversationID   string
    SenderType       MessageSender  // visitor, assistant, admin, system
    Content          string
    Status           MessageStatus  // sent, pending, failed
    ReplyToMessageID *string
    ReasoningTrace   *ReasoningTrace
    CreatedAt        time.Time
}

type Document struct {
    ID        string
    Title     string
    Content   string
    CreatedAt time.Time
}

type Chunk struct {
    ID         string
    DocumentID string
    Content    string
    ChunkIndex int
    Embedding  []float32
}
```

---

## 🔄 完整数据流

### 场景：访客发送消息

```
1. 前端 Widget
   POST /api/widget/messages
   {
     "conversation_id": "conv_123",
     "content": "如何配置 AI？"
   }

2. Server (api/widget_handler.go)
   ├─ 写入 PostgreSQL
   │  INSERT INTO messages (content, sender_type, status)
   │  VALUES ('如何配置 AI？', 'visitor', 'sent')
   │
   └─ 发布任务到 Redis Stream
      XADD ai.reply.requested
      {task_id, conversation_id, message_id}

3. Worker (service/worker_service.go)
   ├─ XReadGroup 消费任务
   │
   ├─ 调用 AI Agent (agent/runtime.go)
   │  ├─ 构建上下文 (最近 20 条消息)
   │  ├─ RAG 检索知识库
   │  │  ├─ 向量检索 (pgvector)
   │  │  ├─ 关键词检索 (FTS)
   │  │  └─ RRF 融合
   │  ├─ 注入 System Prompt
   │  └─ 调用 AI Provider
   │
   ├─ 写入数据库
   │  INSERT INTO messages (content, sender_type, reasoning_trace)
   │  VALUES ('请参考文档...', 'assistant', {...})
   │
   ├─ XACK 确认任务
   │
   └─ 广播完成事件
      PUBLISH message.pushed {conversation_id, message, trace}

4. Server (websocket/pubsub.go)
   ├─ SUBSCRIBE message.pushed
   │
   └─ 推送到 WebSocket 客户端
      ├─ Widget 客户端: 清洗后的轨迹
      └─ Admin 客户端: 完整轨迹

5. 前端 Widget
   ws.onmessage = (event) => {
     state.messages.push(event.data.message)
     renderShell()
   }
```

---

## 🛠️ 开发工作流

### 启动服务

```bash
# 1. 启动 PostgreSQL + Redis
docker-compose up -d postgres redis

# 2. 启动 Server
cd backend
go run cmd/server/main.go

# 3. 启动 Worker
go run cmd/worker/main.go
```

---

### 添加新功能

**示例：添加"对话总结"功能**

#### 1. 定义数据模型 (internal/model/types.go)

```go
type ConversationSummary struct {
    ConversationID string
    Summary        string
    CreatedAt      time.Time
}
```

#### 2. 数据访问层 (internal/repository/repository.go)

```go
func (r *Repository) CreateSummary(ctx context.Context, summary ConversationSummary) error {
    _, err := r.db.Exec(ctx, `
        INSERT INTO conversation_summaries (conversation_id, summary, created_at)
        VALUES ($1, $2, $3)
    `, summary.ConversationID, summary.Summary, summary.CreatedAt)
    return err
}

func (r *Repository) GetSummary(ctx context.Context, conversationID string) (*ConversationSummary, error) {
    // ...
}
```

#### 3. 业务逻辑层 (internal/service/admin_service.go)

```go
func (s *AdminService) GenerateSummary(ctx context.Context, conversationID string) (*ConversationSummary, error) {
    // 1. 获取会话所有消息
    messages := s.repos.ListRecentMessages(ctx, conversationID, 100)
    
    // 2. 调用 AI 生成总结
    summary := s.ai.Summarize(ctx, messages)
    
    // 3. 保存到数据库
    record := ConversationSummary{
        ConversationID: conversationID,
        Summary:        summary,
        CreatedAt:      time.Now(),
    }
    s.repos.CreateSummary(ctx, record)
    
    return &record, nil
}
```

#### 4. HTTP 路由 (internal/api/admin_handler.go)

```go
func (h *AdminHandler) GenerateSummary(c *gin.Context) {
    conversationID := c.Param("conversation_id")
    
    summary, err := h.service.GenerateSummary(c.Request.Context(), conversationID)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(200, summary)
}
```

#### 5. 注册路由 (internal/api/router.go)

```go
admin.POST("/conversations/:conversation_id/summary", adminHandler.GenerateSummary)
```

---

### 测试

```bash
# 单元测试
go test ./internal/...

# 测试单个模块
go test ./internal/rag -v

# 覆盖率
go test -cover ./internal/...
```

---

## 📊 关键指标

### 性能指标

```
- HTTP 响应时间: <100ms (P95)
- AI 回复延迟: 2-5s (取决于 Provider)
- WebSocket 推送延迟: <50ms
- RAG 检索时间: <200ms
- Redis Stream 吞吐: >1000 tasks/s
```

---

### 扩展性

```
- Server: 水平扩展（多实例 + Load Balancer）
- Worker: 水平扩展（多实例 + 消费者组）
- PostgreSQL: 主从复制（读写分离）
- Redis: 哨兵模式（高可用）
```

---

## 🔒 安全机制

### 1. Admin Token

```go
// middleware/admin_token.go
func AdminToken(token string) gin.HandlerFunc {
    return func(c *gin.Context) {
        auth := c.GetHeader("Authorization")
        if subtle.ConstantTimeCompare([]byte(auth), []byte("Bearer "+token)) != 1 {
            c.JSON(401, gin.H{"error": "unauthorized"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

---

### 2. WebSocket 认证

```go
// Widget: 验证 visitor_id + site_key
func authorize(c *gin.Context, conversationID string) bool {
    visitorID := c.Query("visitor_id")
    siteKey := c.Query("site_key")
    
    conv := repos.GetConversation(ctx, conversationID)
    return conv.VisitorID == visitorID && conv.SiteKey == siteKey
}
```

---

### 3. 敏感数据加密

```go
// AI Provider API Key 加密存储
encryptedKey := storage.Encrypt(apiKey, cfg.EncryptionKey)
repos.SaveAIProviderSettings(ctx, AIProviderSettings{
    ProviderType: "openai",
    APIKey:       encryptedKey,  // 加密后
})

// 使用时解密
settings := repos.GetAIProviderSettings(ctx)
apiKey := storage.Decrypt(settings.APIKey, cfg.EncryptionKey)
```

---

### 4. 轨迹清洗

```go
// Admin: 完整轨迹
{
  "steps": [
    {
      "type": "tool_call",
      "title": "搜索知识库",
      "data": {
        "query": "如何配置",
        "results": [...]
      }
    }
  ]
}

// Widget: 清洗后
{
  "steps": [
    {
      "type": "tool_call",
      "title": "搜索知识库"
      // ❌ 不包含 data
    }
  ]
}
```

---

## 🎯 总结

### 核心特点

1. **✅ 清晰分层**
   - cmd: 程序入口
   - api: HTTP 路由
   - service: 业务逻辑
   - repository: 数据访问
   - agent: AI 运行时

2. **✅ 职责分离**
   - Server: HTTP API + WebSocket
   - Worker: AI 任务处理
   - 独立进程，可水平扩展

3. **✅ 可靠设计**
   - Redis Stream (at-least-once)
   - XAutoClaim (故障恢复)
   - 幂等性检查
   - 重试机制

4. **✅ 扩展性**
   - Provider 抽象 (支持多 AI 服务)
   - Tool 注册机制
   - 插件化 RAG

---

### 改进方向

1. **🔄 优化 Pub/Sub**
   - 改用 Per-Conversation 频道
   - 减少 98% 无效广播

2. **🔄 考虑 SSE**
   - 替代 WebSocket (单向推送场景)
   - 浏览器原生重连
   - 企业网友好

3. **📈 监控**
   - Prometheus metrics
   - OpenTelemetry tracing
   - 日志聚合

4. **🧪 测试覆盖**
   - 单元测试
   - 集成测试
   - 压力测试

---

**要深入了解某个模块，告诉我具体想看哪部分！**
