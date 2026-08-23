# Backend 架构全景

## 📂 目录结构总览

```
backend/
├── cmd/                      # 可执行程序入口
│   ├── server/              # HTTP API 服务器
│   ├── worker/              # AI 任务处理器
│   ├── generate-embeddings/ # 向量生成工具
│   ├── import-ark-docs/     # 文档导入工具
│   └── preview-chunks/      # 分块预览工具
│
├── internal/                 # 内部业务逻辑（不对外暴露）
│   ├── agent/               # AI Agent 运行时
│   ├── ai/                  # AI Provider 抽象层
│   ├── api/                 # HTTP 路由和 Handler
│   ├── config/              # 配置加载和验证
│   ├── embedding/           # 向量化服务
│   ├── middleware/          # HTTP 中间件
│   ├── model/               # 数据模型（struct）
│   ├── queue/               # 消息队列封装
│   ├── rag/                 # RAG 检索逻辑
│   ├── repository/          # 数据访问层
│   ├── service/             # 业务逻辑层
│   ├── storage/             # 存储客户端
│   └── websocket/           # WebSocket 连接管理
│
└── migrations/               # 数据库迁移脚本
    ├── 001_init.sql
    ├── 002_reasoning_trace.sql
    └── ...
```

---

## 🎯 核心模块详解

### 1️⃣ **cmd/** - 可执行程序入口

所有可执行二进制的 `main.go` 入口。

#### **cmd/server/main.go**

HTTP API 服务器，对外提供：
- Widget API（访客发送消息）
- Admin API（管理后台）
- WebSocket 推送

```go
func main() {
    cfg := config.Load()
    
    // 初始化存储
    db := storage.NewPostgres(cfg.Database)
    redis := storage.NewRedis(cfg.Redis)
    
    // 启动 HTTP 服务器
    router := api.NewRouter(api.RouterConfig{
        Postgres: db,
        Redis:    redis,
        WSHub:    websocket.NewHub(),
    })
    
    router.Run(":8080")
}
```

**关键职责**：
- ✅ 接收 HTTP 请求
- ✅ 发布任务到 Redis Stream
- ✅ 管理 WebSocket 连接
- ✅ 推送消息到前端

---

#### **cmd/worker/main.go**

AI 任务处理器，独立进程运行：

```go
func main() {
    cfg := config.Load()
    
    db := storage.NewPostgres(cfg.Database)
    redis := storage.NewRedis(cfg.Redis)
    
    workerService := service.NewWorkerService(db, redis)
    
    // 消费 Redis Stream 任务
    workerService.Run(ctx, redis, "worker-1")
}
```

**关键职责**：
- ✅ 从 Redis Stream 消费任务
- ✅ 调用 AI Agent 生成回复
- ✅ 写入数据库
- ✅ 广播完成事件到 Redis Pub/Sub

**为什么独立进程？**
- 🎯 **水平扩展**: 多个 Worker 并行处理
- 🎯 **故障隔离**: Worker 崩溃不影响 HTTP 服务
- 🎯 **资源管理**: AI 调用耗时，不阻塞 HTTP

---

#### **cmd/generate-embeddings/main.go**

离线工具：为已有文档生成向量

```go
func main() {
    // 读取所有 knowledge_chunks
    chunks := repo.ListAllChunks()
    
    // 批量生成 embedding
    for _, chunk := range chunks {
        embedding := embedder.Embed(chunk.Content)
        repo.UpdateChunkEmbedding(chunk.ID, embedding)
    }
}
```

**使用场景**：
- 初始化知识库
- 迁移旧数据
- 重建向量索引

---

#### **cmd/import-ark-docs/main.go**

工具：导入火山方舟文档到知识库

```go
func main() {
    docs := loadArkDocs("./ark-docs")
    
    for _, doc := range docs {
        // 创建文档
        document := repo.CreateDocument(doc.Title, doc.Content)
        
        // 自动分块
        chunks := rag.ChunkMarkdown(doc.Content)
        
        // 生成向量
        for _, chunk := range chunks {
            embedding := embedder.Embed(chunk)
            repo.CreateChunk(document.ID, chunk, embedding)
        }
    }
}
```

---

#### **cmd/preview-chunks/main.go**

调试工具：预览 Markdown 分块效果

```bash
$ go run cmd/preview-chunks/main.go docs/api.md
=== Chunk 1 (tokens: 245) ===
# API 设计规范
...

=== Chunk 2 (tokens: 312) ===
## 认证机制
...
```

