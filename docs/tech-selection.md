# ChatioHub 技术选型

**调研日期**：2026年6月9日  
**文档目标**：解释 ChatioHub MVP 为什么选择 Go + Gin + PostgreSQL + Redis + 可配置 AI Provider + React，并把选型理由整理成面试可讲的版本。  
**项目定位**：轻量级、自托管、AI-first 的 Web 客服系统，MVP 聚焦 Web Widget 到 AI 回复的完整闭环。

---

## 一、选型总览

| 模块 | 最终选择 | 主要理由 | 暂不选择 |
| --- | --- | --- | --- |
| 后端语言 | Go | 部署简单、并发模型清晰、适合 API + worker、小团队维护成本低 | Ruby、Python、Node.js |
| Web 框架 | Gin | 路由/中间件成熟，上手快，生态稳定，适合 REST API 和 WebSocket 接入 | Echo、Fiber、纯 `net/http` |
| 数据库 | PostgreSQL | 关系数据可靠，JSONB/全文搜索/pg_trgm/pgvector 扩展路线好 | MySQL、MongoDB |
| ORM/数据访问 | GORM + 必要 raw SQL | CRUD 开发快，适合 2 周 MVP；复杂检索可用 raw SQL 补充 | 全 raw SQL、sqlc |
| 缓存/队列 | Redis | 同时承担上下文缓存、幂等键、异步队列；部署成本低 | RabbitMQ、Kafka、Postgres queue |
| 队列模型 | Redis Streams 优先 | 有 consumer group、ack、pending list，适合可靠异步处理 | Redis List-only、Kafka |
| AI 接入 | 可配置 AI Provider | 不绑定单一模型厂商，支持用户自定义 API，适合自托管和成本控制 | 写死某一家模型 API |
| FAQ 检索 | PostgreSQL 关键词/`pg_trgm` 起步 | MVP 简单可控，后续可平滑升级 pgvector | 一开始上向量数据库 |
| 实时通信 | WebSocket | 支持 AI 回复实时推送、断线重连、未来人工接管 | SSE、轮询 |
| 前端 | React + TypeScript + Vite | 组件化强，适合 Widget + Admin；类型约束降低维护成本 | Vue、Next.js |
| 样式 | TailwindCSS | 快速开发、适合后台和 Widget 主题定制 | CSS Modules、组件库优先 |
| 部署 | Docker Compose | 符合“轻量易部署”定位，一条命令启动 backend/frontend/Postgres/Redis | Kubernetes、纯手动部署 |

---

## 二、选型原则

### 2.1 MVP 优先

这个项目的目标不是做完整客服套件，而是在 2 周内跑通：

```text
Web Widget -> 后端消息接口 -> Redis 队列 -> FAQ 检索 -> AI 回复 -> WebSocket 推送 -> 管理后台查看
```

所以选型要满足：

- 能快速开发。
- 容易 Docker 化。
- 出问题容易 debug。
- 面试时能讲清楚底层机制。
- 后续能扩展，但不为了“未来可能”过度设计。

### 2.2 AI-first

传统客服系统的核心是 ticket/inbox，AI 是附加能力。ChatioHub 从第一天就围绕 AI 回复链路设计：

- 消息要异步处理，避免模型 API 超时拖垮请求。
- FAQ 和历史上下文要进入 prompt。
- API 调用日志要可追踪，便于排查成本和失败。
- AI 回复要能回写消息表，并推送到前端。

### 2.3 自托管友好

项目要能被中小团队和个人开发者快速跑起来，所以避免引入太多重依赖：

- 不引入 Kafka。
- 不引入 Elasticsearch。
- 不一开始引入独立向量数据库。
- 不用 Kubernetes 作为 MVP 必需条件。

---

## 三、后端语言：Go

### 3.1 为什么选 Go

Go 适合 ChatioHub 的原因：

- **部署简单**：编译后是单个二进制，Docker 镜像可以做得比较轻。
- **并发模型清晰**：goroutine + channel/context 对 worker、WebSocket、超时控制都友好。
- **API 服务稳定**：标准库 `net/http` 成熟，生态里 Gin、GORM、go-redis 都很常见。
- **面试表达好**：可以讲 goroutine、context 超时、连接池、资源释放、worker 消费、幂等处理。
- **贴合个人背景**：如果实习中接触过 Go/Gin 或后续想投 Go 后端岗位，项目技术栈更一致。

### 3.2 为什么不选 Ruby/Rails

