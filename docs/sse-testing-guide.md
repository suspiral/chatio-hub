# SSE 功能测试指南

本文档提供 SSE (Server-Sent Events) 实时消息推送功能的测试步骤。

## 前置准备

### 1. 启动后端
```bash
cd backend
go run cmd/server/main.go
```

确认看到:
```
Server starting on :8080
SSE Broker started
```

### 2. 启动前端
```bash
cd frontend
npm run dev
```

访问: http://localhost:5173

---

## 测试场景

### 场景 1: 正常 SSE 连接

**步骤**:
1. 打开浏览器开发者工具 (F12)
2. 切换到 **Network** 标签
3. 在前端页面打开 Widget
4. 发送一条消息
5. 观察 Network 中是否出现 SSE 连接

**预期结果**:
- ✅ 看到请求: `GET /api/widget/conversations/{id}/events`
- ✅ Type: `eventsource` 或 `fetch`
- ✅ Status: `200` (pending)
- ✅ Request Headers 包含:
  - `X-Chatio-Site-Key: site_demo`
  - `X-Chatio-Visitor-ID: {visitor_id}`
- ✅ Response Headers 包含:
  - `Content-Type: text/event-stream`
  - `Cache-Control: no-cache`
- ✅ AI 回复实时显示（不需要刷新）

---

### 场景 2: SSE 断线重连

**步骤**:
1. 建立 SSE 连接（参考场景 1）
2. 停止后端: `Ctrl+C`
3. 观察 Network 中 SSE 连接状态
4. 观察 Console 是否有重连日志
5. 重启后端: `go run cmd/server/main.go`
6. 观察是否自动重连

**预期结果**:
- ✅ 后端停止后，SSE 连接失败
- ✅ Console 显示: `SSE connection error: ...`
- ✅ 1秒后尝试第一次重连
- ✅ 2秒后尝试第二次重连
- ✅ 4秒后尝试第三次重连
- ✅ 重启后端后，自动重连成功
- ✅ 消息继续实时推送

---

### 场景 3: Last-Event-ID 补拉历史消息

**步骤**:
1. 发送消息: "测试消息 1"
2. 等待 AI 回复
3. 立即刷新页面 (F5)
4. 观察 Network 中新的 SSE 连接
5. 检查是否自动显示之前的消息

**预期结果**:
- ✅ 新 SSE 请求的 Headers 包含: `Last-Event-ID: {message_id}`
- ✅ 页面加载后立即显示历史消息
- ✅ 没有消息重复
- ✅ Console 无错误

**检查点**:
```javascript
// 在 Console 中检查
window.ChatioHub._state.sseLastEventId
// 应该返回最后一条消息的 ID
```

---

### 场景 4: SSE 失败退化为轮询

**步骤**:
1. 修改后端代码，让 SSE 端点返回 500 错误
2. 打开 Widget 并发送消息
3. 观察重连行为
4. 等待 5 次重连失败
5. 观察是否退化为轮询

**预期结果**:
- ✅ 尝试 5 次 SSE 重连（1s, 2s, 4s, 8s, 10s）
- ✅ 5 次失败后停止 SSE 重连
- ✅ 自动启动轮询（3秒间隔）
- ✅ 通过轮询仍能收到消息（延迟 3 秒）
- ✅ Console 显示: `SSE connection error: SSE connection failed: 500`

---

### 场景 5: 多标签页同时连接

**步骤**:
1. 打开第一个标签页，启动 Widget
2. 发送消息创建会话
3. 复制 URL 打开第二个标签页
4. 在第一个标签页发送消息
5. 观察第二个标签页是否收到

**预期结果**:
- ✅ 两个标签页都建立 SSE 连接
- ✅ 在任一标签页发送消息，另一个标签页实时收到
- ✅ 不会出现消息重复
- ✅ 每个标签页的 visitor_id 相同

---

### 场景 6: Origin 校验

