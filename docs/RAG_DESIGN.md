# RAG 方案设计（修正版）

## 目标

将 FAQ 从关键词匹配升级为 **Agent Tool: knowledge_search**，底层使用 pgvector 语义搜索 + 关键词 fallback。

---

## 核心设计理念

### ❌ 不要做成这样（传统 RAG）

```
用户消息 → 后端自动向量检索 → 塞进 prompt
```

### ✅ 做成这样（Tool-augmented Agent）

```
用户消息 → Agent 判断 → 调用 knowledge_search tool
                    → knowledge_search 内部：
                       1. 尝试 vector search
                       2. fallback 到 keyword search
                       3. 返回结构化结果
                    → Agent 基于结果生成回复
                    → AgentTrace 记录工具调用
```

**简历包装：**
> "实现了 Tool-augmented Agent，支持 RAG-backed knowledge_search 工具，使用 pgvector 语义搜索 + 关键词 fallback，完整记录工具调用轨迹。"

---

## 技术选型

### 向量数据库：pgvector

**选择理由：**
- ✅ 已有 PostgreSQL，无需额外服务
- ✅ 事务一致性好
- ✅ 运维成本低
- ✅ 性能足够（< 10000 条 FAQ）

### Embedding 模型：Jina Embeddings v3

**选择理由：**
- ✅ 中英文效果好（专门优化过 multilingual）
- ✅ 支持 Matryoshka 维度（32/64/128/256/512/768/1024）
- ✅ API 简单，不需本地部署

**重要：维度配置**

Jina v3 **默认输出 1024 维**，需要明确指定维度：

```json
{
  "model": "jina-embeddings-v3",
  "dimensions": 768,  // ← 必须指定
  "input": ["退款政策是什么？"]
}
```

**数据库必须匹配：**
```sql
embedding vector(768)  -- ← 必须和 API 请求的 dimensions 一致
```

---

## 架构设计

### 数据流

```
┌─────────────────────────────────────────────────┐
│  Admin 创建/更新 FAQ                              │
└────────────┬────────────────────────────────────┘
             ↓
      [异步生成 Embedding]
             ↓
   检查 JINA_API_KEY 是否配置
   ├─ 有：调用 Jina API
   └─ 无：跳过（仍可用关键词搜索）
             ↓
   faqs.embedding = [0.123, -0.456, ...]
   faqs.embedding_model = 'jina-embeddings-v3'
   faqs.embedding_dimensions = 768
   faqs.embedding_updated_at = now()


┌─────────────────────────────────────────────────┐
│  用户："怎么退款"                                  │
└────────────┬────────────────────────────────────┘
             ↓
      [Agent 判断意图]
             ↓
   Agent: 需要查知识库 → 调用 knowledge_search tool
             ↓
      [knowledge_search 执行]
             ↓
   检查是否有 JINA_API_KEY
   ├─ 有：
   │   ↓
   │  生成查询向量
   │   ↓
   │  vector search (pgvector)
   │   ↓
   │  返回 top 3
   │
   └─ 无：
       ↓
      keyword search (ILIKE)
       ↓
      返回 top 3
             ↓
      [返回给 Agent]
             ↓
   {
     "success": true,
     "results": [
       {"question": "...", "answer": "...", "score": 0.92},
       ...
     ],
     "method": "vector" | "keyword"
   }
             ↓
      [Agent 生成回复]
             ↓
      [AgentTrace 记录]
   {
     "tool_name": "knowledge_search",
     "tool_args": {"query": "怎么退款"},
     "tool_result": {...},
     "method": "vector"
   }
```

---

## 配置要求

### 环境变量

```bash
# 必需（已有）
DATABASE_URL=postgresql://...
REDIS_URL=redis://...
ADMIN_TOKEN=...

# 新增（可选）
JINA_API_KEY=jina_xxx           # 没有则禁用 vector search
EMBEDDING_MODEL=jina-embeddings-v3
EMBEDDING_DIMENSIONS=768        # 必须和 vector(N) 一致
```

**重要约束：**
- `EMBEDDING_DIMENSIONS` 必须和数据库 `vector(N)` 一致
- 没有 `JINA_API_KEY` 时，自动 fallback 到关键词搜索
- embedding 失败不影响 FAQ 创建/更新

