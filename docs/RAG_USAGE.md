# RAG 功能使用说明

## 完成内容

✅ **pgvector 集成** - PostgreSQL 向量扩展  
✅ **Jina Embeddings** - 768维向量生成  
✅ **knowledge_search Tool** - AI 可调用的知识库搜索工具  
✅ **自动向量化** - FAQ 创建/更新时自动生成 embedding  
✅ **Fallback 机制** - 没有 API key 时自动降级到关键词搜索

---

## 快速开始

### 1. 配置环境变量

在项目根目录创建 `.env` 文件（或在 docker-compose.yml 中配置）：

```bash
# 必需：Jina API Key
JINA_API_KEY=jina_xxxxxxxxxxxxx

# 可选：embedding 配置（默认值）
EMBEDDING_MODEL=jina-embeddings-v3
EMBEDDING_DIMENSIONS=768
```

**获取 Jina API Key:**
1. 访问 https://jina.ai/
2. 注册/登录
3. 进入 API Keys 页面
4. 创建新的 API Key

### 2. 启动服务

```bash
# 重启容器（会自动运行迁移）
docker compose down
docker compose up -d --build

# 查看日志
docker compose logs -f backend worker
```

### 3. 测试

**创建 FAQ（会自动生成 embedding）:**

```bash
curl -X POST http://localhost:8080/api/admin/faqs \
  -H "Authorization: Bearer dev-admin-token" \
  -H "Content-Type: application/json" \
  -d '{
    "question": "退款政策是什么？",
    "answer": "我们支持7天无理由退款，退款将在3-5个工作日内到账。",
    "keywords": ["退款", "refund"],
    "enabled": true,
    "priority": 1
  }'
```

**为历史 FAQ 批量生成 embedding:**

```bash
# 进入容器
docker compose exec backend /bin/sh

# 运行批量生成（需要设置 JINA_API_KEY）
JINA_API_KEY=jina_xxx go run ./cmd/generate-embeddings/main.go
```

**触发 AI 调用 knowledge_search tool:**

通过 Widget 发送消息：
```
用户: "你们的退款政策是怎样的？"

AI 工作流程：
1. 第一次 LLM 调用：识别需要查询知识库 → tool_call: knowledge_search
2. 执行 knowledge_search：向量搜索 → 返回最相关的 3 条 FAQ
3. 第二次 LLM 调用：基于工具结果生成最终回复
4. 返回给用户
```

---

## 工作原理

### FAQ 创建流程

```
Admin 创建 FAQ
  ↓
保存到数据库（question, answer, keywords...）
  ↓
异步生成 embedding（如果有 JINA_API_KEY）
  ↓
调用 Jina API: text → vector(768)
  ↓
更新 faqs.embedding
```

### AI 对话流程（完整 Agent 闭环）

```
用户: "退款怎么办理？"
  ↓
Agent Runtime
  ↓
第一次 LLM 调用（带 tools）
  ↓
AI 判断：需要查询知识库
  ↓
返回 tool_call: knowledge_search(query="退款怎么办理")
  ↓
执行 knowledge_search tool
  ├─ 生成查询向量 (如果有 JINA_API_KEY)
  ├─ pgvector 向量相似度搜索
  │   SELECT * FROM faqs
  │   WHERE embedding IS NOT NULL
  │   ORDER BY embedding <=> query_vector
  │   LIMIT 3
  └─ 返回最相关的 3 条 FAQ
  ↓
第二次 LLM 调用
  ├─ history: 原始对话历史
  ├─ 新消息: "查询结果：[Tool: knowledge_search] Q1:... A1:... Q2:..."
  └─ 不带 tools（防止无限循环）
  ↓
AI 基于工具结果生成最终回复
  ↓
返回给用户
```

---

## Fallback 机制

### 场景 1：没有 JINA_API_KEY

```bash
# 不设置 JINA_API_KEY
docker compose up -d

# FAQ 创建成功，但不生成 embedding
# knowledge_search tool 自动使用关键词搜索（ILIKE）
```

### 场景 2：Jina API 调用失败

```
FAQ 创建 → embedding 生成失败 → 记录日志但不影响 FAQ 创建
知识搜索 → 向量搜索失败 → 自动降级到关键词搜索
```

