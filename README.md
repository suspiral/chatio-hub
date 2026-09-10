# ChatioHub

面向网站接入场景的 AI 客服与知识库系统。项目使用 Go 和 React 实现可嵌入式客服 Widget、异步 Agent、Hybrid RAG、人工接管与实时消息推送，重点展示一条完整、可运行的全栈 AI 应用链路。

- 在线演示：[chatiohub.com](https://chatiohub.com)
- 开源仓库：[github.com/suuuuuu-1/chatio-hub](https://github.com/suuuuuu-1/chatio-hub)
- 开源协议：[MIT](LICENSE)

## 核心能力

- **可嵌入 Widget**：通过一段原生 JavaScript 接入网站，使用 Shadow DOM 隔离宿主页面样式。
- **Agent 工具调用**：内置知识库检索、人工接管、当前时间、安全四则运算和 JSON 语法校验工具，并通过单工具调用上限和重复调用检测避免失控循环。
- **Hybrid RAG**：组合 pgvector 向量召回与中文关键词召回，使用 RRF 融合排序并保留来源信息。
- **异步任务处理**：Redis Stream 承载 AI 回复任务，使用 Consumer Group、Pending 回收和幂等检查处理异常重试。
- **实时消息推送**：浏览器通过 SSE 接收会话级事件，支持断线重连、`Last-Event-ID` 补拉和轮询降级。
- **多模型接入**：支持 OpenAI 兼容接口、Anthropic、Gemini 和本地 Mock Provider，Embedding 支持 DashScope、OpenAI 与 Jina。
- **轨迹权限隔离**：管理员查看完整执行轨迹，访客 Widget 只接收脱敏后的处理进度。
- **人工接管**：通过明确的会话状态控制 AI 与人工客服之间的切换。

## 系统架构

```mermaid
flowchart LR
    C["Widget / 管理后台"]
    A["Go API<br/>HTTP + SSE"]
    R["Redis<br/>Stream + Pub/Sub"]
    W["AI Worker<br/>Agent + Hybrid RAG"]
    D[("PostgreSQL<br/>业务数据 + pgvector")]
    P["AI / Embedding<br/>Provider"]

    C -->|请求| A
    A -->|实时推送| C
    A <-->|读写| D
    A -->|提交任务| R
    R -->|消费任务| W
    W <-->|检索 / 保存| D
    W -->|模型调用| P
    W -->|发布结果| R
    R -->|消息事件| A
```

核心链路：

1. API 将访客消息写入 PostgreSQL，并向 Redis Stream 提交 AI 任务。
2. Worker 消费任务，执行 Agent、知识检索和模型调用；工具阶段结束后，OpenAI Compatible Provider 可流式生成最终回答。
3. Worker 将文本增量合批后通过 Redis Pub/Sub 发布，生成结束时保存完整回复；API 仅向对应会话的本机订阅者发送 SSE 事件。

PostgreSQL 是消息和任务结果的最终数据源。Redis Stream 负责可靠的异步任务交付，Pub/Sub 只负责实时事件通知；客户端断线后可根据 `Last-Event-ID` 从数据库补拉遗漏消息。

## 技术栈

| 模块 | 技术 |
| --- | --- |
| 后端 | Go 1.25、Gin、pgx、go-redis |
| 前端 | React 19、TypeScript、Tailwind CSS、Vite |
| Widget | 原生 JavaScript、Shadow DOM |
| 数据库 | PostgreSQL 16、pgvector、HNSW |
| 队列与事件 | Redis 7 Stream、Redis Pub/Sub |
| 实时通信 | SSE（Fetch + ReadableStream） |
| 部署 | Docker Compose、Nginx |

## 快速启动

### 环境要求

- Docker
- Docker Compose

本地源码开发还需要 Go 1.25+ 和 Node.js 18+。

### 1. 获取代码

```bash
git clone https://github.com/suuuuuu-1/chatio-hub.git
cd chatio-hub
cp .env.example .env
```

Windows PowerShell 可使用：

```powershell
Copy-Item .env.example .env
```

### 2. 启动服务

```bash
docker compose up -d --build
```

启动后可访问：

- 管理后台：<http://localhost:5173>（自动进入 `/admin`）
- 健康检查：<http://localhost:8080/api/system/health>

开发环境默认管理员 Token 为 `2026`，仅用于本地演示。生产环境必须在 `.env` 中更换 `ADMIN_TOKEN`、`ENCRYPTION_KEY`、数据库密码并限制 `CORS_ALLOWED_ORIGINS`。

### 3. 配置模型

为保持管理端聚焦，前端不再提供模型连接配置页面。模型配置仍由后端接口 `/api/admin/ai-provider-settings` 管理，项目自带 Mock Provider，可在没有真实 API Key 时验证完整消息链路。

知识库向量化通过 `.env` 配置：

```env
EMBEDDING_PROVIDER=dashscope
DASHSCOPE_API_KEY=your-api-key
EMBEDDING_MODEL=text-embedding-v4
EMBEDDING_DIMENSIONS=768
```

修改配置后重新启动服务：

```bash
docker compose up -d --build
```

### 4. 导入知识库

进入“管理后台 → 知识库”上传 Markdown 文档。系统会完成结构化切分、Embedding 和 pgvector 索引；检索验证可调用 `/api/admin/knowledge/search` 接口。

## 关键设计

### Redis Stream 与 Pub/Sub 分工

- **Stream** 保存 AI 任务，支持 Consumer Group、ACK 和 Pending 任务回收。
- **Pub/Sub** 广播新消息事件，适用于 API 多实例之间的实时通知。
- 每个 API 实例只向本机对应 `conversation_id` 的 SSE 订阅者推送，不会把事件发送给其他会话客户端。

### Hybrid RAG

知识库内容按 Markdown 结构切分并保留重叠区间。检索时并行执行向量召回和中文关键词召回，再通过 RRF 合并排序，兼顾语义相似度与产品名、错误码等精确匹配。

### SSE 实时链路

客户端通过普通 HTTP 发送消息，通过 SSE 单向接收回复和状态更新。工具或 RAG 执行后的最终回答支持 `message.started / delta / reset / completed / failed` 增量事件；Worker 对模型增量进行合批，Widget 和管理端使用临时气泡展示，完成后再替换为 PostgreSQL 中的正式消息。

Widget 使用 `site_key + visitor_id` 校验会话所有权，管理端使用 Admin Token。增量事件是临时通知，不写入数据库；网络中断后采用指数退避重连，最终完整消息仍可通过 `Last-Event-ID` 或轮询从 PostgreSQL 补拉。

### 执行轨迹隔离

Worker 保存 Agent 的工具调用和耗时等执行信息。管理端可以查看完整轨迹，公开 Widget 只显示经过脱敏的步骤摘要，不暴露模型内部信息和工具参数。

## 模块分层与依赖

下图重点展示目录层级，依赖方向统一由上至下；省略 `middleware`、`model`、`config`、`storage` 等辅助模块。

```mermaid
flowchart TB
    subgraph ENTRY["入口层"]
        direction LR
        SERVER["cmd/server"]
        WORKER["cmd/worker"]
    end

    subgraph INTERFACE["接口层"]
        direction LR
        API["api<br/>Gin Handler / Router"]
        RT["realtime<br/>SSE Broker"]
    end

    subgraph APPLICATION["应用层"]
        direction LR
        SERVICE["service<br/>HTTP 业务流程"]
        WORKER_APP["worker<br/>异步任务编排"]
    end

    subgraph DOMAIN["能力层"]
        direction LR
        AGENT["agent<br/>Agent Runtime"]
        RAG["rag<br/>Hybrid Retrieval"]
        AI["ai<br/>LLM Adapter"]
        EMB["embedding<br/>Embedding Adapter"]
    end

    subgraph INFRA["基础设施层"]
        direction LR
        MSG["messaging<br/>Redis Stream / PubSub"]
        REPO["repository<br/>PostgreSQL Access"]
    end

    ENTRY ~~~ INTERFACE
    INTERFACE ~~~ APPLICATION
    APPLICATION ~~~ DOMAIN
    DOMAIN ~~~ INFRA

    SERVER --> API
    WORKER --> WORKER_APP

    API --> RT
    API --> SERVICE

    RT --> MSG

    SERVICE --> MSG
    SERVICE --> REPO
    SERVICE --> RAG

    WORKER_APP --> AGENT
    WORKER_APP --> MSG
    WORKER_APP --> REPO

    AGENT --> RAG
    AGENT --> AI

    RAG --> EMB
    RAG --> REPO
```

实线表示核心调用关系；层与层之间使用不可见布局约束，保证图始终按照入口层、接口层、应用层、能力层、基础设施层排列。

## 项目结构

```text
chatio-hub/
├── backend/
│   ├── cmd/
│   │   ├── server/              # HTTP API 与 SSE 服务
│   │   ├── worker/              # Redis Stream 异步 Worker
│   │   └── import-ark-docs/     # 知识库导入工具
│   └── internal/
│       ├── agent/               # Agent Runtime 与工具注册
│       ├── ai/                  # AI Provider 适配
│       ├── api/                 # Handler 与路由
│       ├── embedding/           # Embedding Provider
│       ├── messaging/           # Redis Stream 与 Pub/Sub 封装
│       ├── rag/                 # 文档切分、召回与 RRF
│       ├── realtime/            # SSE Broker 与鉴权
│       ├── repository/          # PostgreSQL 数据访问
│       ├── service/             # HTTP 业务服务
│       └── worker/              # 异步任务编排与重试
├── frontend/
│   ├── public/widget.js         # 可嵌入 Widget
│   └── src/                     # React 管理端与实验页面
├── deploy/nginx/                # 生产反向代理配置
├── docs/                        # 设计与使用文档
└── docker-compose.yml
```

## 本地开发

后端 API 与 Worker：

```bash
cd backend
go run ./cmd/server
go run ./cmd/worker
```

前端：

```bash
cd frontend
pnpm install
pnpm run dev
```

只做前端页面开发、暂时不启动后端时，可以开启本地 Mock 数据：

```powershell
$env:VITE_MOCK_API="true"
pnpm run dev
```

Mock 模式只在 Vite 开发环境生效，生产构建仍会请求真实后端接口。

## 测试

后端测试：

```bash
cd backend
go test ./...
```

前端类型检查与构建：

```bash
cd frontend
pnpm run build
```

Docker 服务状态与日志：

```bash
docker compose ps
docker compose logs --tail=100 backend worker frontend
```

## 安全边界

- AI Provider API Key 使用 AES-256-GCM 加密后存储。
- Widget 消息使用 `site_key + visitor_id` 校验会话所有权。
- Widget SSE 校验来源、站点与访客身份，管理端接口校验 Admin Token。
- 数据库查询使用参数化语句，接口包含消息长度、请求体大小与频率限制。
- 生产模式拒绝默认管理员 Token、默认加密密钥和不安全的 CORS 配置。
- 公开处理轨迹经过脱敏，不向访客暴露完整 Agent 执行信息。

## 当前范围

该项目目前专注于 AI 客服的核心技术链路：会话、消息、知识库、Agent、实时推送与人工接管。账号体系、工单、运营报表、计费等 SaaS 产品功能不在当前实现范围内。

## License

本项目基于 [MIT License](LICENSE) 开源。
