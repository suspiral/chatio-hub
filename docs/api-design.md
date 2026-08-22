# ChatioHub API 与数据模型设计

**创建日期**：2026年6月9日  
**最后更新**：2026年  
**文档定位**：定义 ChatioHub MVP 的接口、数据表、Redis 结构和前后端交互契约。  
**设计原则**：先满足 Web Widget + AI 回复主链路；字段上保留来源标识，但不把 MVP 扩成全渠道客服平台。

> **注意**：本文档包含历史设计。以下功能已移除：
> - FAQ 管理（产品功能，非核心技术示范）
> - Ticket 系统（保留 HandoffTool 作为 stateful agent tool 示例）
> - API Logs（运维功能）
> 
> 当前实现的核心功能：Conversations, Knowledge, Widget Settings, AI Providers。

---

## 一、API 设计总览

API 分三类：

| 类型 | 前缀 | 使用方 | 说明 |
| --- | --- | --- | --- |
| Widget API | `/api/widget` | Web Widget | 创建会话、发送消息、拉历史、读取配置 |
| Admin API | `/api/admin` | 管理后台 | 会话、消息、Knowledge、Widget 配置、AI Provider 配置 |
| System API | `/api/system` | 健康检查/运维 | health、ready、metrics 预留 |

实时通信用 WebSocket：

```text
/ws/widget?conversation_id=xxx&visitor_id=xxx
```

统一响应格式：

```json
{
  "success": true,
  "data": {},
  "request_id": "req_abc123"
}
```

错误响应：

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "content is required"
  },
  "request_id": "req_abc123"
}
```

---

## 二、核心对象

### 2.1 Conversation

```json
{
  "id": "conv_01hxyz",
  "visitor_id": "visitor_01habc",
  "channel": "web_widget",
  "status": "open",
  "title": "咨询价格",
  "last_message_at": "2026-06-09T21:00:00Z",
  "created_at": "2026-06-09T20:58:00Z",
  "updated_at": "2026-06-09T21:00:00Z"
}
```

字段说明：

- `channel` 表示消息来源，MVP 默认 `web_widget`。
- `status` 可取 `open`、`pending`、`resolved`、`handoff`、`closed`。
- `title` 可由第一条消息截断生成。

### 2.2 Message

```json
{
  "id": "msg_01hxyz",
  "conversation_id": "conv_01hxyz",
  "sender_type": "visitor",
  "content": "你们支持私有部署吗？",
  "status": "sent",
  "reply_to_message_id": null,
  "created_at": "2026-06-09T21:00:00Z"
}
```

字段说明：

- `sender_type` 可取 `visitor`、`assistant`、`admin`、`system`。
- `reply_to_message_id` 用于记录 AI 回复对应哪条用户消息。
- `external_id` 在数据库中保存，用于前端重试幂等。

### 2.3 FAQ

```json
{
  "id": "faq_01hxyz",
  "question": "是否支持私有部署？",
  "answer": "支持，可以通过 Docker Compose 一键部署。",
  "keywords": ["私有部署", "Docker", "自托管"],
  "enabled": true,
  "created_at": "2026-06-09T21:00:00Z",
  "updated_at": "2026-06-09T21:00:00Z"
}
```

### 2.4 API Log

```json
{
  "id": "log_01hxyz",
  "conversation_id": "conv_01hxyz",
  "message_id": "msg_01hxyz",
  "provider": "openai_compatible",
  "model": "customer-service-model",
  "status": "success",
  "latency_ms": 2400,
  "input_tokens": 800,
  "output_tokens": 120,
  "error_code": null,
  "created_at": "2026-06-09T21:00:03Z"
}
```

### 2.5 AI Provider Setting

```json
{
  "id": "aip_01hxyz",
  "name": "Default Provider",
  "provider_type": "openai_compatible",
  "base_url": "https://api.example.com/v1",
  "model": "customer-service-model",
  "enabled": true,
  "timeout_seconds": 30,
  "created_at": "2026-06-09T21:00:00Z",
  "updated_at": "2026-06-09T21:00:00Z"
}
```

说明：

- `provider_type` 可取 `openai_compatible`、`custom_http`。
- `api_key` 不在响应中返回，只允许创建或更新时写入。
- 自定义 HTTP Provider 可通过 `request_template` 和 `response_path` 预留扩展。

---

## 三、Widget API

### 3.1 获取 Widget 配置

```http
GET /api/widget/config?site_key=site_xxx
```

响应：

```json
{
  "success": true,
  "data": {
    "site_key": "site_xxx",
    "welcome_message": "你好，有什么可以帮你？",
    "theme": {
      "primary_color": "#2563eb",
      "position": "bottom-right",
      "language": "zh-CN"
    },
    "features": {
      "file_upload": false,
      "human_handoff": false
    }
  },
  "request_id": "req_001"
}
```

说明：

- 前端加载 Widget 时调用。
- 后端应校验 `Origin` 是否在 allowed origins 中。

### 3.2 创建或恢复会话

```http
POST /api/widget/conversations
Content-Type: application/json
```

请求：

```json
{
  "site_key": "site_xxx",
  "visitor_id": "visitor_01habc",
  "metadata": {
    "page_url": "https://example.com/pricing",
    "user_agent": "Mozilla/5.0"
  }
}
```

响应：

```json
{
  "success": true,
  "data": {
    "conversation_id": "conv_01hxyz",
    "visitor_id": "visitor_01habc",
    "status": "open"
  },
  "request_id": "req_002"
}
```

说明：

- 如果 `visitor_id` 没传，后端可以生成一个，前端保存到 localStorage。
- MVP 可采用“一次浏览器会话一个 conversation”的简单策略。

### 3.3 发送用户消息

```http
POST /api/widget/messages
Content-Type: application/json
```

请求：

```json
{
  "site_key": "site_xxx",
  "conversation_id": "conv_01hxyz",
  "visitor_id": "visitor_01habc",
  "client_message_id": "client_msg_01",
  "content": "你们支持私有部署吗？"
}
```

响应：

```json
{
  "success": true,
  "data": {
    "message_id": "msg_01hxyz",
    "conversation_id": "conv_01hxyz",
    "status": "queued"
  },
  "request_id": "req_003"
}
```

后端行为：

1. 校验 `site_key`、`visitor_id`、`conversation_id`。
2. 用 `client_message_id` 做幂等。
3. 保存 visitor message。
4. 更新 conversation 状态为 `pending`。
5. `XADD ai.reply.requested`。
6. 立即返回，不等待模型回复。

### 3.4 获取历史消息

```http
GET /api/widget/conversations/{conversation_id}/messages?after_id=msg_xxx&limit=50
```

响应：

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "msg_01",
        "sender_type": "visitor",
        "content": "你好",
        "status": "sent",
        "created_at": "2026-06-09T21:00:00Z"
      },
      {
        "id": "msg_02",
        "sender_type": "assistant",
        "content": "你好，有什么可以帮你？",
        "status": "sent",
        "created_at": "2026-06-09T21:00:03Z"
      }
    ],
    "has_more": false
  },
  "request_id": "req_004"
}
```