---

### 2️⃣ **internal/agent/** - AI Agent 运行时 🤖

**核心职责**：管理 AI 对话流程，Tool 调用，上下文构建

#### **agent/runtime.go**

Agent 执行引擎：

```go
type Runtime struct {
    repos    *repository.Repository
    ai       ai.Provider
    embedder embedding.Embedder
    tools    []Tool
}

func (r *Runtime) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
    // 1. 构建对话上下文
    messages := r.buildContext(ctx, req.ConversationID)
    
    // 2. 检索知识库 (RAG)
    knowledge := r.retrieveKnowledge(ctx, req.VisitorMessage)
    
    // 3. 注入 System Prompt
    systemPrompt := buildSystemPrompt(knowledge)
    messages = append([]Message{{Role: "system", Content: systemPrompt}}, messages...)
    
    // 4. 调用 AI
    response := r.ai.Chat(ctx, messages, r.tools)
    
    // 5. 处理 Tool Calls
    if response.ToolCalls != nil {
        toolResults := r.executeTool(response.ToolCalls)
        // 继续对话...
    }
    
    return &RunResult{
        Reply:          response.Content,
        ReasoningTrace: trace,
    }, nil
}
```

**关键流程**：

```
用户消息 → 构建上下文 → RAG 检索 → 注入知识 → AI 调用 → Tool 执行 → 返回回复
```

---

#### **agent/tools.go**

Tool 注册和执行：

```go
var toolRegistry = map[string]Tool{
    "search_knowledge": SearchKnowledgeTool{},
    "handoff_to_human": HandoffToHumanTool{},
}

type Tool interface {
    Schema() ToolSchema
    Execute(ctx context.Context, args map[string]any) (string, error)
}

// 搜索知识库工具
type SearchKnowledgeTool struct {
    retriever *rag.Retriever
}

func (t SearchKnowledgeTool) Execute(ctx context.Context, args map[string]any) (string, error) {
    query := args["query"].(string)
    results := t.retriever.Search(ctx, query, 5)
    return formatResults(results), nil
}
```

**可用工具**：
- ✅ `search_knowledge` - 搜索知识库
- ✅ `handoff_to_human` - 转人工

---

#### **agent/memory/** - 对话记忆管理

```go
// memory/store.go
type Store interface {
    SaveMemory(ctx context.Context, conversationID string, memory Memory) error
    RetrieveMemory(ctx context.Context, conversationID string) ([]Memory, error)
}

// memory/extractor.go
func ExtractMemory(messages []Message) Memory {
    // 从对话中提取关键信息
    // - 用户偏好
    // - 已解决问题
    // - 重要事实
}
```

**使用场景**：
- 长对话记忆管理
- 用户偏好提取
- 上下文压缩

---

### 3️⃣ **internal/ai/** - AI Provider 抽象层

**核心职责**：统一不同 AI 服务商的接口

#### **ai/provider.go**

```go
type Provider interface {
    Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
    SupportTools() bool
}

type ChatRequest struct {
    Messages []Message
    Tools    []ToolSchema
    Model    string
}

type ChatResponse struct {
    Content   string
    ToolCalls []ToolCall
    Usage     TokenUsage
}
```

**支持的 Provider**：
- ✅ **OpenAI** (GPT-4, GPT-3.5)
- ✅ **火山方舟** (豆包系列)
- ✅ **通义千问** (Qwen 系列)

**实现示例**：

```go
// 火山方舟 Provider
type ArkProvider struct {
    apiKey string
    model  string
}

func (p *ArkProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
    // 转换格式
    arkReq := convertToArkFormat(req)
    
    // 调用 API
    resp := callArkAPI(ctx, arkReq)
    
    // 转换回标准格式
    return convertFromArkFormat(resp), nil
}
```

**为什么抽象？**
- ✅ **切换自由**: 随时更换 AI 服务商
- ✅ **多模型支持**: 不同场景用不同模型
- ✅ **降级容错**: 主模型失败切换备用

---

### 4️⃣ **internal/api/** - HTTP 路由和 Handler

#### **api/router.go**

路由定义：