---

## 数据库改造

### 1. Docker Compose

```yaml
# docker-compose.yml
services:
  postgres:
    image: pgvector/pgvector:pg16  # ← 改用带 pgvector 的镜像
    environment:
      POSTGRES_DB: chatio_hub
      POSTGRES_USER: chatio
      POSTGRES_PASSWORD: chatio
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
```

### 2. 迁移文件

```sql
-- migrations/011_add_faq_embeddings.sql
CREATE EXTENSION IF NOT EXISTS vector;

ALTER TABLE faqs ADD COLUMN embedding vector(768);
ALTER TABLE faqs ADD COLUMN embedding_model TEXT;
ALTER TABLE faqs ADD COLUMN embedding_dimensions INT;
ALTER TABLE faqs ADD COLUMN embedding_updated_at TIMESTAMPTZ;

-- 索引策略：
-- < 1000 FAQ: 不建索引（exact search 足够快）
-- 1000+ FAQ: 建 HNSW 索引
-- CREATE INDEX faqs_embedding_idx ON faqs 
-- USING hnsw (embedding vector_cosine_ops);
```

**索引说明：**
- **< 1000 条**：不需要索引，扫描全表很快
- **1000+ 条**：建 HNSW 索引（查询快，但构建慢、占内存）
- **10000+ 条**：考虑 IVFFlat（需调参 lists/probes）

---

## 代码实现

### 1. Embedding Service

**文件：** `backend/internal/embedding/jina.go`

```go
package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type JinaEmbedding struct {
	apiKey     string
	model      string
	dimensions int
}

func NewJinaEmbedding(apiKey string, dimensions int) *JinaEmbedding {
	if dimensions == 0 {
		dimensions = 768
	}
	return &JinaEmbedding{
		apiKey:     apiKey,
		model:      "jina-embeddings-v3",
		dimensions: dimensions,
	}
}

func (e *JinaEmbedding) Embed(ctx context.Context, text string) ([]float32, error) {
	reqBody := map[string]interface{}{
		"model":      e.model,
		"dimensions": e.dimensions, // ← 必须指定
		"input":      []string{text},
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequestWithContext(
		ctx, "POST",
		"https://api.jina.ai/v1/embeddings",
		bytes.NewReader(bodyBytes),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.apiKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jina api request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("jina api error %d: %s", resp.StatusCode, body)
	}

	var result struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return result.Data[0].Embedding, nil
}

// 批量生成（FAQ 初始化时用）
func (e *JinaEmbedding) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	reqBody := map[string]interface{}{
		"model":      e.model,
		"dimensions": e.dimensions,
		"input":      texts,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequestWithContext(
		ctx, "POST",
		"https://api.jina.ai/v1/embeddings",
		bytes.NewReader(bodyBytes),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("jina api error %d: %s", resp.StatusCode, body)
	}

	var result struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	embeddings := make([][]float32, len(result.Data))
	for i, d := range result.Data {
		embeddings[i] = d.Embedding
	}
	return embeddings, nil
}
```

---

### 2. Repository

**依赖：**
```bash
go get github.com/pgvector/pgvector-go
```

**文件：** `backend/internal/repository/repository.go`

```go
import (
	"github.com/pgvector/pgvector-go"
)

// 向量搜索
func (r *Repository) SearchFAQsByVector(ctx context.Context, embedding []float32, limit int) ([]model.FAQ, error) {
	if limit <= 0 {
		limit = 3
	}

	// 使用 pgvector-go 转换
	vec := pgvector.NewVector(embedding)

	rows, err := r.db.Query(ctx, `
		SELECT id, question, answer, keywords, enabled, priority, created_at, updated_at,
			1 - (embedding <=> $1) AS similarity
		FROM faqs
		WHERE enabled = true
			AND deleted_at IS NULL
			AND embedding IS NOT NULL
		ORDER BY embedding <=> $1
		LIMIT $2
	`, vec, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.FAQ{}
	for rows.Next() {
		var similarity float64
		item, err := scanFAQ(rows)
		if err != nil {
			return nil, err
		}
		rows.Scan(&similarity) // 跳过 similarity
		items = append(items, *item)
	}
	return items, rows.Err()
}

// 更新 FAQ embedding
func (r *Repository) UpdateFAQEmbedding(ctx context.Context, faqID string, embedding []float32, model string, dimensions int) error {
	vec := pgvector.NewVector(embedding)
	_, err := r.db.Exec(ctx, `
		UPDATE faqs
		SET embedding = $1,
		    embedding_model = $2,
		    embedding_dimensions = $3,
		    embedding_updated_at = now()
		WHERE id = $4
	`, vec, model, dimensions, faqID)
	return err
}

// 获取未生成 embedding 的 FAQ
func (r *Repository) ListFAQsWithoutEmbedding(ctx context.Context, limit int) ([]model.FAQ, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, question, answer, keywords, enabled, priority, created_at, updated_at
		FROM faqs
		WHERE enabled = true
			AND deleted_at IS NULL
			AND embedding IS NULL
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.FAQ{}
	for rows.Next() {
		item, err := scanFAQ(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}
```