说明：

- 用于打开窗口加载历史。
- 也用于 WebSocket 断线重连后的消息补偿。

---

## 四、WebSocket 事件

连接：

```text
GET /ws/widget?conversation_id=conv_01hxyz&visitor_id=visitor_01habc
```

### 4.1 服务端事件：连接成功

```json
{
  "type": "connected",
  "data": {
    "conversation_id": "conv_01hxyz"
  }
}
```

### 4.2 服务端事件：新消息

```json
{
  "type": "message.created",
  "data": {
    "id": "msg_02",
    "conversation_id": "conv_01hxyz",
    "sender_type": "assistant",
    "content": "支持，可以通过 Docker Compose 一键部署。",
    "status": "sent",
    "reply_to_message_id": "msg_01",
    "created_at": "2026-06-09T21:00:03Z"
  }
}
```

### 4.3 服务端事件：AI 处理中

```json
{
  "type": "conversation.pending",
  "data": {
    "conversation_id": "conv_01hxyz"
  }
}
```

### 4.4 服务端事件：错误

```json
{
  "type": "message.failed",
  "data": {
    "conversation_id": "conv_01hxyz",
    "reply_to_message_id": "msg_01",
    "message": "AI 回复暂时失败，请稍后再试。"
  }
}
```

### 4.5 客户端事件：心跳

```json
{
  "type": "ping",
  "data": {
    "timestamp": 1781000000
  }
}
```

服务端返回：

```json
{
  "type": "pong",
  "data": {
    "timestamp": 1781000000
  }
}
```

---

## 五、Admin API

MVP 管理端可先用简单 JWT：

```http
Authorization: Bearer <token>
```

### 5.1 登录

```http
POST /api/admin/auth/login
```

请求：

```json
{
  "email": "admin@example.com",
  "password": "password"
}
```

响应：

```json
{
  "success": true,
  "data": {
    "access_token": "jwt_token",
    "expires_in": 86400
  },
  "request_id": "req_admin_001"
}
```

### 5.2 FAQ 列表

```http
GET /api/admin/faqs?page=1&page_size=20&keyword=部署&enabled=true
```

