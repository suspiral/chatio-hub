# ChatioHub

**Web Widget first, multi-channel ready 的 AI 客服支持平台。**

以可嵌入网页的 Widget 为核心,用 Tool-augmented Agent + Hybrid RAG 自动处理常见问题,复杂场景无缝转人工。后端 Go + Gin,前端 React 19,数据层 PostgreSQL(pgvector)+ Redis(Stream + Pub/Sub)。

> 这是个面向求职展示的全栈项目,重点在**架构决策的可解释性**:每个组件为什么这样拆、失败时怎么办、如何水平扩展。

---

## ✨ 核心能力

- **可嵌入 Widget**:`widget.js`(vanilla JS + Shadow DOM)一行 script 接入客户网站,支持 pill/circle/bubble/wordmark-ring 启动器 + popup/sidebar/fullscreen 面板布局
- **Tool-augmented Agent**:多轮 tool loop(`knowledge_search` / `create_ticket` / `request_human_handoff`),`maxToolCalls` 上限防死循环,标准 `role=tool` + `tool_call_id` 回传
- **Hybrid RAG**:文档 chunk 切分(markdown 标题 + overlap)+ pgvector 向量召回 + 关键词召回,RRF 融合,相似度阈值过滤,带溯源
- **多模型 Embedding**:`Embedder` 接口抽象 Jina / OpenAI,配置切换不重建索引逻辑
- **实时闭环**:访客 + 客服双向 WebSocket,Redis Pub/Sub 广播,断线指数退避重连 + 轮询兜底
- **人工接管**:状态机驱动(open / pending / needs_human / human_active / closed),AI 失败自动转人工
- **多 Provider AI**:OpenAI 兼容 / Anthropic / Gemini / Mock,API key AES-256-GCM 加密存储

---

## 🏗️ 架构

```
┌──────────┐  WS(visitor_id)  ┌──────────┐  WS(admin token)  ┌──────────┐
│ 访客     │ ◄──────────────► │  server  │ ◄────────────────► │ 客服     │
│ widget.js│      HTTP         │  (Go)    │       HTTP         │ admin    │
└──────────┘                   └────┬─────┘                     └──────────┘
                                    │
              ┌─────────────────────┼─────────────────────┐
              │ 写消息+会话(单事务) │ XADD 任务            │ pubsub 订阅
              ▼                     ▼                     ▼
        ┌──────────┐         ┌─────────────┐        ┌─────────────┐
        │PostgreSQL│         │ Redis Stream│        │ Redis Pub/Sub│
        │ +pgvector│         │ (任务队列)   │        │ (事件广播)   │
        └──────────┘         └──────┬──────┘        └─────────────┘
            ▲                        │ XReadGroup              ▲
            │ chunk+embedding        ▼                         │ publish
            │                 ┌──────────┐                     │
            └─────────────────│  worker  │ ──── 生成回复 ──────┘
                              │  (Go AI) │
                              └────┬─────┘
                                   ▼
                            ┌──────────────┐
                            │ AI Provider  │
                            │ (OpenAI/Jina)│
                            └──────────────┘
```

**两条 Redis 用途互补**:
- **Stream**(server → worker):任务队列,每条只一个 worker 消费,ACK + pending 重投,支持多 worker 水平扩展
- **Pub/Sub**(worker → server):事件广播,所有 server 实例都收,各自按 conversationID 推给持有的 WS 客户端,支持多 server 水平扩展

---

## 🎯 关键设计决策

| 决策 | 为什么 |
|------|--------|
| **Agent 用真 loop 而非固定 2 轮** | 工具结果可能触发新工具调用,固定轮次丧失 agent 能力;`maxToolCalls=3` 防死循环 |
| **WS 当通知,数据走 HTTP** | WS 事件字段不全(只有 5 个),收到推送后 HTTP refetch 拿完整消息,乐观 tempID 能正确替换 |
| **Stream + Pub/Sub 分离** | 任务不能丢(Stream ACK + pending 重投),事件要广播(Pub/Sub);合并任一都有缺陷 |
| **Hybrid RAG + RRF** | 纯向量召回精度有限,纯关键词不懂语义;RRF 融合让"语义+词形双命中"的 chunk 排前 |
| **chunk 切分带 overlap** | 防止句子在切断处丢失上下文,两边 embedding 都拿到完整语义 |
| **消息插入 + 会话状态更新包进事务** | 崩溃不留"消息已存但会话状态过时"的不一致 |
| **生产 config 启动校验** | `APP_ENV=production` 时强制 `ADMIN_TOKEN`/`ENCRYPTION_KEY`/CORS 非默认,失败 fast exit |
| **WS 鉴权用 query param** | 浏览器 WS 握手不能带自定义 header,visitor_id 校验会话归属,admin token 常量时间比较 |

---

## 🚀 快速开始

### 前置
- Docker & Docker Compose
- (本地开发)Go 1.21+ / Node.js 18+

### 一键启动

```bash
docker compose up -d --build
```

启动:Backend(8080)/ Worker / Frontend(5173)/ PostgreSQL(5432)/ Redis(6379)。

### 访问

- **Admin 后台**:http://localhost:5173(Admin Token: `dev-admin-token`)
- **Widget 沙盒**:后台 → Widget 沙盒页(iframe 加载真实 `widget.js`)
- **健康检查**:`curl http://localhost:8080/api/system/health`

### 配置 AI Provider

后台 → AI Providers → 添加(OpenAI 兼容 / Anthropic / Gemini),填 API key,设为默认。开发模式有 Mock provider 可免 key 测试。

### 配置 Embedding(RAG)

