# ChatioHub 架构设计

**创建日期**：2026年6月9日  
**文档定位**：说明 ChatioHub MVP 的系统边界、模块拆分、核心流程和扩展约束。  
**MVP 范围**：Web Widget、AI 回复、FAQ 知识库、会话管理、管理后台、Docker Compose 部署。  
**重要约束**：`Hub` 表示 Web 客服场景下的统一 AI 会话工作中心，不表示 MVP 要做全渠道平台。

---

## 一、架构目标

ChatioHub 的架构要优先满足 5 个目标：

1. **主链路完整**：从网站用户发消息，到 AI 回复展示，再到后台可追踪，形成闭环。
2. **异步可靠**：模型 API 调用耗时不可控，消息接收和 AI 生成必须解耦。
3. **轻量部署**：使用 Docker Compose 启动 backend、frontend、PostgreSQL、Redis。
4. **面试可讲**：能讲清楚队列、幂等、上下文、FAQ 检索、WebSocket 推送。
5. **不过度扩展**：不做邮件、WhatsApp、复杂工单、多租户、SSO、报表大屏。

完整主链路：

```text
Web Widget
  -> Backend API
  -> PostgreSQL 保存消息
  -> Redis Streams 投递 AI 任务
  -> Worker 检索 FAQ + 读取上下文 + 调模型 API
  -> PostgreSQL 保存 AI 回复和调用日志
  -> WebSocket 推送给 Widget
  -> Admin 查看会话、FAQ、AI 日志
```

---

## 二、系统上下文

```mermaid
flowchart LR
    Visitor["网站访客"] --> Widget["ChatioHub Web Widget"]
    AdminUser["管理员"] --> Admin["管理后台"]

    Widget --> API["Backend API / Gin"]
    Admin --> API
    API --> DB[("PostgreSQL")]
    API --> Redis[("Redis")]
    API --> WS["WebSocket Hub"]

    Redis --> Worker["AI Reply Worker"]
    Worker --> DB
    Worker --> LLM["AI Provider / LLM API"]
    Worker --> WS

    WS --> Widget
```

外部系统只有一个必需依赖：

- AI Provider / LLM API：生成 AI 客服回复，可配置为云模型、自定义 HTTP API 或本地模型网关。

内部基础设施：

- PostgreSQL：持久化会话、消息、FAQ、AI 调用日志、Widget 配置。
- Redis：AI 任务队列、最近上下文缓存、幂等键、短期连接状态。

---

## 三、核心模块

### 3.1 Web Widget

职责：

- 以脚本或前端页面形式嵌入目标网站。
- 显示聊天气泡和对话窗口。
- 创建或恢复 visitor/session。
- 发送用户消息。
- 通过 WebSocket 接收 AI 回复。
- 展示连接状态、发送中、失败重试。

MVP 只支持 Web 场景，不实现邮件、SMS、WhatsApp。

### 3.2 管理后台

职责：

- FAQ 管理：新增、编辑、启停、删除。
- 会话查看：会话列表、消息详情、状态筛选。
- AI 日志：查看模型、耗时、token、错误原因。
- Widget 配置：欢迎语、主题色、位置、允许域名。

MVP 可先做单管理员或简单 token 登录，不做复杂 RBAC。

### 3.3 Backend API

职责：

- 提供 Widget API。
- 提供 Admin API。
- 校验请求来源和签名。
- 保存会话与消息。
- 投递 AI 回复任务。
- 提供历史消息查询。
- 维护 WebSocket 连接。

Backend 不直接同步调用模型 API，避免请求被模型响应时间拖住。

### 3.4 AI Reply Worker

职责：

- 从 Redis Streams 消费 AI 回复任务。
- 做消息幂等检查。
- 读取最近会话上下文。
- 检索 FAQ。
- 组装 prompt。
- 调用模型 API。
- 保存 AI 回复。
- 保存 API 调用日志。
- 推送 WebSocket 事件。
- 失败时重试或标记失败。

Worker 和 API 可以先放在同一个 Go 项目的两个启动命令中：

```text
cmd/server
cmd/worker
```

