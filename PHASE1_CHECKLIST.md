# Phase 1 验收清单

> **注意**：本清单写于早期阶段，部分测试项（如 FAQ 管理）对应的功能已移除。保留此文档作为历史参考。

## 测试环境

- 浏览器：Chrome 最新版
- 系统：Windows 11
- Docker：所有服务正常运行 `docker-compose up -d --build`
- 数据库：PostgreSQL 干净状态
- Redis：正常运行
- Admin Token: `dev-admin-token`

## 核心流程验收

### Widget 基础功能

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| Widget 页面加载 | 访问 http://localhost:5173/lab/widget | 页面显示 widget launcher | | |
| 打开聊天窗口 | 点击 launcher | 聊天窗口打开，显示欢迎消息 | | |
| 发送消息 | 输入 "Hello" 并发送 | 消息在窗口正确显示 | | |
| 消息状态 | 检查消息发送状态 | 显示 "sent" 或时间戳 | | |

### AI 自动回复

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| AI 回复触发 | Visitor 发送消息 "你好" | 3-5秒内收到 AI 回复 | | |
| 实时推送 | 观察消息出现方式 | AI 回复通过 WebSocket 实时出现 | | |
| 多轮对话 | 连续发送 3 条消息 | 每条都有 AI 回复 | | |
| 消息排序 | 检查消息顺序 | Visitor 右侧蓝色，AI 左侧灰色 | | |

### AI 失败转人工

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| 模拟 AI 失败 | 禁用所有 AI Provider 或设置错误 API key | Visitor 发消息后会话状态变 `needs_human` | | 需要重启 worker |
| 后台标记 | 打开 Admin Dashboard → Conversations | 会话显示红色 `needs_human` badge | | |
| 筛选功能 | 点击 "Needs Human" 筛选 | 只显示 `needs_human` 状态会话 | | |

### 后台会话管理

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| 后台登录 | 访问 http://localhost:5173，输入 token `dev-admin-token` | 成功登录，显示 Dashboard | | |
| 会话列表 | 进入 Conversations 页面 | 显示所有会话，每个会话有 title、visitor_id、status、时间 | | |
| 选择会话 | 点击任意会话 | 右侧显示完整消息历史 | | |
| 状态筛选 | 依次点击 All / Needs Human / Active | 列表正确筛选 | | |
| 搜索功能 | 输入 visitor_id 或关键词 | 搜索结果正确 | | |
| 自动刷新 | 等待 5 秒 | 会话列表自动刷新 | | |

### 人工接管流程

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| Take Over | 选择会话，点击 "Take Over" | 状态变为 `human_active`（蓝色） | | |
| Admin 发送回复 | 输入消息并点击 Send | 消息成功发送，列表显示绿色 admin 标签 | | |
| 实时推送到 Widget | 在 widget 端检查 | Admin 回复实时出现在 widget | | |
| Visitor 发新消息 | Widget 发送新消息 | 状态保持 `human_active`，不触发 AI | | |
| 验证无 AI 回复 | 检查消息列表 | visitor 消息后没有 AI 回复 | | |

### 交还 AI

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| Return to AI | `human_active` 会话点击 "Return to AI" | 状态变为 `open` | | |
| 恢复 AI 回复 | Widget 发送新消息 | AI 重新自动回复 | | |

### 关闭会话

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| Close | 任意会话点击 "Close" | 状态变为 `closed` | | |
| 拒收消息 | Widget 尝试发送消息 | 收到 400 错误 "conversation is closed" | | |
| 错误提示 | 检查 widget 显示 | 显示友好错误提示 | | |

### FAQ 管理

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| 查看 FAQ | Admin Dashboard → FAQs | 显示 FAQ 列表 | | |
| 新增 FAQ | 点击 Add，输入问题/答案/关键词 | 成功创建 | | |
| 编辑 FAQ | 点击 Edit，修改内容 | 成功更新 | | |
| 删除 FAQ | 点击 Delete | 成功删除 | | |
| 启用/禁用 | Toggle enabled 开关 | 状态正确切换 | | |

### AI Provider 配置

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| 查看 Providers | Admin Dashboard → AI Providers | 显示 provider 列表，至少有 mock | | |
| 添加 Provider | 点击 Add，选择类型，输入配置 | 成功创建 | | |
| 设置 Default | 勾选 "Set as default" | 该 provider 标记为 default | | |
| 编辑 API Key | 修改已有 provider 的 key | 成功更新（加密存储） | | |
| 删除 Provider | 删除非 default provider | 成功删除 | | |

### Widget 设置

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| 查看设置 | Admin Dashboard → Widget Settings | 显示当前配置 | | |
| 修改 Welcome Message | 修改欢迎语并保存 | 刷新 widget 页面，显示新欢迎语 | | |
| 修改 Primary Color | 修改主题色并保存 | Widget 颜色变化 | | |
| 修改 Icon Type | 切换 Text / Preset Icons | 预览和实际 widget 正确显示 | | |
| 选择内置图标 | 选择 chat/bot/headset/sparkles/help | 图标正确显示在 launcher 上 | | |
| 修改文字图标 | Icon Type=Text，输入 1-4 字符 | Widget launcher 显示文字 | | |
| Launcher Style Circle | 选择 Circle 样式 | launcher 显示为圆形按钮 | | |
| Launcher Style Pill | 选择 Pill 样式 | launcher 显示为胶囊形按钮 | | |
| Launcher Style Wordmark Ring | 选择 Wordmark Ring 样式 | launcher 显示环绕文字 + 中心图标 | | |
| Background Style Solid | 选择 Solid | launcher 背景为纯色 | | |
| Background Style Translucent | 选择 Translucent | launcher 背景半透明 | | |
| Background Style Transparent | 选择 Transparent | launcher 背景透明 | | 仅 wordmark-ring 推荐 |
| Transparent + Wordmark Ring | Transparent + Wordmark Ring | 中心图标无背景圆盘，纯图标 + 环绕文字 | | |
| Launcher 初次加载动画 | 刷新页面，观察 launcher 出现 | 轻微旋转缩放 intro 动画 | | |
| 动画尊重用户设置 | 系统开启"减少动效"，刷新页面 | 无 intro 动画 | | macOS/Windows 辅助功能 |
| 预览一致性 | 修改设置，观察预览 | 预览与实际 widget 一致 | | 预览不显示 intro 动画 |