---

### 3. Knowledge Search Tool

**文件：** `backend/internal/agent/tools.go`

```go
type KnowledgeSearchTool struct {
	repos     *repository.Repository
	embedding *embedding.JinaEmbedding // nil if no API key
}

func NewKnowledgeSearchTool(repos *repository.Repository, embedding *embedding.JinaEmbedding) *KnowledgeSearchTool {
	return &KnowledgeSearchTool{
		repos:     repos,
		embedding: embedding,
	}
}

func (t *KnowledgeSearchTool) Name() string {
	return "knowledge_search"
}

func (t *KnowledgeSearchTool) Description() string {
	return "搜索知识库中的常见问题。适用场景：用户询问产品使用、政策规定、常见问题等。"
}

func (t *KnowledgeSearchTool) Schema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"query": {
				"type": "string",
				"description": "搜索关键词或问题描述"
			},
			"limit": {
				"type": "integer",
				"description": "返回结果数量（默认 3）"
			}
		},
		"required": ["query"]
	}`)
}

func (t *KnowledgeSearchTool) Execute(ctx context.Context, input json.RawMessage) (*ToolResult, error) {
	var req struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if err := json.Unmarshal(input, &req); err != nil {
		return &ToolResult{
			Success: false,
			Content: "抱歉，我暂时无法搜索知识库。您可以直接描述问题，我会尽力回答。",
		}, nil
	}

	if req.Limit == 0 {
		req.Limit = 3
	}

	var faqs []model.FAQ
	var method string
	var err error

	// 尝试向量搜索
	if t.embedding != nil {
		vec, vecErr := t.embedding.Embed(ctx, req.Query)
		if vecErr == nil {
			faqs, err = t.repos.SearchFAQsByVector(ctx, vec, req.Limit)
			method = "vector"
		}
	}

	// Fallback 到关键词搜索
	if len(faqs) == 0 || err != nil {
		faqs, err = t.repos.SearchFAQs(ctx, req.Query, req.Limit)
		method = "keyword"
	}

	if err != nil {
		return &ToolResult{
			Success: false,
			Content: "知识库查询失败，请稍后重试。",
		}, nil
	}

	if len(faqs) == 0 {
		return &ToolResult{
			Success: true,
			Content: fmt.Sprintf("知识库中暂时没有关于「%s」的相关内容。", req.Query),
			Data: map[string]interface{}{
				"results": []interface{}{},
				"method":  method,
			},
		}, nil
	}

	// 格式化返回
	var content strings.Builder
	content.WriteString(fmt.Sprintf("找到 %d 条相关知识：\n\n", len(faqs)))
	for i, faq := range faqs {
		content.WriteString(fmt.Sprintf("%d. %s\n%s\n\n", i+1, faq.Question, faq.Answer))
	}

	results := make([]map[string]interface{}, len(faqs))
	for i, faq := range faqs {
		results[i] = map[string]interface{}{
			"question": faq.Question,
			"answer":   faq.Answer,
		}
	}

	return &ToolResult{
		Success: true,
		Content: content.String(),
		Data: map[string]interface{}{
			"results": results,
			"method":  method,
			"count":   len(faqs),
		},
	}, nil
}
```

---

### 4. Runtime 注册 Tool

**文件：** `backend/internal/agent/runtime.go`

```go
func NewRuntime(repos *repository.Repository, aiProvider ai.Provider, embeddingClient *embedding.JinaEmbedding) *Runtime {
	return &Runtime{
		repos:            repos,
		aiProvider:       aiProvider,
		contextManager:   NewContextManager(),
		summarizer:       NewSummarizer(repos, aiProvider),
		toolRegistry:     NewToolRegistry(),
		embeddingClient:  embeddingClient,
		maxToolCalls:     3,
	}
}