**步骤**:
1. 确保后端配置了 allowed_origins
2. 从允许的域名访问 Widget
3. 从不允许的域名访问 Widget（修改 hosts 文件）
4. 观察 SSE 连接是否被拒绝

**预期结果**:
- ✅ 允许的域名: SSE 连接成功
- ✅ 不允许的域名: SSE 返回 403
- ✅ Console 显示: `SSE connection error: SSE connection failed: 403`
- ✅ 自动退化为轮询

---

## 调试技巧

### 查看 SSE 事件流

在 Chrome DevTools:
1. Network → 找到 SSE 请求
2. 点击请求名称
3. 切换到 **EventStream** 标签
4. 实时查看服务器推送的事件

示例输出:
```
event: connected
data: {"status":"connected"}

id: msg_123
event: message
data: {"conversation_id":"conv_1","message_id":"msg_123","message":{...}}

: ping
```

### Console 日志

Widget 会输出关键日志:
```javascript
SSE connection error: ...
SSE message parse error: ...
```

### 检查 SSE 状态

```javascript
// 在 Console 中
window.ChatioHub._state.sse
// 如果连接，返回 { abortController: AbortController }
// 如果断开，返回 null

window.ChatioHub._state.sseLastEventId
// 返回最后收到的事件 ID

window.ChatioHub._state.sseReconnectAttempts
// 返回重连尝试次数 (0-5)
```

---

## 性能验证

### SSE vs 轮询对比

**SSE 连接时**:
- 消息延迟: < 100ms
- 网络请求: 1 个长连接 + 15秒轮询
- 服务器压力: 低（仅推送时发送）

**纯轮询时**:
- 消息延迟: 0-3秒
- 网络请求: 每 3 秒 1 次
- 服务器压力: 中（持续轮询）

### 监控指标

在后端查看:
```bash
# SSE 活跃连接数
curl http://localhost:8080/api/system/ready | jq '.sse_connections'

# 内存使用
ps aux | grep server
```

---

## 常见问题

### Q: SSE 连接一直失败
**A**: 检查:
1. CORS 配置是否包含 `X-Chatio-Site-Key`, `X-Chatio-Visitor-ID`
2. Origin 是否在 allowed_origins 中
3. 后端是否正常运行
4. 浏览器是否支持 ReadableStream

### Q: 消息重复显示
**A**: 检查:
1. 是否有多个 SSE 连接
2. 轮询是否与 SSE 同时运行
3. 补拉历史消息是否正确去重

### Q: 刷新后消息丢失
**A**: 检查:
1. `Last-Event-ID` header 是否正确发送
2. 后端是否实现历史消息补拉
3. localStorage 是否存储了 conversation_id

### Q: SSE 连接卡在 pending
**A**: 这是正常的！SSE 是长连接，会一直保持 pending 状态直到:
- 客户端主动断开
- 服务器关闭
- 网络超时

---

## 压力测试

### 并发连接测试

```bash
# 启动 100 个并发 SSE 连接
for i in {1..100}; do
  curl -N -H "X-Chatio-Site-Key: site_demo" \
       -H "X-Chatio-Visitor-ID: visitor_$i" \
       "http://localhost:8080/api/widget/conversations/test_$i/events" &
done
```

**预期**:
- ✅ 所有连接成功建立
- ✅ 服务器 CPU < 50%
- ✅ 内存增长 < 100MB
- ✅ 响应时间 < 200ms

---

## 自动化测试

TODO: 添加 E2E 测试脚本

```javascript
// Playwright 示例
test('SSE real-time message push', async ({ page }) => {
  await page.goto('http://localhost:5173')
  await page.click('#chatio-widget-launcher')
  await page.fill('#message-input', 'Hello')
  await page.press('#message-input', 'Enter')
  
  // 等待 SSE 推送的 AI 回复
  const reply = await page.waitForSelector('.message-assistant', { timeout: 5000 })
  expect(await reply.textContent()).toContain('Hi')
})
```

