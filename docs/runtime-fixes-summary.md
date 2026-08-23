# 运行时阻断问题修复总结

**提交**: `fd966c1` - fix(critical): resolve runtime blocking issues

## ✅ 已修复的问题

### 1. 数据库 SQL 错误
**问题**: `repository.go:671` 引用了不存在的 `last_message` 字段

**修复**:
- 从 `CreateAssistantReply` 的 UPDATE 语句中移除 `last_message` 字段
- 只更新 `status`, `last_message_at`, `updated_at`
- 测试通过: `go test ./internal/repository` ✅

**位置**: `backend/internal/repository/repository.go:668-674`

---

### 2. Widget SSE 完整迁移
**问题**: `frontend/public/widget.js` 仍使用已删除的 WebSocket 端点

**修复**:
- ❌ 删除: `connectWebSocket()`, `disconnectWebSocket()`, `scheduleWsReconnect()`
- ❌ 删除: state.ws, state.wsReconnectTimer, state.wsReconnectAttempts, state.wsReconnectBackoff
- ✅ 新增: `connectSSE()`, `disconnectSSE()`, `scheduleSSEReconnect()`, `handleSSEEvent()`
- ✅ 新增: state.sse, state.sseReconnectTimer, state.sseReconnectAttempts, state.sseReconnectBackoff, state.sseLastEventId
- ✅ 使用 fetch + ReadableStream 实现 SSE
- ✅ SSE URL: `${config.apiBase}/api/widget/conversations/${conversationId}/events`
- ✅ Headers: `X-Chatio-Site-Key`, `X-Chatio-Visitor-ID`, `Last-Event-ID`
- ✅ SSE 连接时降低轮询频率到 15 秒
- ✅ SSE 失败 5 次后退化为正常轮询

**位置**: `frontend/public/widget.js:91-122, 972-1192`

---

### 3. SSE 断线补拉实现
**问题**: 后端读取了 `Last-Event-ID` 但没有补拉历史消息

**修复**:
- ✅ 在 `HandleSSE` 中添加 `MessageRepository` 参数
- ✅ 连接时检查 `Last-Event-ID` header
- ✅ 如果有 lastEventID，调用 `repo.ListMessages(ctx, conversationID, lastEventID, 50)`
- ✅ 将错过的消息作为 SSE 事件立即发送
- ✅ 每个消息都设置 `id:` 字段（message_id）
- ✅ 然后才开始实时订阅

**位置**: `backend/internal/realtime/handler.go:14-98`

---

### 4. CORS 和 Origin 校验
**问题**: SSE 请求需要的 headers 不在 CORS 白名单中

**修复 CORS**:
- ✅ `Access-Control-Allow-Headers` 添加: `X-Chatio-Visitor-ID`, `Last-Event-ID`
- ✅ `Access-Control-Expose-Headers` 添加: `X-Chatio-Site-Key`, `X-Chatio-Visitor-ID`, `X-Admin-Token`, `Last-Event-ID`

**位置**: `backend/internal/middleware/cors.go:28-29`

**修复 Origin 校验**:
- ✅ Widget SSE 路由添加 `originValidator.ValidateOrigin()` 中间件
- ✅ `ValidateOrigin` 支持从 `X-Chatio-Site-Key` header 提取 site_key（原本只支持 query/body）
- ✅ 校验顺序: query → header → body

**位置**: 
- `backend/internal/api/router.go:98-99`
- `backend/internal/middleware/origin.go:27-30`

---

### 5. SSE 解析器修复
**问题**: 可能丢失跨 chunk 的事件

**修复**:
- ✅ 使用 buffer 累积未完成的行
- ✅ `buffer += decoder.decode(value, { stream: true })`
- ✅ `buffer = lines.pop() || ""` 保留最后一行（可能不完整）
- ✅ 空行表示事件结束，解析并重置 currentEvent
- ✅ 支持 `id:`, `event:`, `data:` 字段
- ✅ 多行 data 字段累积（`currentEvent.data += value`）

**位置**: `frontend/public/widget.js:1017-1095`

---

## 🔧 其他改进

### Router 更新
- ✅ Widget SSE handler 现在传入 `repos` 参数用于历史消息查询
- ✅ Admin SSE handler 同样传入 `repos` 参数

**位置**: `backend/internal/api/router.go:113-116, 127-129`

### Polling 优化
- ✅ `startPolling()` 支持自定义间隔参数
- ✅ SSE 连接时使用 15 秒慢速轮询
- ✅ SSE 断开时恢复正常轮询（3秒）

**位置**: `frontend/public/widget.js:934-941`

---

## ✅ 验证清单

- [x] 后端编译成功: `go build ./cmd/server`
- [x] 后端测试通过: `go test ./internal/repository`
- [x] 前端构建成功: `npm run build`
- [x] 没有 TypeScript 错误
- [x] Git 提交完成

---

## 🚀 下一步测试

### 手动测试步骤

1. **启动后端**
   ```bash
   cd backend
   go run cmd/server/main.go
   ```

2. **启动前端**
   ```bash
   cd frontend
   npm run dev
   ```

3. **测试 Widget SSE 连接**
   - 打开嵌入 widget 的页面
   - 打开浏览器开发者工具 → Network → EventStream
   - 发送消息，观察 SSE 连接是否建立
   - 检查是否收到 AI 回复的实时推送

4. **测试断线重连**
   - 停止后端
   - 观察 widget 是否尝试重连
   - 重启后端
   - 观察是否自动恢复连接并补拉错过的消息

5. **测试 Last-Event-ID**
   - 发送消息后立即刷新页面
   - 观察是否通过 Last-Event-ID 补拉历史消息
   - 检查 Network 中 SSE 请求的 headers

6. **测试 CORS**
   - 从不同域名访问 widget
   - 检查 SSE 请求是否通过 Origin 校验
   - 验证 allowed_origins 配置生效

---

## 📝 技术细节

### SSE 事件格式

**后端发送**:
```
id: msg_123
event: message
data: {"conversation_id":"conv_1","message_id":"msg_123","message":{...}}

```

**Widget 解析**:
- 收到 `event: message` → 调用 `handleSSEEvent()`
- 解析 JSON 数据
- 提取 message 并添加到 state.messages
- 更新 state.sseLastEventId 用于重连

### 重连策略

**SSE 连接**:
- 初始 backoff: 1000ms
- 最大 backoff: 10000ms
- 最大重试次数: 5 次
- 失败后退化为轮询

**轮询**:
- SSE 连接时: 15000ms (慢速)
- SSE 失败时: 3000ms (正常)

---

## 🐛 已知限制

1. **跨浏览器兼容性**
   - 使用了 `ReadableStream` API
   - 需要现代浏览器（Chrome 43+, Firefox 65+, Safari 10.1+）
   - IE 不支持（已不在支持范围）

2. **Origin 校验**
   - SSE GET 请求需要从 header 提取 site_key
   - 不同于 POST 请求从 body 提取
   - ValidateOrigin 中间件已支持两种方式

3. **事件去重**
   - Widget 和 Admin 都基于 message.id 去重
   - 补拉历史消息可能与实时消息重复
   - 通过 `state.messages.some(m => m.id === msg.id)` 过滤