### 3.5 FAQ Service

职责：

- 管理 FAQ 数据。
- 根据用户问题召回相关 FAQ。
- MVP 使用关键词匹配和 `ILIKE`。
- 后续可升级 `pg_trgm` 或 pgvector。

### 3.6 Realtime Hub

职责：

- 管理 WebSocket 连接。
- 根据 `conversation_id` 推送新消息。
- 支持心跳、断线重连后的消息补偿。

MVP 中 Realtime Hub 可先运行在单 backend 实例内。多实例部署时，需要引入 Redis Pub/Sub 或独立实时服务。

### 3.7 AI Provider Service

职责：

- 读取当前启用的模型接口配置。
- 把内部标准 prompt 转换成 provider 请求。
- 支持 OpenAI-compatible API 和自定义 HTTP API。
- 统一处理超时、重试、错误码和响应解析。
- 输出标准化的 `GenerateReplyResponse`，供 worker 保存消息和日志。

设计重点：

- 业务层只依赖 `AIProvider` 接口，不关心具体厂商。
- API Key 只保存在后端配置或加密后的数据库字段中，不能暴露给 Widget。
- 自定义 HTTP API 可以先做成配置预留，MVP 优先跑通 OpenAI-compatible provider。

---

## 四、后端分层设计

建议目录结构：

```text
backend/
  cmd/
    server/              # Gin API + WebSocket
    worker/              # Redis Streams consumer
  internal/
    api/                 # HTTP handlers
    ws/                  # WebSocket hub
    service/             # business services
    repository/          # database access
    model/               # GORM models
    queue/               # Redis Streams wrapper
    ai/                  # AIProvider implementations
    faq/                 # FAQ search logic
    config/              # env config
    middleware/          # CORS, auth, logging, recovery
    errors/              # unified error response
```

依赖方向：

```text
api handler
  -> service
  -> repository / queue / ai / ws
  -> external dependencies
```

规则：

- Handler 只处理参数、认证、响应，不写复杂业务。
- Service 负责事务、状态流转、幂等和队列投递。
- Repository 隐藏 GORM/raw SQL。
- AI Provider 通过接口抽象，业务层不直接依赖某个模型厂商或自定义接口细节。
- Queue 封装 Redis Streams，避免业务层到处写 `XADD` / `XREADGROUP`。

---

## 五、核心业务流程

### 5.1 用户发送消息

```mermaid
sequenceDiagram
    participant U as Visitor
    participant W as Web Widget
    participant API as Backend API
    participant DB as PostgreSQL
    participant R as Redis Streams
    participant WS as WebSocket Hub

    U->>W: 输入并发送消息
    W->>API: POST /api/widget/messages
    API->>API: 校验 site_key / origin / 幂等键
    API->>DB: 创建或读取 conversation
    API->>DB: 保存 user message
    API->>R: XADD ai.reply.requested
    API->>WS: 推送 user message ack
    API-->>W: 返回 message_id + conversation_id
```

关键点：

- API 收到消息后立即返回，不等待模型回复。
- `client_message_id` 用于前端重试幂等。
- user message 先落库，避免 worker 失败时丢消息。

### 5.2 Worker 生成 AI 回复

```mermaid
sequenceDiagram
    participant R as Redis Streams
    participant Worker as AI Reply Worker
    participant DB as PostgreSQL
    participant FAQ as FAQ Service
    participant LLM as AI Provider
    participant WS as WebSocket Hub

    Worker->>R: XREADGROUP ai.reply.requested
    Worker->>DB: 查询 conversation + latest messages
    Worker->>FAQ: 检索相关 FAQ
    Worker->>Worker: 组装 prompt
    Worker->>LLM: Generate reply
    LLM-->>Worker: AI reply
    Worker->>DB: 保存 assistant message
    Worker->>DB: 保存 api_log
    Worker->>WS: 推送 assistant message
    Worker->>R: XACK
```

失败处理：

- 模型 API 超时：记录失败日志，任务重试。
- FAQ 检索为空：仍用通用客服 prompt 回复。
- 重试超过上限：保存一条系统失败消息或标记 conversation 需要人工查看。
- Worker 崩溃：Redis Streams pending list 中的任务可恢复。

