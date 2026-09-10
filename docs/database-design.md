# ChatioHub 数据库设计文档

> 版本：v0.1.0  
> 更新时间：2026-09-02  
> 数据库：PostgreSQL 16 + pgvector

---

## 📋 目录

1. [概览](#概览)
2. [核心表设计](#核心表设计)
3. [知识库表设计](#知识库表设计)
4. [人工接管表设计](#人工接管表设计)
5. [配置表设计](#配置表设计)
6. [索引策略](#索引策略)
7. [约束与幂等性](#约束与幂等性)
8. [扩展功能](#扩展功能)

---

## 概览

### 设计原则

- **Code-first Migration**：所有表结构定义在 `backend/internal/repository/repository.go` 的 `Migrate()` 方法中
- **幂等性优先**：通过唯一索引和 `ON CONFLICT` 确保分布式场景下的数据一致性
- **软删除**：核心表支持 `deleted_at` 字段，保留历史数据
- **JSONB 灵活扩展**：`metadata` 字段用于存储非结构化扩展信息
- **向量检索**：使用 pgvector 扩展 + HNSW 索引实现高性能 RAG

### ER 关系概览

```
conversations (会话)
    ├─── messages (消息)
    ├─── handoff_events (人工接管事件)
    └─── site_key → widget_settings (Widget 配置)

documents (文档)
    └─── knowledge_chunks (知识块 + 向量)

ai_provider_settings (AI 提供商配置)
```

---

## 核心表设计

### 1. `conversations` - 会话表

**用途**：记录 Widget 访客与 AI 的对话会话

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | TEXT | PRIMARY KEY | 会话唯一标识，格式：`conv_<ulid>` |
| `visitor_id` | TEXT | NOT NULL | 访客标识（来自浏览器 localStorage） |
| `site_key` | TEXT | NOT NULL, DEFAULT 'site_demo' | 关联的 Widget 站点 |
| `channel` | TEXT | NOT NULL, DEFAULT 'web_widget' | 渠道类型（预留多渠道扩展） |
| `status` | TEXT | NOT NULL, DEFAULT 'open' | 会话状态：`open`/`closed`/`resolved` |
| `title` | TEXT | NOT NULL, DEFAULT '' | 会话标题（自动生成或手动设置） |
| `assigned_to` | TEXT | | 人工客服 ID（人工接管后分配） |
| `handoff_requested_at` | TIMESTAMPTZ | | 转人工请求时间 |
| `handoff_reason` | TEXT | | 转人工原因 |
| `metadata` | JSONB | NOT NULL, DEFAULT '{}' | 扩展字段 |
| `last_message_at` | TIMESTAMPTZ | | 最后一条消息时间 |
| `created_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 更新时间 |
| `deleted_at` | TIMESTAMPTZ | | 软删除时间 |

**索引**：
- `idx_conversations_visitor_id`：按访客查询会话列表
- `idx_conversations_site_key`：按站点过滤
- `idx_conversations_status`：按状态筛选
- `idx_conversations_last_message_at`：按最后消息时间排序（DESC）

---

### 2. `messages` - 消息表

**用途**：存储会话中的所有消息（访客、AI、人工客服）

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | TEXT | PRIMARY KEY | 消息唯一标识，格式：`msg_<ulid>` |
| `conversation_id` | TEXT | NOT NULL, FK → conversations(id) | 所属会话 |
| `sender_type` | TEXT | NOT NULL | 发送者类型：`visitor`/`assistant`/`agent` |
| `content` | TEXT | NOT NULL | 消息内容（Markdown 格式） |
| `status` | TEXT | NOT NULL, DEFAULT 'sent' | 消息状态：`sent`/`failed`/`pending` |
| `external_id` | TEXT | | 外部系统消息 ID（幂等性去重） |
| `reply_to_message_id` | TEXT | FK → messages(id) | 回复的消息 ID（用于上下文关联） |
| `metadata` | JSONB | NOT NULL, DEFAULT '{}' | 扩展字段（如工具调用轨迹、引用文档） |
| `created_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 更新时间 |
| `deleted_at` | TIMESTAMPTZ | | 软删除时间 |

**索引**：
- `idx_messages_conversation_created`：`(conversation_id, created_at)` 按会话查询消息列表
- `idx_messages_conversation_cursor`：`(conversation_id, created_at, id) WHERE deleted_at IS NULL` 游标分页
- `idx_messages_reply_to`：`(reply_to_message_id)` 快速查找回复链

**唯一约束**：
- `uq_messages_external_id`：`(conversation_id, external_id) WHERE external_id IS NOT NULL` 防止外部消息重复
- `uq_messages_assistant_reply`：`(reply_to_message_id) WHERE sender_type = 'assistant' AND reply_to_message_id IS NOT NULL`  
  **核心幂等性保证**：每条用户消息最多只有一条 AI 回复

---

## 知识库表设计

### 3. `documents` - 文档表

**用途**：管理上传的知识库文档

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | TEXT | PRIMARY KEY | 文档唯一标识，格式：`doc_<ulid>` |
| `title` | TEXT | NOT NULL | 文档标题 |
| `source_type` | TEXT | NOT NULL, DEFAULT 'manual' | 来源类型：`manual`/`url`/`api` |
| `source_url` | TEXT | NOT NULL, DEFAULT '' | 来源 URL（网页抓取时使用） |
| `content` | TEXT | NOT NULL, DEFAULT '' | 原始文档内容 |
| `status` | TEXT | NOT NULL, DEFAULT 'indexing' | 状态：`indexing`/`ready`/`failed` |
| `chunk_count` | INT | NOT NULL, DEFAULT 0 | 分块数量 |
| `error` | TEXT | NOT NULL, DEFAULT '' | 索引失败错误信息 |
| `created_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 更新时间 |

**索引**：
- `idx_documents_status`：按状态过滤文档列表

---

### 4. `knowledge_chunks` - 知识块表

**用途**：文档分块后的向量化存储，支持 Hybrid RAG

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | TEXT | PRIMARY KEY | 知识块唯一标识，格式：`chunk_<ulid>` |
| `document_id` | TEXT | NOT NULL, FK → documents(id) ON DELETE CASCADE | 所属文档 |
| `content` | TEXT | NOT NULL | 块内容（最多 512 tokens） |
| `chunk_index` | INT | NOT NULL | 块在文档中的序号（从 0 开始） |
| `token_count` | INT | NOT NULL, DEFAULT 0 | Token 数量 |
| `heading_path` | TEXT[] | NOT NULL, DEFAULT '{}' | 标题层级路径（用于上下文展示） |
| `embedding` | vector(768) | | 向量表示（使用 pgvector 扩展） |
| `embedding_model` | TEXT | | 使用的 Embedding 模型名称 |
| `embedding_dimensions` | INT | | 向量维度（768 for text-embedding-v4） |
| `created_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 创建时间 |

**索引**：
- `idx_knowledge_chunks_document`：`(document_id)` 按文档查询所有块
- `idx_knowledge_chunks_embedding`：**HNSW 向量索引** `USING hnsw (embedding vector_cosine_ops)`  
  支持高性能余弦相似度搜索，查询复杂度 O(log n)

**重要说明**：
- `embedding` 列的维度（768）必须与配置的 Embedding 模型一致
- 切换模型需要 `ALTER COLUMN` 并重建索引

---

## 人工接管表设计

### 5. `handoff_events` - 人工接管事件表

**用途**：记录 AI 转人工的请求和处理流程

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | TEXT | PRIMARY KEY | 事件唯一标识，格式：`handoff_<ulid>` |
| `conversation_id` | TEXT | NOT NULL, FK → conversations(id) ON DELETE CASCADE | 所属会话 |
| `requested_by` | TEXT | NOT NULL | 请求发起者：`assistant`/`visitor`/`agent` |
| `reason` | TEXT | | 转人工原因 |
| `assigned_to` | TEXT | | 分配给的客服 ID |
| `status` | TEXT | NOT NULL, DEFAULT 'requested' | 状态：`requested`/`assigned`/`resolved`/`cancelled` |
| `created_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 更新时间 |

**索引**：
- `idx_handoff_events_conversation`：`(conversation_id)` 按会话查询接管事件
- `idx_handoff_events_status`：`(status)` 按状态过滤待处理事件

---

## 配置表设计

### 6. `widget_settings` - Widget 配置表

**用途**：多站点 Widget 配置管理

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | TEXT | PRIMARY KEY | 配置唯一标识 |
| `site_key` | TEXT | NOT NULL, UNIQUE | 站点唯一键（用于 Widget 接入） |
| `site_name` | TEXT | NOT NULL | 站点名称 |
| `welcome_message` | TEXT | NOT NULL | 欢迎语 |
| `rotating_text` | TEXT | NOT NULL, DEFAULT '' | 轮播文案（JSON 数组） |
| `primary_color` | TEXT | NOT NULL, DEFAULT '#18181b' | 主题色 |
| `position` | TEXT | NOT NULL, DEFAULT 'bottom-right' | 位置：`bottom-right`/`bottom-left` |
| `launcher_style` | TEXT | NOT NULL, DEFAULT 'pill' | 启动器样式：`pill`/`circle` |
| `language` | TEXT | NOT NULL, DEFAULT 'zh-CN' | 语言 |
| `allowed_origins` | TEXT[] | NOT NULL, DEFAULT '{}' | 允许的域名白名单 |
| `appearance` | JSONB | | 自定义外观配置 |
| `metadata` | JSONB | NOT NULL, DEFAULT '{}' | 扩展字段 |
| `created_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 更新时间 |

---

### 7. `ai_provider_settings` - AI 提供商配置表

**用途**：多 AI 模型配置与切换

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | TEXT | PRIMARY KEY | 配置唯一标识 |
| `name` | TEXT | NOT NULL | 提供商名称（如 "DeepSeek Chat"） |
| `provider_type` | TEXT | NOT NULL | 提供商类型：`openai`/`dashscope`/`custom` |
| `base_url` | TEXT | NOT NULL, DEFAULT '' | API 基础 URL |
| `api_key_encrypted` | TEXT | NOT NULL, DEFAULT '' | 加密后的 API Key |
| `model` | TEXT | NOT NULL, DEFAULT '' | 模型名称（如 `deepseek-v4-flash`） |
| `headers` | JSONB | NOT NULL, DEFAULT '{}' | 自定义请求头 |
| `request_template` | JSONB | NOT NULL, DEFAULT '{}' | 请求体模板 |
| `response_path` | TEXT | NOT NULL, DEFAULT '' | 响应解析路径 |
| `timeout_seconds` | INT | NOT NULL, DEFAULT 30 | 请求超时时间 |
| `enabled` | BOOLEAN | NOT NULL, DEFAULT true | 是否启用 |
| `is_default` | BOOLEAN | NOT NULL, DEFAULT false | 是否为默认提供商 |
| `created_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() | 更新时间 |

**索引**：
- `idx_ai_provider_settings_enabled`：`(enabled)` 快速过滤可用提供商

---

## 索引策略

### 查询场景与索引对应

| 查询场景 | 索引 | 说明 |
|----------|------|------|
| 按访客查询会话列表 | `idx_conversations_visitor_id` | 支持 `WHERE visitor_id = ?` |
| 按站点过滤会话 | `idx_conversations_site_key` | 支持 `WHERE site_key = ?` |
| 按状态筛选会话 | `idx_conversations_status` | 支持 `WHERE status = 'open'` |
| 会话列表按时间排序 | `idx_conversations_last_message_at` | 支持 `ORDER BY last_message_at DESC` |
| 查询会话消息列表 | `idx_messages_conversation_created` | 支持 `WHERE conversation_id = ? ORDER BY created_at` |
| 游标分页查询消息 | `idx_messages_conversation_cursor` | 部分索引（排除已删除），支持 Keyset Pagination |
| 查找回复链 | `idx_messages_reply_to` | 支持 `WHERE reply_to_message_id = ?` |
| 向量相似度搜索 | `idx_knowledge_chunks_embedding` | HNSW 索引，支持 `ORDER BY embedding <=> $1` |
| 查询文档的所有块 | `idx_knowledge_chunks_document` | 支持 `WHERE document_id = ?` |

### HNSW 向量索引详解

```sql
CREATE INDEX idx_knowledge_chunks_embedding 
ON knowledge_chunks USING hnsw (embedding vector_cosine_ops);
```

**技术特性**：
- **算法**：Hierarchical Navigable Small World（分层导航小世界图）
- **复杂度**：O(log n) 查询时间，适合百万级数据
- **距离度量**：`vector_cosine_ops` 使用余弦距离（1 - cosine_similarity）
- **查询示例**：
  ```sql
  SELECT id, content, embedding <=> $1::vector AS distance
  FROM knowledge_chunks
  WHERE embedding <=> $1::vector < 0.5  -- 阈值过滤
  ORDER BY embedding <=> $1::vector
  LIMIT 10;
  ```

---

## 约束与幂等性

### 1. 消息幂等性约束

```sql
-- 防止外部消息重复插入
CREATE UNIQUE INDEX uq_messages_external_id 
ON messages(conversation_id, external_id) 
WHERE external_id IS NOT NULL;

-- 防止 Worker 重复生成 AI 回复（核心）
CREATE UNIQUE INDEX uq_messages_assistant_reply 
ON messages(reply_to_message_id) 
WHERE sender_type = 'assistant' AND reply_to_message_id IS NOT NULL;
```

### 2. 配置唯一性约束

```sql
-- Widget 站点键全局唯一
ALTER TABLE widget_settings ADD CONSTRAINT widget_settings_site_key_key UNIQUE (site_key);
```

### 3. 外键级联删除

```sql
-- 删除会话时自动删除所有接管事件
FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE

-- 删除文档时自动删除所有知识块
FOREIGN KEY (document_id) REFERENCES documents(id) ON DELETE CASCADE
```

---

## 扩展功能

### 1. pgvector 扩展

```sql
CREATE EXTENSION IF NOT EXISTS vector;
```

**用途**：
- 支持向量类型 `vector(N)`
- 提供余弦距离运算符 `<=>`
- 支持 HNSW/IVFFlat 索引

### 2. Migration 锁机制

```go
// repository.go Migrate() 方法
tx.Exec("SELECT pg_advisory_xact_lock(42424201)")
```

**用途**：
- 确保多个 server/worker 同时启动时，只有一个进程执行 Migration
- 事务级锁（`xact`），事务结束自动释放

---

## 最佳实践

### 1. 查询优化

```go
// ✅ 使用索引覆盖的查询
db.Where("conversation_id = ? AND deleted_at IS NULL", convID).
   Order("created_at ASC").Find(&messages)

// ❌ 避免全表扫描
db.Where("content LIKE ?", "%关键词%").Find(&messages)  // 用 BM25 代替
```

### 2. 事务使用

```go
// ✅ 多表关联写入必须使用事务
tx := r.db.Begin()
tx.Create(&conversation)
tx.Create(&message)
tx.Commit()

// ✅ 幂等性写入利用 ON CONFLICT
tx.Exec(`
  INSERT INTO messages (...) VALUES (...)
  ON CONFLICT (reply_to_message_id) WHERE sender_type = 'assistant'
  DO NOTHING RETURNING *
`)
```

### 3. 索引维护

```bash
# 定期检查索引使用情况
SELECT schemaname, tablename, indexname, idx_scan, idx_tup_read
FROM pg_stat_user_indexes
WHERE idx_scan = 0;

# 重建 HNSW 索引（切换 Embedding 模型后）
REINDEX INDEX idx_knowledge_chunks_embedding;
```

---

## 数据库连接信息

**本地开发环境**：

```bash
Host: localhost (容器内: postgres)
Port: 5432
Database: chatio_hub
User: chatio
Password: chatio
```

**Adminer 访问**：http://localhost:8081

---

## 相关文件

- **Schema 定义**：`backend/internal/repository/repository.go` (Migrate 方法)
- **CRUD 操作**：`backend/internal/repository/repository.go`
- **知识库操作**：`backend/internal/repository/knowledge.go`
- **模型定义**：`backend/internal/model/*.go`

---

**版权所有 © 2026 ChatioHub**