响应：

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "faq_01",
        "question": "是否支持私有部署？",
        "answer": "支持 Docker Compose 部署。",
        "keywords": ["私有部署", "Docker"],
        "enabled": true,
        "created_at": "2026-06-09T21:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20
  },
  "request_id": "req_admin_002"
}
```

### 5.3 创建 FAQ

```http
POST /api/admin/faqs
Content-Type: application/json
```

请求：

```json
{
  "question": "是否支持私有部署？",
  "answer": "支持，可以通过 Docker Compose 一键部署。",
  "keywords": ["私有部署", "Docker", "自托管"],
  "enabled": true
}
```

响应：

```json
{
  "success": true,
  "data": {
    "id": "faq_01"
  },
  "request_id": "req_admin_003"
}
```

### 5.4 更新 FAQ

```http
PUT /api/admin/faqs/{faq_id}
```

### 5.5 删除 FAQ

```http
DELETE /api/admin/faqs/{faq_id}
```

MVP 可做软删除：

```text
deleted_at IS NOT NULL
```

### 5.6 会话列表

```http
GET /api/admin/conversations?page=1&page_size=20&status=open&keyword=价格
```

响应：

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "conv_01",
        "visitor_id": "visitor_01",
        "channel": "web_widget",
        "status": "open",
        "title": "咨询价格",
        "last_message": "你们支持私有部署吗？",
        "last_message_at": "2026-06-09T21:00:00Z",
        "created_at": "2026-06-09T20:58:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20
  },
  "request_id": "req_admin_004"
}
```

### 5.7 会话消息

```http
GET /api/admin/conversations/{conversation_id}/messages
```

### 5.8 更新会话状态

```http
PATCH /api/admin/conversations/{conversation_id}
```

请求：

```json
{
  "status": "resolved"
}
```

### 5.9 AI 调用日志

```http
GET /api/admin/api-logs?page=1&page_size=20&conversation_id=conv_01&status=failed
```