```go
func NewRouter(cfg RouterConfig) *gin.Engine {
    router := gin.New()
    
    apiGroup := router.Group("/api")
    {
        // Widget 公开 API
        widget := apiGroup.Group("/widget")
        {
            widget.GET("/config", widgetHandler.GetConfig)
            widget.POST("/conversations", widgetHandler.CreateConversation)
            widget.POST("/messages", widgetHandler.CreateMessage)
            widget.GET("/ws/:conversation_id", websocket.HandleWebSocket(...))
        }
        
        // Admin 管理 API
        admin := apiGroup.Group("/admin")
        admin.Use(middleware.AdminToken(cfg.AdminToken))
        {
            admin.GET("/conversations", adminHandler.ListConversations)
            admin.POST("/conversations/:id/messages", adminHandler.SendMessage)
            admin.GET("/knowledge/documents", knowledgeHandler.ListDocuments)
        }
    }
    
    return router
}
```

---

#### **api/widget_handler.go**

Widget API 处理器：

```go
type WidgetHandler struct {
    service *service.WidgetService
}

// CreateMessage - 访客发送消息
func (h *WidgetHandler) CreateMessage(c *gin.Context) {
    var req CreateMessageRequest
    c.BindJSON(&req)
    
    // 1. 写数据库
    message, err := h.service.CreateMessage(c.Request.Context(), req)
    if err != nil {
        c.JSON(500, ErrorResponse(err))
        return
    }
    
    // 2. 发布任务到队列（异步 AI 处理）
    h.service.EnqueueAIReply(c.Request.Context(), message.ID)
    
    // 3. 立即返回（不等 AI 结果）
    c.JSON(200, SuccessResponse(message))
}
```

**关键流程**：

```
POST /api/widget/messages
  ↓
写入 PostgreSQL (status=pending)
  ↓
发布到 Redis Stream (ai.reply.requested)
  ↓
立即返回 202 Accepted
  ↓
Worker 异步处理
  ↓
WebSocket 推送结果
```

---

### 5️⃣ **internal/rag/** - RAG 检索逻辑

#### **rag/retriever.go**

混合检索（向量 + 关键词）：

```go
type Retriever struct {
    repos    *repository.Repository
    embedder embedding.Embedder
}

func (r *Retriever) Search(ctx context.Context, query string, topK int) ([]SearchResult, error) {
    // 1. 向量检索（语义相似）
    queryEmbedding := r.embedder.Embed(ctx, query)
    vectorResults := r.repos.VectorSearch(ctx, queryEmbedding, topK*2)
    
    // 2. 关键词检索（精确匹配）
    keywordResults := r.repos.FullTextSearch(ctx, query, topK*2)
    
    // 3. RRF 融合排序
    fused := rrfFusion(vectorResults, keywordResults)
    
    return fused[:topK], nil
}
```

**RRF (Reciprocal Rank Fusion)**：

```
score(doc) = Σ [ 1 / (rank_vector + k) ] + Σ [ 1 / (rank_keyword + k) ]

其中 k=60 是平滑参数
```

---

#### **rag/markdown_chunker.go**

Markdown 智能分块：

```go
func ChunkMarkdown(content string, maxTokens int) []Chunk {
    // 1. 解析 Markdown 结构
    ast := parseMarkdown(content)
    
    // 2. 按语义边界分块
    // - 保持标题和内容完整
    // - 保持代码块完整
    // - 保持表格完整
    
    // 3. Token 计数控制
    chunks := []Chunk{}
    currentChunk := Chunk{}
    
    for _, node := range ast.Nodes {
        if currentChunk.Tokens + node.Tokens > maxTokens {
            chunks = append(chunks, currentChunk)
            currentChunk = Chunk{Content: node.Content}
        } else {
            currentChunk.Content += "\n" + node.Content
        }
    }
    
    return chunks
}
```

**分块策略**：
- ✅ 按 Heading 分割（优先）
- ✅ 代码块不截断
- ✅ 控制 Token 上限（512 tokens）
- ✅ 保留上下文关联

---

### 6️⃣ **internal/repository/** - 数据访问层

**核心职责**：封装所有数据库操作

#### **repository/repository.go**

```go
type Repository struct {
    db            *pgxpool.Pool
    encryptionKey string
}

// Conversation 相关
func (r *Repository) CreateConversation(ctx context.Context, conv model.Conversation) (*model.Conversation, error)
func (r *Repository) GetConversation(ctx context.Context, id string) (*model.Conversation, error)
func (r *Repository) ListConversations(ctx context.Context, limit, offset int) ([]model.Conversation, error)

// Message 相关
func (r *Repository) CreateMessage(ctx context.Context, msg model.Message) (*model.Message, error)
func (r *Repository) ListRecentMessages(ctx context.Context, conversationID string, limit int) ([]model.Message, error)

// Knowledge 相关
func (r *Repository) CreateDocument(ctx context.Context, doc model.Document) (*model.Document, error)
func (r *Repository) VectorSearch(ctx context.Context, embedding []float32, topK int) ([]model.Chunk, error)
func (r *Repository) FullTextSearch(ctx context.Context, query string, topK int) ([]model.Chunk, error)
```

