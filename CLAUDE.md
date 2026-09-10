# ChatioHub 开发约束

## 项目定位

ChatioHub 是面向简历和技术展示的 AI 客服与文档知识库项目，重点展示：

- Web Widget 与会话所有权校验。
- Redis Stream 异步 AI 任务。
- Tool-augmented Agent。
- pgvector + 中文关键词召回 + RRF 的 Hybrid RAG。
- Redis Pub/Sub 与 SSE 实时推送。
- 人工接管和公开/管理员执行轨迹隔离。

当前不实现账号、工单、运营报表、计费和多渠道接入。不要重新加入已经删除的功能。

## 当前技术栈

- 前端：React 19、TypeScript、Vite、Tailwind CSS。
- 后端：Go、Gin、PostgreSQL、pgvector、Redis。
- 部署：Docker Compose，`server` 与 `worker` 是独立进程。

完整架构、目录结构和启动方式以根目录 [`README.md`](./README.md) 为唯一事实来源。

## 后端边界

- `cmd/server` 和 `cmd/worker` 只负责依赖组装与进程生命周期。
- `internal/api` 只处理 HTTP 参数、认证、路由和响应。
- `internal/service` 负责同步业务流程。
- `internal/worker` 负责异步任务业务流程。
- `internal/agent` 只负责模型循环和工具编排，不直接访问数据库或 Redis。
- `internal/agent/tools` 通过小接口使用知识检索、转人工等能力。
- `internal/messaging` 是 Redis Stream 和 Pub/Sub 的唯一业务封装；其他业务包不得直接使用 Redis 原始命令。
- `internal/realtime` 负责进程内 SSE 连接，不直接依赖 Redis 客户端。
- `internal/repository` 封装 PostgreSQL 查询与事务。

新增 Agent Tool 时必须：

1. 实现 `agent.Tool`。
2. 在 `tools.Factory` 中注册并配置 `MaxCalls`。
3. 校验输入，不使用动态 `eval` 或任意代码执行。
4. 为成功、非法输入和关键边界补测试。
5. 如需展示给 Widget，在 `trace_sanitizer.go` 中增加脱敏后的公开文案。

## 修改原则

- 只处理当前需求，不进行无关重构。
- 优先复用现有边界，不为单个实现增加空洞抽象。
- 不使用虚假服务状态或虚构业务数据冒充真实结果。
- 不在日志中输出 API Key、Admin Token、完整工具 Payload 或用户隐私内容。
- 代码注释使用中文；协议字段、标准名词和必要错误文本可以保留英文。
- `.env`、本地采集数据和私钥不得提交。
- 修改数据库的多个关联写入必须使用事务。
- 修改 SSE、消息队列或 Agent 时必须补对应回归测试。

## 验证命令

后端：

```bash
cd backend
gofmt -w <修改的 Go 文件>
go test ./... -count=1
go vet ./...
staticcheck ./...
```

前端：

```bash
cd frontend
pnpm run build
```

完整链路：

```bash
docker compose build backend worker frontend
docker compose up -d
docker compose ps
```

提交前还需执行 `git diff --check`、检查工作区文件，并扫描暂存区中的敏感信息。