### 5.3 Widget 接收 AI 回复

```mermaid
sequenceDiagram
    participant W as Web Widget
    participant WS as WebSocket Hub
    participant API as Backend API
    participant DB as PostgreSQL

    W->>WS: Connect /ws/widget?conversation_id=xxx
    WS-->>W: connected
    WS-->>W: message.created assistant

    alt WebSocket disconnected
        W->>WS: reconnect
        W->>API: GET /api/widget/conversations/{id}/messages?after_id=lastSeen
        API->>DB: 查询漏掉消息
        API-->>W: missed messages
    end
```

关键点：

- WebSocket 负责实时推送。
- HTTP history API 负责断线补偿。
- 前端不依赖“连接永远不断”。

### 5.4 管理后台查看会话

```mermaid
sequenceDiagram
    participant Admin as Admin UI
    participant API as Backend API
    participant DB as PostgreSQL

    Admin->>API: GET /api/admin/conversations
    API->>DB: 分页查询会话
    API-->>Admin: conversation list
    Admin->>API: GET /api/admin/conversations/{id}/messages
    API->>DB: 查询消息列表
    API-->>Admin: messages
```

---

## 六、数据流与状态设计

### 6.1 Conversation 状态

```text
open        # 正常会话，AI 可回复
pending     # AI 处理中
resolved    # 已解决
handoff     # 需要人工查看
closed      # 关闭
```

MVP 可以只实现：

- `open`
- `pending`
- `resolved`
- `handoff`

状态流转：

```mermaid
stateDiagram-v2
    [*] --> open
    open --> pending: user message received
    pending --> open: ai reply success
    pending --> handoff: ai failed / user requests human
    open --> resolved: admin resolves
    handoff --> open: admin resumes AI
    resolved --> open: visitor sends new message
```

### 6.2 Message 类型

```text
sender_type:
  visitor
  assistant
  admin
  system

status:
  sending
  sent
  failed
```

MVP 中 `sending` 主要是前端状态；数据库里可保存 `sent` 和 `failed`。

### 6.3 Channel 字段怎么解释

保留 `channel` 字段，但不把它作为多渠道承诺。它表示“消息来源”：

```text
web_widget  # MVP 主入口
api_test    # 后台或开发调试
system      # 系统生成
```

这样既不把架构写死，也不会让产品范围变成全渠道客服平台。

---

## 七、Redis 设计

### 7.1 Streams

```text
Stream: ai.reply.requested
Group: ai-workers
Consumer: worker-{instance_id}
```

消息内容：

```json
{
  "task_id": "uuid",
  "conversation_id": "uuid",
  "message_id": "uuid",
  "retry_count": "0",
  "created_at": "2026-06-09T21:00:00Z"
}
```

### 7.2 缓存 Key

```text
conversation:context:{conversation_id}
  # 最近 20 轮消息，TTL 24h

idempotency:message:{client_message_id}
  # 前端重试幂等，TTL 24h

rate_limit:visitor:{visitor_id}
  # 简单限流，TTL 1m
```

### 7.3 为什么不直接只靠数据库

数据库负责持久化，Redis 负责短生命周期和异步处理：

- 上下文缓存减少频繁查消息表。
- 幂等键适合 TTL 自动过期。
- AI 回复任务适合 Redis Streams 的 consumer group 和 ack。

---

## 八、安全设计

### 8.1 Widget 侧安全

MVP 做：

- `site_key` 识别 Widget 配置。
- `allowed_origins` 限制允许嵌入域名。
- CORS 白名单。
- visitor 级 rate limit。
- `client_message_id` 幂等。

MVP 暂不做复杂签名也可以，但建议预留 HMAC：

```text
X-Chatio-Timestamp
X-Chatio-Signature = HMAC_SHA256(secret, timestamp + "." + body)
```

如果 Widget secret 暴露风险较高，则公开前端只使用 `site_key`，真正强签名留给服务端 webhook/API 调用。