**设计原则**：
- ✅ **单一职责**: 每个方法只做一件事
- ✅ **事务管理**: 复杂操作用事务包裹
- ✅ **错误封装**: 统一错误处理
- ✅ **加密透明**: 敏感字段自动加密

---

### 7️⃣ **internal/service/** - 业务逻辑层

**核心职责**：组合多个 Repository，实现业务流程

#### **service/widget_service.go**

Widget 业务逻辑：

```go
type WidgetService struct {
    repos *repository.Repository
    queue *queue.AIQueue
    redis *redis.Client
}

func (s *WidgetService) CreateMessage(ctx context.Context, req CreateMessageRequest) (*model.Message, error) {
    // 1. 开启事务
    tx := s.repos.BeginTx(ctx)
    defer tx.Rollback()
    
    // 2. 创建消息
    message := s.repos.CreateMessage(ctx, tx, model.Message{
        ConversationID: req.ConversationID,
        SenderType:     "visitor",
        Content:        req.Content,
        Status:         "pending",
    })
    
    // 3. 更新会话状态
    s.repos.UpdateConversationStatus(ctx, tx, req.ConversationID, "pending")
    
    // 4. 提交事务
    tx.Commit()
    
    // 5. 发布任务（事务外）
    s.queue.Enqueue(ctx, queue.AIReplyTask{
        TaskID:         uuid.New().String(),
        ConversationID: req.ConversationID,
        MessageID:      message.ID,
        RetryCount:     "0",
    })
    
    return message, nil
}
```

**为什么要 Service 层？**
- ✅ **业务编排**: 多表操作原子性
- ✅ **缓存管理**: 统一缓存策略
- ✅ **权限控制**: 业务级别鉴权
- ✅ **降低耦合**: Handler 不直接操作 DB

---

#### **service/worker_service.go**

Worker 核心逻辑：

```go
func (s *WorkerService) HandleTask(ctx context.Context, task queue.AIReplyTask) error {
    start := time.Now()
    
    // 1. 幂等性检查
    exists := s.repos.AssistantReplyExists(ctx, task.MessageID)
    if exists {
        return nil // 已处理，跳过
    }
    
    // 2. 调用 Agent 生成回复
    result := s.runtime.Run(ctx, agent.RunRequest{
        ConversationID: task.ConversationID,
        MessageID:      task.MessageID,
    })
    
    // 3. 写数据库
    assistantMsg := s.repos.CreateMessage(ctx, model.Message{
        ConversationID: task.ConversationID,
        SenderType:     "assistant",
        Content:        result.Reply,
        ReasoningTrace: result.Trace,
        Status:         "sent",
    })
    
    // 4. 广播完成事件
    PublishMessagePush(ctx, s.redis, assistantMsg, result.Trace)
    
    slog.Info("ai reply generated",
        "task_id", task.TaskID,
        "duration_ms", time.Since(start).Milliseconds(),
    )
    
    return nil
}
```

---

### 8️⃣ **internal/queue/** - 消息队列封装

#### **queue/ai_queue.go**

Redis Stream 操作封装：

```go
type AIQueue struct {
    redis *redis.Client
}

const (
    AIReplyStream   = "ai.reply.requested"
    AIWorkerGroup   = "ai-workers"
)

// Enqueue - 发布任务
func (q *AIQueue) Enqueue(ctx context.Context, task AIReplyTask) error {
    _, err := q.redis.XAdd(ctx, &redis.XAddArgs{
        Stream: AIReplyStream,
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

// ClaimPending - 认领超时任务
func (q *AIQueue) ClaimPending(ctx context.Context, consumer string, minIdle time.Duration, count int64) ([]redis.XMessage, error) {
    return q.redis.XAutoClaim(ctx, &redis.XAutoClaimArgs{
        Stream:   AIReplyStream,
        Group:    AIWorkerGroup,
        Consumer: consumer,
        MinIdle:  minIdle,
        Count:    count,
        Start:    "0-0",
    }).Val()
}
```

---

### 9️⃣ **internal/websocket/** - WebSocket 连接管理