Chatwoot 的技术栈是 Rails 生态。Rails 适合完整业务系统快速开发，但对 ChatioHub 不是最佳：

- 部署链路更重，需要 Ruby runtime、bundle、资产编译、Sidekiq 等。
- 本项目目标是用更轻的技术栈重建 AI 客服主链路。
- 如果直接二开 Rails 项目，不利于展示自己的系统设计能力。

### 3.3 为什么不选 Python

Python 适合 AI 原型，但 ChatioHub 不是模型训练项目，而是在线客服系统：

- 高并发 API、WebSocket、worker 和部署时，Go 的运行时和二进制交付更简单。
- Python 更适合后续做离线 FAQ embedding、数据分析脚本，而不是 MVP 主后端。

### 3.4 为什么不选 Node.js

Node.js 也能做，但本项目后端重点是稳定 API、队列 worker、数据库事务和部署：

- Go 的类型、并发和二进制部署更适合展示后端工程能力。
- 前端已经用 TypeScript，后端再用 Go 可以体现跨栈能力。

**结论**：后端选择 Go，保持服务轻量、并发清晰、部署简单。

---

## 四、Web 框架：Gin

### 4.1 为什么选 Gin

Gin 的定位是轻量 HTTP Web 框架，适合快速搭 REST API：

- 路由和中间件简单，适合健康检查、webhook、admin API。
- 社区和示例多，遇到 CORS、日志、错误处理、JWT 等问题容易查。
- 性能足够好，MVP 的瓶颈不会在框架，而在数据库、Redis 和模型 API。
- 和 Go 标准库衔接自然，后续可逐步抽象 service/repository。

### 4.2 为什么不选 Echo

Echo 也成熟，但和 Gin 在 MVP 场景差距不大。选 Gin 的原因更偏实践：

- 之前有 Gin 经验，上手快。
- 面试官更常见，讲解成本低。
- 中间件和教程更多，适合 2 周项目。

### 4.3 为什么不选 Fiber

Fiber 基于 fasthttp，性能很强，但不是标准 `net/http` 生态：

- 和部分 Go 中间件、WebSocket、observability 工具衔接时可能多一层适配。
- ChatioHub 的瓶颈主要是 AI API 和 IO，不需要为了极限 QPS 牺牲生态兼容。

### 4.4 为什么不直接用纯 `net/http`

纯 `net/http` 更底层，但 MVP 需要快速搭：

- 路由分组。
- 参数绑定。
- JSON 响应。
- 中间件。
- 错误处理。
- CORS。

Gin 可以减少样板代码，让精力放在业务链路。

**结论**：MVP 使用 Gin；如果后续框架复杂度成为负担，也可以把业务逻辑保持在 service 层，降低框架绑定。

---

## 五、数据库：PostgreSQL

### 5.1 为什么选 PostgreSQL

ChatioHub 的核心数据是结构化关系数据：

- conversations
- messages
- faqs
- api_logs
- widget_settings

PostgreSQL 适合原因：

- **关系模型强**：会话、消息、FAQ、日志之间关系明确。
- **事务可靠**：消息入库、状态更新、日志记录需要一致性。
- **JSONB 支持好**：适合存储 widget 配置、访客 metadata、模型请求/响应摘要。
- **检索扩展路线好**：MVP 用关键词和 `ILIKE`；后续可用 `pg_trgm` 做模糊匹配，再升级 pgvector 做向量检索。
- **自托管成熟**：Docker Compose 中很容易启动，备份和迁移路径成熟。

PostgreSQL 官方文档里，`jsonb` 支持索引；`pg_trgm` 提供 trigram 相似度和 GIN/GiST 索引，适合后续做 FAQ 模糊匹配。

### 5.2 为什么不选 MySQL

MySQL 可以胜任基础 CRUD，但 PostgreSQL 对本项目更有优势：

- JSONB 和扩展生态更适合 FAQ 检索、metadata 和未来 pgvector。
- PostgreSQL 的全文搜索、trigram、向量扩展路线更统一。
- 竞品 Chatwoot、Libredesk 也都使用 PostgreSQL，说明该领域选择 PostgreSQL 很自然。

### 5.3 为什么不选 MongoDB

MongoDB 对文档型数据友好，但 ChatioHub 的核心不是自由文档：

- conversation-message 是典型关系模型。
- FAQ 需要检索、排序、启停状态、审计字段。
- API logs 需要按时间、状态、模型、会话查询。