响应字段：

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "log_01",
        "conversation_id": "conv_01",
        "message_id": "msg_01",
        "provider": "openai_compatible",
        "model": "customer-service-model",
        "status": "success",
        "latency_ms": 2400,
        "input_tokens": 800,
        "output_tokens": 120,
        "error_code": null,
        "created_at": "2026-06-09T21:00:03Z"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20
  },
  "request_id": "req_admin_005"
}
```

### 5.10 Widget 配置

```http
GET /api/admin/widget-settings
PUT /api/admin/widget-settings
```

更新请求：

```json
{
  "site_name": "ChatioHub Demo",
  "welcome_message": "你好，有什么可以帮你？",
  "primary_color": "#2563eb",
  "position": "bottom-right",
  "language": "zh-CN",
  "allowed_origins": ["https://example.com"]
}
```

### 5.11 AI Provider 配置

```http
GET /api/admin/ai-provider-settings
PUT /api/admin/ai-provider-settings
```

OpenAI-compatible 更新请求：

```json
{
  "name": "Default Provider",
  "provider_type": "openai_compatible",
  "base_url": "https://api.example.com/v1",
  "api_key": "sk_xxx",
  "model": "customer-service-model",
  "timeout_seconds": 30,
  "enabled": true
}
```

自定义 HTTP Provider 预留请求：

```json
{
  "name": "Internal Model Gateway",
  "provider_type": "custom_http",
  "base_url": "https://llm.internal.example.com/generate",
  "headers": {
    "Authorization": "Bearer ${API_KEY}"
  },
  "request_template": {
    "prompt": "{{prompt}}",
    "history": "{{messages}}"
  },
  "response_path": "data.answer",
  "timeout_seconds": 30,
  "enabled": true
}
```

说明：

- MVP 可以优先实现 `openai_compatible`。
- `custom_http` 的字段先进入数据库设计，后续再完善模板渲染和响应解析。
- `api_key` 应加密保存，接口响应不能返回明文。

---

## 六、System API

### 6.1 健康检查

```http
GET /api/system/health
```

响应：

```json
{
  "success": true,
  "data": {
    "status": "ok",
    "version": "0.1.0"
  },
  "request_id": "req_health_001"
}
```

### 6.2 就绪检查

```http
GET /api/system/ready
```

检查：

- PostgreSQL 连接。
- Redis 连接。
- AI Provider 是否配置。

---

## 七、数据库表设计

### 7.1 conversations

```sql
CREATE TABLE conversations (
    id UUID PRIMARY KEY,
    visitor_id VARCHAR(64) NOT NULL,
    channel VARCHAR(32) NOT NULL DEFAULT 'web_widget',
    status VARCHAR(32) NOT NULL DEFAULT 'open',
    title VARCHAR(255),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_message_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_conversations_visitor_id ON conversations(visitor_id);
CREATE INDEX idx_conversations_status ON conversations(status);
CREATE INDEX idx_conversations_last_message_at ON conversations(last_message_at DESC);
```

### 7.2 messages

```sql
CREATE TABLE messages (
    id UUID PRIMARY KEY,
    conversation_id UUID NOT NULL REFERENCES conversations(id),
    sender_type VARCHAR(32) NOT NULL,
    content TEXT NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'sent',
    external_id VARCHAR(128),
    reply_to_message_id UUID REFERENCES messages(id),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_messages_conversation_created ON messages(conversation_id, created_at);
CREATE UNIQUE INDEX uq_messages_external_id
    ON messages(conversation_id, external_id)
    WHERE external_id IS NOT NULL;
CREATE INDEX idx_messages_reply_to ON messages(reply_to_message_id);
```

### 7.3 faqs

```sql
CREATE TABLE faqs (
    id UUID PRIMARY KEY,
    question TEXT NOT NULL,
    answer TEXT NOT NULL,
    keywords TEXT[] NOT NULL DEFAULT '{}',
    enabled BOOLEAN NOT NULL DEFAULT true,
    priority INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_faqs_enabled ON faqs(enabled);
CREATE INDEX idx_faqs_keywords ON faqs USING GIN(keywords);
```

MVP FAQ 检索：

```sql
SELECT *
FROM faqs
WHERE enabled = true
  AND deleted_at IS NULL
  AND (
    question ILIKE '%' || $1 || '%'
    OR answer ILIKE '%' || $1 || '%'
    OR $1 = ANY(keywords)
  )
ORDER BY priority DESC, updated_at DESC
LIMIT 3;
```

### 7.4 api_logs

```sql
CREATE TABLE api_logs (
    id UUID PRIMARY KEY,
    conversation_id UUID REFERENCES conversations(id),
    message_id UUID REFERENCES messages(id),
    provider VARCHAR(64) NOT NULL,
    model VARCHAR(128) NOT NULL,
    status VARCHAR(32) NOT NULL,
    latency_ms INT,
    input_tokens INT,
    output_tokens INT,
    request_summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    response_summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_code VARCHAR(128),
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_api_logs_conversation ON api_logs(conversation_id);
CREATE INDEX idx_api_logs_status ON api_logs(status);
CREATE INDEX idx_api_logs_created ON api_logs(created_at DESC);
```

### 7.5 widget_settings

```sql
CREATE TABLE widget_settings (
    id UUID PRIMARY KEY,
    site_key VARCHAR(64) NOT NULL UNIQUE,
    site_name VARCHAR(128) NOT NULL,
    welcome_message TEXT NOT NULL,
    primary_color VARCHAR(32) NOT NULL DEFAULT '#2563eb',
    position VARCHAR(32) NOT NULL DEFAULT 'bottom-right',
    language VARCHAR(16) NOT NULL DEFAULT 'zh-CN',
    allowed_origins TEXT[] NOT NULL DEFAULT '{}',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### 7.6 admin_users

```sql
CREATE TABLE admin_users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(128),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);
```

### 7.7 ai_provider_settings

```sql
CREATE TABLE ai_provider_settings (
    id UUID PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    provider_type VARCHAR(64) NOT NULL,
    base_url TEXT NOT NULL,
    api_key_encrypted TEXT,
    model VARCHAR(128),
    headers JSONB NOT NULL DEFAULT '{}'::jsonb,
    request_template JSONB NOT NULL DEFAULT '{}'::jsonb,
    response_path VARCHAR(255),
    timeout_seconds INT NOT NULL DEFAULT 30,
    enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ai_provider_settings_enabled ON ai_provider_settings(enabled);
```

MVP 简化：

- 只允许一条启用配置。
- `provider_type = 'openai_compatible'` 先跑通。
- `custom_http` 字段先保留，不强行实现完整模板能力。

---

## 八、Redis 设计

### 8.1 AI 任务 Stream

```text
ai.reply.requested
```

消息：

```json
{
  "task_id": "task_01",
  "conversation_id": "conv_01",
  "message_id": "msg_01",
  "retry_count": "0",
  "created_at": "2026-06-09T21:00:00Z"
}
```

Consumer group：

```text
ai-workers
```

失败队列预留：

```text
ai.reply.failed
```

### 8.2 上下文缓存

```text
conversation:context:{conversation_id}
```

值：

```json
[
  {"role": "user", "content": "你好"},
  {"role": "assistant", "content": "你好，有什么可以帮你？"}
]
```

策略：

- 最多保存最近 20 轮。
- TTL 24 小时。
- 数据库是最终真实来源，Redis 丢失后可从 messages 表重建。

### 8.3 幂等 Key

```text
idempotency:message:{client_message_id}
```

值：

```json
{
  "message_id": "msg_01",
  "conversation_id": "conv_01"
}
```

TTL：24 小时。

### 8.4 限流 Key

```text
rate_limit:visitor:{visitor_id}
```

MVP 策略：

- 每个 visitor 每分钟最多 10 条消息。
- 超过返回 `RATE_LIMITED`。

---

## 九、错误码

| code | HTTP 状态 | 场景 |
| --- | --- | --- |
| `VALIDATION_ERROR` | 400 | 参数缺失或格式错误 |
| `UNAUTHORIZED` | 401 | admin token 无效 |
| `FORBIDDEN` | 403 | origin 不允许或权限不足 |
| `NOT_FOUND` | 404 | 资源不存在 |
| `CONFLICT` | 409 | 幂等冲突或状态冲突 |
| `RATE_LIMITED` | 429 | 触发限流 |
| `AI_PROVIDER_ERROR` | 502 | 模型 API 调用失败 |
| `INTERNAL_ERROR` | 500 | 未预期错误 |

---

## 十、状态枚举

### 10.1 conversation.status

```text
open
pending
resolved
handoff
closed
```

### 10.2 message.sender_type

```text
visitor
assistant
admin
system
```

### 10.3 message.status

```text
sent
failed
```

### 10.4 api_logs.status

```text
success
failed
timeout
```

---

## 十一、Prompt 组装输入

Worker 调用 AI Provider 前准备：

```json
{
  "system_prompt": "你是网站客服助手，回答要简洁、准确、礼貌。",
  "faq_context": [
    {
      "question": "是否支持私有部署？",
      "answer": "支持 Docker Compose 部署。"
    }
  ],
  "conversation_history": [
    {"role": "user", "content": "你们支持私有部署吗？"}
  ],
  "current_message": "你们支持私有部署吗？"
}
```

规则：

- FAQ 最多 3 条。
- 历史消息最多最近 20 轮。
- 不把完整 API key、敏感 metadata 放入 prompt。
- 如果 FAQ 无匹配，要求模型明确“不确定时建议联系人工”。

---

## 十二、MVP 验收接口清单

Widget：

- [ ] `GET /api/widget/config`
- [ ] `POST /api/widget/conversations`
- [ ] `POST /api/widget/messages`
- [ ] `GET /api/widget/conversations/{id}/messages`
- [ ] `GET /ws/widget`

Admin：

- [ ] `POST /api/admin/auth/login`
- [ ] `GET /api/admin/faqs`
- [ ] `POST /api/admin/faqs`
- [ ] `PUT /api/admin/faqs/{id}`
- [ ] `DELETE /api/admin/faqs/{id}`
- [ ] `GET /api/admin/conversations`
- [ ] `GET /api/admin/conversations/{id}/messages`
- [ ] `PATCH /api/admin/conversations/{id}`
- [ ] `GET /api/admin/api-logs`
- [ ] `GET /api/admin/widget-settings`
- [ ] `PUT /api/admin/widget-settings`
- [ ] `GET /api/admin/ai-provider-settings`
- [ ] `PUT /api/admin/ai-provider-settings`

System：

- [ ] `GET /api/system/health`
- [ ] `GET /api/system/ready`

---

## 十三、Q&A

### Q1：数据库表为什么这么设计？

A：MVP 核心对象是 conversation、message、FAQ、API log、widget setting 和 AI provider setting。conversation 管状态和访客，message 存用户和 AI 的每条消息，FAQ 是 AI 回复的知识来源，api_logs 用来追踪模型调用成本、耗时和失败原因，AI provider setting 用来支持用户自定义模型接口。`channel` 字段只是来源标识，MVP 默认 `web_widget`。

### Q2：怎么保证消息不重复处理？

A：前端发送消息时生成 `client_message_id`，后端用 Redis 幂等 key 和数据库唯一索引保证重复请求返回同一条 message。Worker 处理 AI 回复前会检查是否已经存在 `reply_to_message_id` 对应的 assistant message，避免重复回复。

### Q3：WebSocket 断了怎么办？

A：WebSocket 只负责实时推送，不作为唯一消息来源。前端重连后调用历史消息接口，带上 last seen message id，把断线期间漏掉的消息补回来。

---

**文档版本**：v1.0  
**最后更新**：2026年6月9日