#### **websocket/hub.go**

连接池管理：

```go
type Hub struct {
    clients    map[string]map[*Client]bool  // conversation_id → clients
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            if _, ok := h.clients[client.conversationID]; !ok {
                h.clients[client.conversationID] = make(map[*Client]bool)
            }
            h.clients[client.conversationID][client] = true
            h.mu.Unlock()
            
        case client := <-h.unregister:
            h.mu.Lock()
            delete(h.clients[client.conversationID], client)
            if len(h.clients[client.conversationID]) == 0 {
                delete(h.clients, client.conversationID)
            }
            h.mu.Unlock()
        }
    }
}
```

---

#### **websocket/pubsub.go**

Redis Pub/Sub → WebSocket 转发：

```go
func (h *Hub) SubscribeToMessagePush(ctx context.Context, redis *redis.Client) {
    pubsub := redis.Subscribe(ctx, "message.pushed")
    defer pubsub.Close()
    
    for {
        select {
        case <-ctx.Done():
            return
        case msg := <-pubsub.Channel():
            var event queue.MessagePushEvent
            json.Unmarshal([]byte(msg.Payload), &event)
            
            // 推送到 WebSocket 客户端
            h.broadcastToClientsByType(event)
        }
    }
}
```

---

### 🔟 **internal/embedding/** - 向量化服务

#### **embedding/embedder.go**

```go
type Embedder interface {
    Embed(ctx context.Context, text string) ([]float32, error)
    EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
    Dimensions() int
}
```

**支持的 Provider**：
- ✅ **OpenAI** (text-embedding-3-small, 1536 维)
- ✅ **Jina AI** (jina-embeddings-v3, 1024 维)
- ✅ **DashScope** (阿里通义, 1536 维)

---

## 🔄 完整数据流示例

### 场景：访客发送消息，AI 回复

```
1. 访客输入消息
   ↓
   Frontend: POST /api/widget/messages
   
2. Server 接收请求
   ↓
   widget_handler.go: CreateMessage()
   ↓
   widget_service.go: CreateMessage()
   ↓
   PostgreSQL: INSERT messages (status=pending)
   ↓
   Redis Stream: XADD ai.reply.requested
   ↓
   返回 202 Accepted

3. Worker 消费任务
   ↓
   worker_service.go: XReadGroup 获取任务
   ↓
   agent/runtime.go: Run()
   ↓
   rag/retriever.go: 检索知识库
   ↓
   ai/provider.go: 调用 AI API
   ↓
   agent/runtime.go: 处理 Tool Calls
   ↓
   PostgreSQL: INSERT messages (sender_type=assistant)
   ↓
   Redis Pub/Sub: PUBLISH message.pushed

4. Server 推送结果
   ↓
   websocket/pubsub.go: 收到事件
   ↓
   websocket/hub.go: 找到连接
   ↓
   websocket/client.go: 推送到 WebSocket
   ↓
   Frontend: 显示 AI 回复
```

---

## 📊 模块依赖关系

```
cmd/server ────────┐
                   ├──→ api/ ──→ service/ ──→ repository/ ──→ storage/
cmd/worker ────────┘                │
                                    ├──→ agent/ ──→ ai/
                                    │           └──→ rag/ ──→ embedding/
                                    └──→ queue/ ──→ storage/
```

**分层架构**：

```
┌─────────────────────────────────────────┐
│  cmd/ (Entry Points)                    │
├─────────────────────────────────────────┤
│  api/ (HTTP Handlers)                   │
├─────────────────────────────────────────┤
│  service/ (Business Logic)              │
├─────────────────────────────────────────┤
│  repository/ (Data Access)              │
├─────────────────────────────────────────┤
│  storage/ (Database Clients)            │
└─────────────────────────────────────────┘

            Cross-cutting:
    ┌──────────────────────────────┐
    │ agent/ (AI Runtime)          │
    │ rag/ (Retrieval)             │
    │ ai/ (Provider Abstraction)   │
    │ queue/ (Message Queue)       │
    │ websocket/ (Push)            │
    │ middleware/ (HTTP)           │
    └──────────────────────────────┘
```

---

## 🎯 关键设计模式

### 1. **Repository 模式**

```go
// 数据访问逻辑封装
type Repository struct {
    db *pgxpool.Pool
}

// Service 依赖 Repository，不直接操作 DB
type WidgetService struct {
    repos *repository.Repository
}
```

### 2. **Provider 模式**