用关系数据库更稳。

**结论**：MVP 使用 PostgreSQL。FAQ 初期用简单关键词匹配，保留 `pg_trgm`/pgvector 扩展空间。

---

## 六、数据访问：GORM + 必要 raw SQL

### 6.1 为什么选 GORM

2 周 MVP 里，GORM 的收益很直接：

- 快速定义 model。
- CRUD 开发效率高。
- 关联查询、分页、条件查询容易写。
- 对 PostgreSQL 支持成熟。
- 新手/面试讲解成本低。

适合的表：

- `conversations`
- `messages`
- `faqs`
- `api_logs`
- `widget_settings`

### 6.2 GORM 的风险

GORM 也有风险：

- 复杂 SQL 不如手写清晰。
- AutoMigrate 不适合严肃生产迁移。
- 容易在不注意时产生 N+1 查询。

### 6.3 MVP 落地策略

MVP 阶段：

- 用 GORM 定义模型和基础 CRUD。
- 复杂 FAQ 检索可以写 raw SQL。
- 开发阶段可用 AutoMigrate 提速。
- 文档中说明生产环境应改为版本化 migration。

后续如果项目变复杂：

- 引入 `golang-migrate` 或 Atlas 管理迁移。
- 对复杂查询使用 raw SQL。
- 对核心列表页做索引和 explain 分析。

**结论**：GORM 用来提速，raw SQL 用来兜底，不把业务逻辑绑死在 ORM 里。

---

## 七、Redis：缓存 + 队列 + 幂等

### 7.1 为什么选 Redis

Redis 在 ChatioHub 里承担三个角色：

1. **会话上下文缓存**
   - 缓存最近 20 轮消息。
   - 减少每次 AI 调用都查数据库的成本。

2. **异步任务队列**
   - webhook/消息接口快速返回。
   - worker 异步调用模型 API。

3. **幂等和限流**
   - `message_id` / `external_id` 去重。
   - 可做 IP 或 visitor 级限流。

### 7.2 为什么不用 RabbitMQ

RabbitMQ 更专业，但 MVP 不需要这么重：

- 增加部署和学习成本。
- 当前任务类型很少，主要是 AI 回复任务。
- Redis 已经作为缓存依赖存在，再引入 RabbitMQ 会让 Docker Compose 变重。

### 7.3 为什么不用 Kafka

Kafka 适合大规模日志流和高吞吐事件系统，但 ChatioHub MVP 不需要：

- 部署成本高。
- 运维概念多。
- 面试容易被追问分区、副本、offset、consumer group，偏离项目重点。

### 7.4 为什么不用 PostgreSQL 做队列

PostgreSQL 可以做简单任务表，但不适合作为主队列：

- 需要轮询或锁表控制。
- 高并发下会给主库增加额外压力。
- Redis 对短生命周期任务更轻。

### 7.5 Redis Streams vs Lists

Redis List + `BRPOP` 最简单，但缺点是：

- 消息被取走后 worker 崩溃，恢复不方便。
- 缺少 consumer group 和 pending list。
- 需要自己补 ack/retry 语义。

Redis Streams 更适合这个项目：

- 支持 consumer group。
- 支持 `XACK` 确认。
- 支持 pending list，worker 崩溃后可恢复。
- 支持 `XRANGE` 回放，方便调试。
- 支持按长度裁剪，避免无限增长。

Redis 官方文档也把 Streams 描述为有序历史、consumer groups、pending list、ack 和 crash recovery 的事件流模型。

**结论**：MVP 优先使用 Redis Streams；如果开发时间非常紧，可用 Redis List 快速实现，但文档和架构按 Streams 设计更完整。

---

## 八、AI 接入：可配置 AI Provider

### 8.1 为什么不写死模型厂商

客服系统的 AI 能力本质上依赖“可调用的模型接口”，不应该在架构上绑定某一家厂商。ChatioHub 的目标是自托管和开发者友好，所以 AI 接入要支持：

- 用户填写自己的模型 API 地址。
- 用户填写自己的 API Key。
- 支持 OpenAI-compatible 的接口形态。
- 支持主流云模型 provider。
- 支持以后接入本地模型网关或公司内部模型服务。

这样做的好处：