## 错误处理验收

### 状态码正确性

| 测试项 | 操作 | 预期状态码 | 实际结果 | 备注 |
|-------|-----|-----------|---------|------|
| Admin 发送空消息 | POST 空 content | 400 VALIDATION_ERROR | | |
| Admin 发送超长消息 | POST >2000 字符 | 400 VALIDATION_ERROR | | |
| Admin 向不存在会话发消息 | POST 到错误 conversation_id | 404 NOT_FOUND | | |
| Admin 更新不存在会话 | PATCH 错误 conversation_id | 404 NOT_FOUND | | |
| Admin 更新为非法状态 | PATCH status="invalid" | 400 VALIDATION_ERROR | | |

### 边界场景

| 测试项 | 操作步骤 | 预期结果 | 实际结果 | 备注 |
|-------|---------|---------|---------|------|
| 快速连续发送 | Widget 连续发 5 条消息 | 所有消息入库，AI 回复不重复 | | |
| 同时查看多会话 | Admin 打开多个浏览器 tab | 消息不串，各自正确 | | |
| 多 Visitor 同时发送 | 多个 widget 同时发消息 | 系统正常处理，无阻塞 | | |

## 性能和体验

### 响应时间

| 测试项 | 操作 | 目标时间 | 实际结果 | 备注 |
|-------|-----|---------|---------|------|
| Widget 打开速度 | 点击 launcher | < 1s | | |
| 消息发送响应 | 发送消息到显示 | < 500ms | | |
| AI 回复时间 | visitor 消息到 AI 回复 | < 10s（取决于 Provider） | | 使用 mock 应该 < 2s |
| 后台页面加载 | 打开 Conversations | < 2s | | |

### UI/UX

| 测试项 | 检查项 | 预期 | 实际结果 | 备注 |
|-------|-------|-----|---------|------|
| 消息气泡样式 | visitor/AI/admin 区分 | visitor 右蓝，AI 左灰，admin 左绿 | | |
| 状态 badge 颜色 | needs_human/human_active | needs_human 红色，human_active 蓝色 | | |
| 按钮禁用状态 | 发送中/加载中 | 按钮 disabled，有 loading 提示 | | |
| 错误提示 | 发送失败等 | 显示清晰错误信息 | | |
| 空状态提示 | 无会话/无消息 | 有友好的空状态提示 | | |

### 移动端/小屏

| 测试项 | 操作 | 预期 | 实际结果 | 备注 |
|-------|-----|-----|---------|------|
| Widget 手机屏幕 | 用 Chrome DevTools 切换到手机模式 | Widget 正常显示和交互 | | |
| 后台小屏 | 浏览器窗口缩小到 < 1024px | 布局不崩溃，可滚动 | | |
| 按钮可点击 | 移动端点击按钮/输入框 | 可正常点击和输入 | | |

## 数据一致性

### 状态机正确性

| 测试场景 | 当前状态 | 操作 | 预期新状态 | 实际结果 | 备注 |
|---------|---------|-----|-----------|---------|------|
| Visitor 发消息 | open | visitor 消息 | pending | | |
| AI 失败 | pending | AI error | needs_human | | |
| Admin 接管 | needs_human | Take Over | human_active | | |
| Admin 接管后 visitor 消息 | human_active | visitor 消息 | human_active | | 不变 |
| 交还 AI | human_active | Return to AI | open | | |
| 关闭会话 | any | Close | closed | | |
| 关闭后发消息 | closed | visitor 消息 | 拒绝 | | 状态不变 |

### 消息完整性

| 测试项 | 检查 | 预期 | 实际结果 | 备注 |
|-------|-----|-----|---------|------|
| Visitor 消息入库 | 数据库 messages 表 | sender_type=visitor | | |
| AI 回复入库 | 数据库 messages 表 | sender_type=assistant | | |
| Admin 回复入库 | 数据库 messages 表 | sender_type=admin | | |
| 时间戳正确 | created_at 字段 | 符合实际发送时间 | | |
| ExternalID 去重 | 重复 client_message_id | 只插入一次 | | |

## 验收标准

- [ ] 所有核心流程测试通过
- [ ] 至少 90% 错误处理场景测试通过
- [ ] UI/UX 基本可用，无明显崩溃或交互问题
- [ ] 状态机和数据一致性 100% 通过
- [ ] 文档和实际实现一致

## 备注

**测试前准备：**
1. 清空数据库：`docker-compose down -v && docker-compose up -d --build`
2. 确认所有服务健康：`curl http://localhost:8080/api/system/health`
3. 配置至少一个可用的 AI Provider（或使用 mock）

**问题记录：**
- 在此记录测试中发现的问题
- 标注问题严重程度：Critical / Major / Minor
- 记录问题复现步骤