```go
// AI Provider 抽象
type Provider interface {
    Chat(ctx, req) (*ChatResponse, error)
}

// 运行时注入
runtime := agent.NewRuntime(repos, aiProvider, embedder)
```

### 3. **CQRS (部分)**

```
Command (写)：
  POST /messages → PostgreSQL → Redis Stream

Query (读)：
  GET /messages → PostgreSQL (直接查询)

分离优势：
  - 写入异步（快速响应）
  - 读取直接（无延迟）
```

### 4. **Event-Driven**

```
Worker 完成 → Publish Event → All Servers Subscribe → Push WebSocket
```

---

## 🚀 性能优化点

### 1. **连接池**

```go
// PostgreSQL 连接池
db := pgxpool.New(ctx, &pgxpool.Config{
    MaxConns:          25,    // 最大连接数
    MinConns:          5,     // 最小连接数
    MaxConnLifetime:   1 * time.Hour,
    MaxConnIdleTime:   30 * time.Minute,
})
```

### 2. **Redis Pipeline**

```go
// 批量操作减少 RTT
pipe := redis.Pipeline()
pipe.Set(ctx, "key1", "value1", 0)
pipe.Set(ctx, "key2", "value2", 0)
pipe.Exec(ctx)
```

### 3. **向量搜索优化**

```sql
-- 使用 HNSW 索引
CREATE INDEX ON knowledge_chunks 
USING hnsw (embedding vector_cosine_ops);
```

### 4. **流式响应** (未实现)

```go
// 可选：流式返回 AI 回复
func (h *Handler) StreamReply(c *gin.Context) {
    c.Header("Content-Type", "text/event-stream")
    
    stream := ai.ChatStream(ctx, req)
    for chunk := range stream {
        fmt.Fprintf(c.Writer, "data: %s\n\n", chunk)
        c.Writer.Flush()
    }
}
```

---

## 🛡️ 安全机制

### 1. **敏感数据加密**

```go
// 存储层自动加密
type Repository struct {
    encryptionKey string
}

func (r *Repository) SaveAPIKey(ctx context.Context, key string) error {
    encrypted := encrypt(key, r.encryptionKey)
    return r.db.Exec("INSERT INTO ai_provider_settings (api_key) VALUES ($1)", encrypted)
}
```

### 2. **Admin Token 验证**

```go
// middleware/admin_token.go
func AdminToken(token string) gin.HandlerFunc {
    return func(c *gin.Context) {
        header := c.GetHeader("Authorization")
        if !strings.HasPrefix(header, "Bearer ") {
            c.AbortWithStatus(401)
            return
        }
        
        if subtle.ConstantTimeCompare([]byte(header[7:]), []byte(token)) != 1 {
            c.AbortWithStatus(403)
            return
        }
        
        c.Next()
    }
}
```

### 3. **Trace 清洗**

```go
// service/trace_sanitizer.go
func SanitizeTrace(trace *model.ReasoningTrace) *model.PublicProcessingTrace {
    // Widget 客户端只能看到：
    // - 步骤类型（不含详细内容）
    // - 耗时
    // - Token 使用
    
    // 隐藏：
    // - 知识库检索内容
    // - Tool 调用参数
    // - System Prompt
}
```

---

## 📝 总结

### **Backend 核心职责**

1. **HTTP API** - 接收请求，快速响应
2. **异步处理** - Worker 消费任务，生成 AI 回复
3. **实时推送** - WebSocket/SSE 推送结果
4. **知识检索** - RAG 混合检索
5. **多 AI 支持** - 抽象层统一接口

### **关键技术选型**

- ✅ **Go + Gin** - 高性能 HTTP 框架
- ✅ **PostgreSQL + pgvector** - 向量存储
- ✅ **Redis Stream** - 可靠任务队列
- ✅ **Redis Pub/Sub** - 事件广播
- ✅ **Gorilla WebSocket** - 实时推送

### **架构优势**

- 🎯 **模块清晰**: 分层架构，职责明确
- 🎯 **易扩展**: Worker 水平扩展
- 🎯 **易测试**: 依赖注入，接口抽象
- 🎯 **易维护**: 单一职责，低耦合

### **待优化点**

- ⚠️ WebSocket → SSE (更简单，更友好)
- ⚠️ 全局 Pub/Sub → Per-Conversation 频道
- ⚠️ 流式响应 (提升 UX)
- ⚠️ 分布式追踪 (OpenTelemetry)