- **成本可控**：用户可以选择自己已有额度或更便宜的模型。
- **部署灵活**：自托管场景下，模型服务可能在公网，也可能在内网。
- **风险更低**：某个 provider 不可用时，可以切换配置而不是改业务代码。
- **面试更好讲**：核心不是“调了某个模型 API”，而是设计了 provider 抽象、超时、重试、日志和 prompt 组装。

### 8.2 客服场景对模型的要求

无论使用哪个 provider，都需要满足：

- 理解用户自然语言。
- 能结合 FAQ 回答。
- 支持多轮上下文。
- 回复语气稳定、礼貌、可控。
- 有合理的响应延迟和成本。
- API 返回格式稳定，便于解析和记录日志。

### 8.3 MVP 支持范围

MVP 建议支持两类配置：

1. **OpenAI-compatible Chat Completions**
   - 用户配置 `base_url`、`api_key`、`model`。
   - 很多云模型服务和本地网关都能兼容这种格式。

2. **Custom HTTP Provider**
   - 用户配置 endpoint、header、body template。
   - 后端把标准化后的 prompt 输入映射到自定义请求。

为了控制开发量，第一版可以先实现 OpenAI-compatible provider，再预留 custom provider 配置结构。

### 8.4 为什么不一开始做本地模型部署

本地模型适合隐私和成本控制，但 MVP 不适合把模型推理也纳入部署：

- 需要 GPU 或额外推理服务。
- 回复质量和延迟不容易稳定。
- 会把重点从客服系统工程转移到模型部署。

更稳的路线是：ChatioHub 只负责调用模型接口，本地模型可以通过 OpenAI-compatible 网关接进来。

### 8.5 AI Provider 抽象

业务层不应该感知具体模型厂商，建议：

```go
type AIProvider interface {
    GenerateReply(ctx context.Context, req GenerateReplyRequest) (*GenerateReplyResponse, error)
}
```

MVP 实现：

- `OpenAICompatibleProvider`

未来可扩展：

- `CustomHTTPProvider`
- `LocalGatewayProvider`
- `VendorSpecificProvider`

**结论**：MVP 选择可配置 AI Provider，不在业务层写死模型厂商。

---

## 九、FAQ 检索：先关键词，后向量

### 9.1 为什么先做关键词匹配

MVP 的 FAQ 数量不会很大，关键词匹配足够支撑 demo：

- 开发快。
- 可解释性强。
- 容易 debug。
- 不需要额外服务。
- 和 PostgreSQL 结合即可。

初始方案：

- FAQ 表包含 `question`、`answer`、`keywords`、`enabled`。
- 用户消息先做简单分词/小写化。
- 用 `ILIKE` 或关键词数组匹配。
- 取 top 3 FAQ 拼进 prompt。

### 9.2 为什么暂不引入向量数据库

向量检索很适合知识库问答，但 MVP 先不上：

- 需要 embedding 模型。
- 需要向量存储或 pgvector。
- 需要处理 chunking、召回评估、相似度阈值。
- 容易让 2 周项目变成 RAG 项目，而不是客服系统项目。

### 9.3 后续升级路线

路线 1：PostgreSQL `pg_trgm`

- 用 trigram 做模糊匹配。
- 支持拼写错误和近似问题。
- 不引入新服务。

路线 2：PostgreSQL full-text search

- 适合 FAQ 文本更长时。
- 可按语言配置，但中文需要额外分词策略。

路线 3：pgvector / 向量数据库

- FAQ 数量增加后再引入。
- 支持语义召回。
- 可以复用 PostgreSQL，不急着引入独立向量库。

**结论**：关键词匹配起步，保留 `pg_trgm` 和 pgvector 升级路线。

---

## 十、实时通信：WebSocket

### 10.1 为什么选 WebSocket

客服系统天然需要实时反馈：

- 用户发消息后等待 AI 回复。
- AI 回复完成后需要推送给 Widget。
- 未来人工客服接管时，也需要实时收发。

WebSocket 适合原因：

- 双向通信。
- 延迟低。
- 前端能感知连接状态。
- 可以实现心跳、断线重连、消息补偿。

### 10.2 为什么不选 SSE

SSE 适合服务端单向推送，简单、稳定，但：

- 用户发送消息仍需要 HTTP POST。
- 未来人工客服双向沟通时不如 WebSocket 自然。
- 如果后续做 typing indicator、在线状态，WebSocket 更合适。

### 10.3 为什么不选轮询

轮询最简单，但体验和资源效率较差：

- AI 回复可能延迟几秒，轮询频率不好选。
- 空请求多。
- 不利于展示实时通信能力。