---

## 数据库变化

### 新增字段

```sql
ALTER TABLE faqs ADD COLUMN embedding vector(768);
ALTER TABLE faqs ADD COLUMN embedding_model TEXT;
ALTER TABLE faqs ADD COLUMN embedding_dimensions INT;
ALTER TABLE faqs ADD COLUMN embedding_updated_at TIMESTAMPTZ;
```

### 查看 embedding 状态

```sql
-- 检查有多少 FAQ 已生成 embedding
SELECT 
  COUNT(*) FILTER (WHERE embedding IS NOT NULL) as with_embedding,
  COUNT(*) FILTER (WHERE embedding IS NULL) as without_embedding,
  COUNT(*) as total
FROM faqs WHERE deleted_at IS NULL;

-- 查看最近生成的 embedding
SELECT id, question, embedding_model, embedding_updated_at
FROM faqs
WHERE embedding IS NOT NULL
ORDER BY embedding_updated_at DESC
LIMIT 10;
```

---

## 性能和成本

### Jina API 定价

- **Free tier**: 1M tokens/month
- **Pay-as-you-go**: $0.02 / 1M tokens

### 使用估算

```
100 条 FAQ（平均 50 字）:
- 初始化：~5000 tokens = $0.0001
- 每天 1000 次查询：~50000 tokens = $0.001
- 每月成本：~$0.03
```

### pgvector 性能

- **< 1000 FAQ**: 无需索引，扫描全表 < 10ms
- **1000+ FAQ**: 建议创建 HNSW 索引
- **10000+ FAQ**: 考虑 IVFFlat 索引 + 参数调优

---

## 故障排查

### 1. embedding 没有生成

```bash
# 检查日志
docker compose logs backend | grep "generate faq embedding"
docker compose logs worker | grep "generate faq embedding"

# 可能原因：
# - JINA_API_KEY 未设置或无效
# - Jina API 网络问题
# - API 配额用完
```

### 2. 向量搜索不工作

```bash
# 检查 FAQ 是否有 embedding
docker compose exec postgres psql -U chatio -d chatio_hub -c \
  "SELECT COUNT(*) FROM faqs WHERE embedding IS NOT NULL;"

# 如果返回 0，说明没有生成 embedding
# 检查 JINA_API_KEY 是否正确设置
```

### 3. pgvector 扩展未安装

```bash
# 进入容器检查
docker compose exec postgres psql -U chatio -d chatio_hub -c \
  "SELECT * FROM pg_extension WHERE extname = 'vector';"

# 如果返回空，手动创建
docker compose exec postgres psql -U chatio -d chatio_hub -c \
  "CREATE EXTENSION vector;"
```

---

## 下一步优化

### Phase 2（可选）

1. **创建向量索引**（FAQ > 1000 条时）
   ```sql
   CREATE INDEX faqs_embedding_idx ON faqs 
   USING hnsw (embedding vector_cosine_ops);
   ```

2. **Reranker**（精度优化）
   - 第一阶段：向量召回 top 10
   - 第二阶段：Jina Reranker 重排序 → top 3

3. **Admin 可视化**
   - FAQ 详情页显示 embedding 状态
   - 显示相似 FAQ 推荐
   - 搜索效果测试工具

4. **Agent Trace 记录**
   - 记录每次工具调用的输入输出
   - 可追踪 RAG 召回的 FAQ
   - 分析工具调用成功率

---

## 简历说法

> "实现了基于 pgvector 和 Jina Embeddings 的 RAG 系统。将 FAQ 从关键词匹配升级为语义搜索，准确率显著提升。设计了 Tool-augmented Agent 架构，AI 可主动调用 knowledge_search 工具获取相关知识，支持向量搜索自动 fallback 到关键词搜索，确保系统健壮性。FAQ 创建时异步生成 768维向量，查询时使用余弦相似度检索 top-K 结果。"

**技术关键词:**
- RAG (Retrieval-Augmented Generation)
- pgvector (PostgreSQL vector extension)
- Semantic Search (语义搜索)
- Embedding (向量化)
- Tool Calling (工具调用)
- Hybrid Search (混合搜索)
- Fallback Strategy (降级策略)