### 8.2 Admin 侧安全

MVP 可先做：

- 单管理员账号。
- JWT access token。
- bcrypt 密码哈希。

后续再扩展：

- 多管理员。
- RBAC。
- SSO。

### 8.3 AI 成本安全

必须控制：

- 单 visitor 每分钟消息数。
- 单 conversation 每小时消息数。
- 单次 prompt 最大上下文条数。
- FAQ 拼接数量。
- 模型 API 超时。

---

## 九、可靠性设计

### 9.1 幂等

用户消息：

- 前端生成 `client_message_id`。
- 后端保存到 `messages.external_id`。
- 数据库建立唯一约束：`(conversation_id, external_id)`。
- Redis 写入 `idempotency:message:{client_message_id}`。

AI 回复：

- 任务包含 `message_id`。
- worker 生成回复前检查是否已有 `reply_to_message_id = message_id` 的 assistant message。
- 如果已有，直接 `XACK`。

### 9.2 重试

建议策略：

```text
Model API timeout / 5xx:
  retry up to 3 times with backoff

Model API 4xx:
  do not retry, mark failed

DB error:
  retry task, keep pending
```

MVP 可先用简单 retry count，后续再做 dead-letter stream：

```text
ai.reply.failed
```

### 9.3 日志

至少记录：

- request_id
- conversation_id
- message_id
- model
- latency_ms
- input_tokens
- output_tokens
- error_code
- error_message

---

## 十、部署架构

```mermaid
flowchart TB
    subgraph DockerCompose["Docker Compose"]
        FE["frontend/admin + widget assets"]
        API["backend server"]
        Worker["backend worker"]
        PG[("postgres")]
        Redis[("redis")]
    end

    Browser["Browser"] --> FE
    Browser --> API
    API --> PG
    API --> Redis
    Worker --> Redis
    Worker --> PG
    Worker --> LLM["AI Provider / LLM API"]
```

MVP 容器：

- `frontend`：React/Vite 构建后的静态站点，可由 Nginx 或后端静态服务提供。
- `backend`：Gin API + WebSocket。
- `worker`：AI Reply Worker。
- `postgres`：数据库。
- `redis`：队列和缓存。

如果想更轻，`backend` 和 `worker` 可以同镜像不同 command。

---

## 十一、项目边界

### 11.1 MVP 明确不做

- 邮件/SMS/WhatsApp/Instagram。
- 多租户。
- 复杂工单系统。
- SLA。
- SSO。
- 复杂权限。
- 大型统计报表。
- no-code bot builder。
- 独立向量数据库。

### 11.2 MVP 必须做好

- Widget 消息体验顺。
- AI 回复可追踪。
- FAQ 管理能影响回复。
- 队列异步处理可讲清楚。
- Docker Compose 能一键启动。
- 文档能解释为什么不做多渠道。

---

## 十二、Q&A

### Q1：整个系统架构是怎样的？

A：前端分为 Web Widget 和管理后台。Widget 负责用户聊天入口，后台负责 FAQ、会话和日志管理。后端用 Gin 提供 API 和 WebSocket，PostgreSQL 存会话、消息、FAQ、AI 日志，Redis Streams 做 AI 回复任务队列，同时缓存最近上下文和幂等键。Worker 异步消费任务，检索 FAQ、读取上下文、调用可配置的 AI Provider，保存回复后通过 WebSocket 推给前端。

### Q2：为什么要把 AI 回复放到 Worker？

A：模型 API 响应时间不可控，如果同步调用会阻塞用户请求，也容易造成重试和重复回复。放到 Redis Streams 后，API 可以快速保存消息并返回，Worker 异步处理，失败可以重试，崩溃后 pending task 也能恢复。

### Q3：为什么保留 channel 字段，但不做多渠道？

A：`channel` 在 MVP 里只是消息来源标识，比如 `web_widget` 或 `api_test`。我不把它作为多渠道承诺，只是避免数据模型过早写死。项目重点仍然是 Web 客服场景下的 AI 会话中心。

---

**文档版本**：v1.0  
**最后更新**：2026年6月9日