### 10.4 MVP 落地

推荐模型：

```text
HTTP POST /api/widget/messages
  -> 立即保存用户消息并返回 message_id

WebSocket /ws/widget?conversation_id=xxx
  -> 订阅该会话新消息
  -> AI worker 完成后推送 assistant message
```

前端需要做：

- 心跳。
- 断线重连。
- 重连后拉取 missed messages。
- 发送按钮 loading 状态。

**结论**：MVP 使用 HTTP 发消息 + WebSocket 收回复，既简单又能体现实时系统能力。

---

## 十一、前端：React + TypeScript + Vite

### 11.1 为什么选 React

ChatioHub 有两个前端形态：

1. Web Widget。
2. 管理后台。

React 适合原因：

- 组件化能力强。
- Widget、消息列表、FAQ 表单、后台页面都适合拆组件。
- 生态成熟，面试认知成本低。
- 和 TypeScript 配合好。

### 11.2 为什么选 TypeScript

客服系统里前后端数据结构多：

- Conversation。
- Message。
- FAQ。
- API Log。
- Widget Config。

TypeScript 可以减少字段错用，提高维护性。尤其 Widget 与后台共用 API 类型时很有价值。

### 11.3 为什么选 Vite

Vite 适合 MVP：

- 启动快。
- 配置少。
- React + TypeScript 模板成熟。
- 构建 Widget 和 Admin 都比较方便。

### 11.4 为什么不选 Next.js

Next.js 适合 SSR、SEO、全栈路由和营销站，但 ChatioHub 的前端主要是：

- 嵌入式 Widget。
- 登录后的管理后台。

不需要 SSR，Next.js 会增加框架复杂度。

### 11.5 为什么不选 Vue

Vue 也能做，Libredesk/Chatwoot 都有 Vue 相关前端。但项目既定技术栈是 React + TypeScript，并且 React 在面试和组件生态中更通用。

**结论**：前端使用 React + TypeScript + Vite，保持轻量和组件化。

---

## 十二、样式：TailwindCSS

### 12.1 为什么选 Tailwind

Tailwind 适合快速做 MVP：

- 不需要先设计复杂 CSS 架构。
- Widget 主题色、间距、响应式容易调整。
- 管理后台表格、表单、按钮可以快速搭出来。
- CSS 体积可通过构建裁剪。

### 12.2 风险

Tailwind 的风险是 class 过长，组件可读性下降。

处理方式：

- 常用 UI 抽成组件，比如 `Button`、`Input`、`MessageBubble`。
- Widget 主题变量集中管理。
- 不为了炫技做复杂视觉效果，保持客服系统的专业感。

**结论**：Tailwind 用来提速，组件抽象用来保持可维护。

---

## 十三、部署：Docker Compose

### 13.1 为什么选 Docker Compose

ChatioHub 的一个核心卖点就是易部署，所以 MVP 必须能：

```powershell
docker compose up -d
```

启动：

- backend
- frontend/admin
- PostgreSQL
- Redis

这比手动安装 Go、Node、PostgreSQL、Redis 更适合展示。

### 13.2 为什么不先上 Kubernetes

Kubernetes 适合多服务大规模生产，但 MVP 不需要：

- 学习和配置成本高。
- 面试容易偏离主链路。
- 小团队部署 AI 客服未必有 K8s 环境。

### 13.3 生产化预留

Docker Compose 不是终点，但可以预留：

- 环境变量配置。
- 数据卷。
- healthcheck。
- 日志输出到 stdout。
- backend readiness/liveness endpoint。
- 数据库 migration 命令。

**结论**：MVP 以 Docker Compose 为主，后续再考虑云部署、域名和 HTTPS。

---

## 十四、安全与可靠性选型

### 14.1 Webhook / Widget 请求安全

MVP 做：

- Widget site key。
- HMAC-SHA256 签名。
- timestamp 防重放。
- CORS 白名单。
- 基础 rate limit。

面试重点：

> 客服入口暴露在公网，如果没有签名和限流，任何人都可以伪造消息刷模型 API，造成成本和垃圾会话风险。

### 14.2 幂等

使用：

- `messages.external_id`
- Redis key：`idempotency:message:{external_id}`
- 数据库唯一索引

目的：

- 前端重试不会产生重复消息。
- worker 重试不会重复回复。
- 未来扩展邮件/WhatsApp 时可复用。

### 14.3 超时与重试

必须做：