func (r *Runtime) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	// 注册工具
	r.toolRegistry.Register(NewHandoffTool(r.repos, req.ConversationID))
	r.toolRegistry.Register(NewTicketTool(r.repos, req.ConversationID))
	r.toolRegistry.Register(NewKnowledgeSearchTool(r.repos, r.embeddingClient)) // ← 新增

	// ... 后续流程
}
```

---

### 5. 后台任务：批量生成 Embedding

**文件：** `backend/cmd/generate-embeddings/main.go`

```go
package main

import (
	"context"
	"log"
	"os"

	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/repository"
	"chatio-hub/backend/internal/storage"
)

func main() {
	ctx := context.Background()

	// 加载配置
	jinaAPIKey := os.Getenv("JINA_API_KEY")
	if jinaAPIKey == "" {
		log.Fatal("JINA_API_KEY is required")
	}

	dimensions := 768 // 从环境变量读取

	// 初始化
	db := storage.MustConnectDB(os.Getenv("DATABASE_URL"))
	defer db.Close()

	repos := repository.NewRepository(db, "")
	embClient := embedding.NewJinaEmbedding(jinaAPIKey, dimensions)

	// 获取未生成 embedding 的 FAQ
	faqs, err := repos.ListFAQsWithoutEmbedding(ctx, 100)
	if err != nil {
		log.Fatalf("load faqs failed: %v", err)
	}

	if len(faqs) == 0 {
		log.Println("All FAQs already have embeddings")
		return
	}

	log.Printf("Found %d FAQs without embeddings", len(faqs))

	// 批量生成
	texts := make([]string, len(faqs))
	for i, faq := range faqs {
		texts[i] = faq.Question + "\n" + faq.Answer
	}

	vectors, err := embClient.EmbedBatch(ctx, texts)
	if err != nil {
		log.Fatalf("generate embeddings failed: %v", err)
	}

	// 保存
	success := 0
	failed := 0
	for i, faq := range faqs {
		err := repos.UpdateFAQEmbedding(ctx, faq.ID, vectors[i], "jina-embeddings-v3", dimensions)
		if err != nil {
			log.Printf("update FAQ %s failed: %v", faq.ID, err)
			failed++
		} else {
			success++
		}
	}

	log.Printf("Done: %d success, %d failed", success, failed)
}
```

**运行：**
```bash
cd backend
go run ./cmd/generate-embeddings
```

---

## 实现步骤

### Phase 1: 基础设施（1 小时）

1. ✅ 修改 docker-compose.yml（pgvector 镜像）
2. ✅ 创建迁移文件（011_add_faq_embeddings.sql）
3. ✅ 添加 embedding package（jina.go）
4. ✅ 添加 pgvector-go 依赖

### Phase 2: Repository + Tool（2 小时）

5. ✅ Repository 添加 SearchFAQsByVector
6. ✅ Repository 添加 UpdateFAQEmbedding
7. ✅ 实现 KnowledgeSearchTool
8. ✅ Runtime 注册 KnowledgeSearchTool

### Phase 3: FAQ 自动生成 Embedding（1 小时）

9. ✅ Admin Service: CreateFAQ 后异步生成 embedding
10. ✅ Admin Service: UpdateFAQ 后重新生成 embedding
11. ✅ 错误处理：embedding 失败不影响 FAQ 保存

### Phase 4: 批量任务（1 小时）

12. ✅ 实现 generate-embeddings 命令
13. ✅ 为历史 FAQ 生成 embedding
14. ✅ 记录成功/失败数量

---

## Fallback 策略

### 无 JINA_API_KEY

```go
embeddingClient := (*embedding.JinaEmbedding)(nil)
if jinaKey := os.Getenv("JINA_API_KEY"); jinaKey != "" {
    embeddingClient = embedding.NewJinaEmbedding(jinaKey, 768)
}

