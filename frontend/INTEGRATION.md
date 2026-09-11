# 前端联调

沿用 shadcn-admin 的布局和组件。业务请求由 `lib/api.ts` 统一处理，TanStack Query 管理请求状态与缓存；SSE 使用独立的 fetch 流，不放进 Query 的普通请求生命周期。

## 本地启动

仓库根目录启动已有后端服务（不启动前端容器，避免占用同一端口）：

```powershell
docker compose up -d postgres redis backend worker
cd frontend
pnpm install --frozen-lockfile
pnpm dev
```

访问终端显示的开发地址，建议使用 `http://localhost:5173`。Vite 将 `/api` 代理到 `127.0.0.1:8080`。如果端口被占用，先停止重复前端实例；不要随意换端口，否则 Widget 的允许来源可能不匹配。

管理员令牌取自本地后端配置，前端不硬编码令牌。令牌只存当前标签页 sessionStorage，请求使用 `X-Admin-Token` 请求头。401/403 会退出并清理 Query 缓存。

开发环境保留“仅预览前端”入口，不发起受保护的业务请求。生产构建没有这个入口。开发工具浮层需显式设置 `VITE_SHOW_DEVTOOLS=true` 才显示。

## 页面与接口

| 页面 | 当前数据来源 | 功能 |
| --- | --- | --- |
| 仪表盘 | `/api/admin/stats`；仅开发预览使用样本 | 真实指标、趋势、待接管与知识库快照；耗时未采集显示暂无数据 |
| 会话中心 | `/api/admin/conversations` | 服务端分页、搜索、状态筛选、历史分页、客服回复、接管、关闭 |
| 会话实时消息 | `/api/admin/conversations/:id/events` | SSE 增量、完成替换、去重、重连后补历史 |
| 知识库 | `/api/admin/knowledge/documents` | 分页、状态筛选、新建、详情、切片、重新索引、二次确认删除 |
| 组件体验 | 站点配置 + `/api/widget/*` | 独立 iframe 内运行真实 Widget，手机/桌面预览 |

知识库没有假全局搜索，也没有额外检索测试页面。新建/重新索引返回 HTTP 200 时仍需检查文档的 `status`，索引失败会单独提示。

Widget 恢复自模板迁移前的源码。预览仅指定 `siteKey` 与 `apiBase`，外观从数据库读取，管理员令牌不传给 iframe。`pnpm dev` 和 `pnpm build` 自动生成 `public/widget.js`，此产物不入库。会话与访客身份仍由原 Widget 按站点保存到浏览器本地存储。

## 验证

```powershell
pnpm lint
$env:TEST_BROWSER_CHANNEL='chrome' # 使用已安装 Chrome；有 Playwright Chromium 时可省略
pnpm test
pnpm build
```

生产构建由恢复的 Dockerfile/Nginx 提供静态资源与同源 API 代理，SSE 禁用缓冲。构建产物中不包含本地环境令牌。

端到端检查：组件体验发送问题 → 会话中心观察流式回复和执行轨迹 → 人工接管并回复 → Widget 收到人工消息 → 刷新确认历史恢复。新建、重建索引会调用真实 Embedding 服务并产生用量，测试不要重建现有全部知识库。