- 模型 API 超时。
- Redis 消费超时。
- 数据库操作 context。
- worker retry count。
- dead-letter 或失败状态。

**结论**：安全和可靠性不做“大而全”，但要覆盖 AI 客服最容易出事的成本、重复和超时问题。

---

## 十五、最终推荐架构

```text
frontend/
  widget/             # Web Widget
  admin/              # FAQ/会话/日志后台

backend/
  cmd/server          # Gin API + WebSocket
  cmd/worker          # Redis Streams consumer
  internal/api        # route handlers
  internal/service    # business logic
  internal/repository # GORM/raw SQL
  internal/ai         # AIProvider implementations
  internal/queue      # Redis Streams wrapper
  internal/realtime   # WebSocket hub
  internal/model      # database models
  internal/config     # env config

infra/
  docker-compose.yml
```

核心调用链：

```text
Widget POST message
  -> Gin handler
  -> MessageService 保存用户消息
  -> Redis Streams XADD ai.reply.requested
  -> Worker XREADGROUP
  -> FAQService 检索 FAQ
  -> ContextService 读取最近 20 轮
  -> AIProvider 生成回复
  -> MessageService 保存 AI 回复
  -> WebSocketHub 推送给 Widget
  -> APILogService 保存调用日志
```

---

## 十六、Q&A

### Q1：为什么选 Gin，不选 Echo/Fiber？

A：Gin 足够轻，路由和中间件成熟，生态和资料多，适合 2 周内快速搭 REST API。Echo 也可以，但我已有 Gin 经验，上手更快。Fiber 性能强，但基于 fasthttp，不完全是标准 `net/http` 生态；这个项目瓶颈主要在 AI API 和 IO，不需要为了极限 QPS 牺牲生态兼容。

### Q2：为什么选 PostgreSQL，不选 MySQL？

A：客服系统核心是关系数据，PostgreSQL 的事务、JSONB、全文搜索、`pg_trgm`、pgvector 扩展路线都很适合。MVP 可以先用普通表和关键词匹配，后续 FAQ 模糊匹配用 `pg_trgm`，语义检索用 pgvector，不需要一开始引入新数据库。

### Q3：为什么 Redis 既做缓存又做队列？

A：MVP 任务类型很少，主要是 AI 回复任务。Redis 已经用于缓存会话上下文和幂等键，用 Redis Streams 做队列可以减少组件数量，同时支持 consumer group、ack、pending list 和重试。相比 RabbitMQ/Kafka，它更轻，符合项目定位。

### Q4：为什么要异步调用模型 API？

A：模型 API 调用耗时不稳定，可能超过前端或 webhook 的等待时间。同步调用会导致请求阻塞和重试，甚至重复回复。异步队列可以让消息接收快速返回，由 worker 处理 AI 回复，并通过 WebSocket 推送结果。

### Q5：为什么不一开始上向量数据库？

A：MVP FAQ 数量有限，关键词匹配足够支撑 demo，而且可解释、易 debug。向量检索会引入 embedding、chunking、相似度阈值、召回评估等复杂度。先把客服主链路做完整，后续再升级 pgvector。

### Q6：为什么选 WebSocket，不用轮询？

A：客服系统需要实时体验，AI 回复完成后要推送给用户。轮询会产生空请求，延迟也不好控制。WebSocket 可以做心跳、断线重连、missed messages 补偿，未来人工接管也能复用。

### Q7：为什么不做 Kubernetes？

A：MVP 的目标是轻量自托管，Docker Compose 更符合中小团队和个人开发者的使用方式。Kubernetes 适合生产规模化，但会把项目重点从 AI 客服链路转向运维复杂度。

---

## 十七、资料来源

- Gin Routing：https://gin-gonic.com/en/docs/routing/
- GORM Documentation：https://gorm.io/docs/
- PostgreSQL JSON Types：https://www.postgresql.org/docs/17/datatype-json.html
- PostgreSQL pg_trgm：https://www.postgresql.org/docs/17/pgtrgm.html
- Redis Streams with Go：https://redis.io/docs/latest/develop/use-cases/streaming/go/
- OpenAI-compatible API 说明可参考各模型网关或云模型服务文档。
- React TypeScript Documentation：https://react.dev/learn/typescript
- Tailwind CSS Documentation：https://tailwindcss.com/docs
- Vite Documentation：https://vite.dev/guide/

---

**文档版本**：v1.0  
**最后更新**：2026年6月9日