// KnowledgeSearchTool 内部自动 fallback
// if t.embedding == nil { 使用关键词搜索 }
```

### Jina API 失败

```go
vec, err := t.embedding.Embed(ctx, req.Query)
if err != nil {
    // 自动 fallback 到关键词搜索
    faqs, _ = t.repos.SearchFAQs(ctx, req.Query, req.Limit)
    method = "keyword"
}
```

### 没有匹配结果

```go
if len(faqs) == 0 {
    return &ToolResult{
        Success: true,
        Content: "知识库中暂时没有相关内容。",
    }, nil
}
```

---

## 成本估算

**Jina API 定价：** $0.02 / 1M tokens

**场景估算：**
- 100 条 FAQ（平均 50 字/条）= ~5000 tokens = $0.0001
- 每天 1000 次查询（平均 10 字/次）= ~10000 tokens = $0.0002
- **月成本：** ~$0.01

**对比关键词搜索：** 成本增加可忽略，但召回准确率显著提升。

---

## 测试验证

### 1. 测试向量搜索

```bash
# 创建 FAQ
curl -X POST http://localhost:8080/api/admin/faqs \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{"question": "退款政策是什么？", "answer": "7天无理由退款"}'

# 等待 embedding 生成（异步）

# 测试 Agent 调用
# 用户发送："怎么退钱"
# Agent 应调用 knowledge_search tool
# 应返回"退款政策是什么？"这条 FAQ
```

### 2. 测试 Fallback

```bash
# 停掉 Jina API key
unset JINA_API_KEY

# 重启服务
# 用户发送："怎么退款"
# Agent 调用 knowledge_search
# 应 fallback 到关键词搜索
# AgentTrace 显示 method = "keyword"
```

---

## 简历包装

### 技术亮点

1. **Tool-augmented Agent** - 不是简单 RAG，而是 Agent 可调用的工具
2. **Hybrid Search** - pgvector 语义搜索 + 关键词 fallback
3. **配置化** - 支持无 API key 时自动降级
4. **Traceable** - AgentTrace 记录搜索方法（vector/keyword）
5. **异步处理** - FAQ 更新后异步生成 embedding，不阻塞主流程

### 面试说法

> "我实现了一个 Tool-augmented Agent，其中 knowledge_search 工具底层使用 pgvector 进行语义搜索。选择 pgvector 是因为项目已有 PostgreSQL，不需要额外服务，同时支持事务一致性。Embedding 使用 Jina v3，支持中英文多语言，768 维向量在性能和精度间取得平衡。
>
> 为了保证系统健壮性，我设计了完整的 fallback 策略：没有 Jina API key 时自动降级到关键词搜索，API 调用失败时也会 fallback。所有工具调用都记录在 AgentTrace 中，包括使用了哪种搜索方法，方便排查和优化。
>
> FAQ 更新时异步生成 embedding，不阻塞管理员操作。还实现了批量任务脚本，可以为历史 FAQ 补充向量。"

---

## 下一步优化（Phase 2）

不建议第一版就做，但可以作为后续方向：

1. **Reranker** - Jina Reranker 二次排序
2. **Hybrid Score** - 融合 vector + keyword 分数
3. **缓存** - 常见查询向量缓存（Redis）
4. **多模态** - 支持图片/文件 embedding
5. **Admin 可视化** - 查看 FAQ 相似度分布

---

## 关键注意事项

### ⚠️ 必须一致

```bash
EMBEDDING_DIMENSIONS=768
```

```sql
embedding vector(768)
```

```json
{"dimensions": 768}
```

三者必须完全一致！

### ⚠️ 安全

- 不要在日志里打印 JINA_API_KEY
- embedding 失败不影响 FAQ 创建
- API 调用设置 timeout（10s）

### ⚠️ 性能

- < 1000 FAQ：不建索引
- 批量生成时注意 Jina API rate limit
- 考虑加 retry 机制

---

## 总结

这个方案的核心是：

1. **不只是 RAG**，而是 **Agent Tool**
2. **完整 fallback**，没有 API key 也能用
3. **可追踪**，记录在 AgentTrace
4. **渐进式**，先用关键词，有 key 就升级

工作量：4-5 小时
成本：几乎为 0
效果：召回率显著提升
简历：可讲点很多