`.env` 或 docker-compose 设:
```env
EMBEDDING_PROVIDER=dashscope     # dashscope | openai | jina
DASHSCOPE_API_KEY=sk-...         # 阿里云百炼 key(或 OPENAI_API_KEY / JINA_API_KEY)
EMBEDDING_MODEL=text-embedding-v4  # 或 text-embedding-3-small / jina-embeddings-v3
EMBEDDING_DIMENSIONS=768         # 需与 knowledge_chunks 列维度一致
```

**推荐**:阿里云百炼 text-embedding-v4(Qwen3-Embedding,768 维,国内直连,无需 VPN)。OpenAI text-embedding-3-small 备选(MTEB top 5,需 VPN)。

### 上传知识库文档

后台 → 知识库 → 文档 tab → 粘贴文档(markdown 支持)→ 自动切分 + 向量化 + 入库。FAQ tab 保留快速 Q&A。

---

## 📖 数据流

### 访客发消息 → AI 回复

```
访客发消息(HTTP)
  → server 写消息+会话(事务)+ XADD 任务到 Stream
  → worker XReadGroup 消费 → agent loop(knowledge_search 取 chunks)→ 调 AI 生成回复
  → worker 写回复 + publish 到 Pub/Sub
  → server 订阅收到 → hub 按会话广播 → 访客 + 客服 WS 客户端同时刷新
```

### AI 失败

- 重试 3 次(指数退避 1s/2s/4s,防打爆 provider)
- 耗尽后创建 fallback 回复 + 会话置 `needs_human`,客服看到告警接管

### 人工接管

客服点"接管" → 状态 `human_active` → 访客后续消息不再触发 AI,客服实时回复(WS 推送)。

---

## 🛠️ 本地开发

### 后端

```bash
cd backend
go mod tidy
go run ./cmd/server    # API server
go run ./cmd/worker    # worker(另一终端)
go test ./...          # 测试
```

### 前端

```bash
cd frontend
npm install
npm run dev            # Vite dev server(改样式秒级热更新)
npm run build          # 类型检查 + 生产构建
```

> 调前端样式不需要 docker,`npm run dev` 即可。要测真实数据/WS,后端 + Redis + PG 跑着(docker 或本地)。

### Migration

启动时自动跑(`CREATE TABLE IF NOT EXISTS` + `pg_advisory_lock` 防并发),无需手动执行。schema 语句包进单事务,失败整体回滚。

---

## 📦 项目结构

```
chatio-hub/
├── backend/
│   ├── cmd/
│   │   ├── server/          # HTTP API + WS 入口
│   │   ├── worker/          # AI 任务消费者入口
│   │   └── generate-embeddings/  # FAQ embedding 工具
│   ├── internal/
│   │   ├── agent/           # Tool-augmented agent runtime + tools
│   │   ├── ai/              # Provider 抽象(OpenAI/Anthropic/Gemini/Mock)
│   │   ├── api/             # HTTP handlers + router
│   │   ├── config/          # 配置 + 生产校验
│   │   ├── embedding/       # Embedder 接口 + Jina/OpenAI
│   │   ├── middleware/       # CORS / admin token / request id
│   │   ├── model/           # 领域模型
│   │   ├── queue/           # Redis Stream 封装 + pending 恢复
│   │   ├── rag/             # chunker + hybrid retriever(RRF)
│   │   ├── repository/      # 数据访问(事务 + pgvector 检索)
│   │   ├── service/         # 业务逻辑(widget/admin/worker/knowledge)
│   │   ├── storage/         # PG/Redis 连接 + AES 加密
│   │   └── websocket/       # WS hub + pubsub + 鉴权
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── pages/           # admin 页面(overview/conversations/knowledge/...)
│   │   ├── components/      # 共享 UI
│   │   ├── hooks/           # useConversationSocket 等
│   │   ├── api.ts           # API 封装
│   │   └── styles.css       # 设计令牌
│   └── public/
│       ├── widget.js        # 生产嵌入 SDK(Shadow DOM)
│       └── examples/widget-test.html  # 嵌入示例
├── docs/                    # 设计规范 + 架构文档
└── docker-compose.yml
```

---

## 🔒 生产部署

`APP_ENV=production` 时启动校验(失败直接退出):
- `ADMIN_TOKEN` 非默认值
- `ENCRYPTION_KEY` 非 32 字节默认值
- `CORS_ALLOWED_ORIGINS` 非通配 `*`(具体域名)

部署清单:
- [ ] 设 `APP_ENV=production` + 上述密钥/CORS
- [ ] 配 `EMBEDDING_API_KEY` + `EMBEDDING_DIMENSIONS`(与 schema 一致)
- [ ] nginx 前置终止 TLS + WS 反向代理
- [ ] PostgreSQL volume 持久化 + 备份
- [ ] `allowed_origins` 绑定客户域名(WS CheckOrigin 校验)

---

## 🧪 测试

```bash
cd backend && go test ./...     # config/service/rag/ai/storage 单元测试
cd frontend && npm run build    # TypeScript 类型检查
```

已覆盖:config 生产校验、service 状态机/校验、rag chunker/RRF、ai provider 错误脱敏、storage 加密。

---

## 🗺️ Roadmap

**已完成(Phase 1)**:Widget + AI Agent + RAG + 人工接管 + 多 Provider + WS 实时

**计划中**:
- [ ] admin 用户体系(JWT 登录,替代 shared token)
- [ ] 图标单一数据源(后端 validPresets 为权威)
- [ ] launcher 注册表(消除 if/else,新风格只注册函数)
- [ ] 递归 chunk 切分(标题→段落→句子→token)
- [ ] widget.js 迁 TS + 构建管线 + 版本号
- [ ] 多站点 CRUD + Install 嵌入代码面板
- [ ] 公开端点速率限制

---

## 📄 License

This project is licensed under the [MIT License](LICENSE).
