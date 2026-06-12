# Phase 1 验收清单

## 核心流程验收

### Widget 基础功能
- [ ] 访问 http://localhost:5173 能看到 widget launcher
- [ ] 点击 launcher 打开聊天窗口
- [ ] 发送消息能成功提交
- [ ] 消息在聊天窗口正确显示

### AI 自动回复
- [ ] Visitor 发送消息后，AI 能自动回复
- [ ] AI 回复内容通过 WebSocket 实时推送到 widget
- [ ] 多轮对话能正常进行

### AI 失败转人工
- [ ] AI 调用失败时，会话状态变为 `needs_human`
- [ ] Visitor 看到"等待人工客服"类型的提示
- [ ] 后台 Conversations 页面能看到 `needs_human` 标记（红色）

### 后台会话管理
- [ ] 访问 http://localhost:5173/admin 能登录（token: `admin-secret-token-2024`）
- [ ] Conversations 页面能看到会话列表
- [ ] 点击会话能在右侧看到消息历史
- [ ] 状态筛选：All / Needs Human / Active 能正常工作
- [ ] 搜索框能按 visitor_id / title / last_message 搜索

### 人工接管流程
- [ ] 点击 "Take Over" 按钮，状态变为 `human_active`（蓝色）
- [ ] `human_active` 状态下，admin 能发送回复
- [ ] Admin 回复通过 WebSocket 实时推送到 visitor widget
- [ ] `human_active` 状态下，visitor 发新消息，状态保持 `human_active`
- [ ] `human_active` 状态下，visitor 新消息不触发 AI 回复

### 交还 AI
- [ ] 点击 "Return to AI" 按钮，状态从 `human_active` 变为 `open`
- [ ] 交还后，visitor 发新消息，AI 重新开始自动回复

### 关闭会话
- [ ] 点击 "Close" 按钮，状态变为 `closed`
- [ ] `closed` 状态下，visitor 发消息会收到错误（400 conversation is closed）
- [ ] Widget 端显示合适的错误提示

### FAQ 管理
- [ ] Admin 能新增 FAQ
- [ ] Admin 能编辑 FAQ
- [ ] Admin 能删除 FAQ
- [ ] FAQ 能被 AI 引用回答（如果 AI Provider 配置正确）

### AI Provider 配置
- [ ] Admin 能查看 AI Provider 列表
- [ ] Admin 能添加新的 AI Provider
- [ ] Admin 能编辑 API Key
- [ ] Admin 能设置 default provider
- [ ] Admin 能禁用/启用 provider

### Widget 设置
- [ ] Admin 能修改 welcome message
- [ ] Admin 能修改 primary color
- [ ] Admin 能修改 launcher icon（文字 1-4 字符）
- [ ] 设置修改后，widget 刷新能看到变化

## 错误处理验收

### 状态码正确性
- [ ] Admin 发送空消息：400 VALIDATION_ERROR
- [ ] Admin 发送超长消息（>2000字符）：400 VALIDATION_ERROR
- [ ] Admin 向不存在的会话发消息：404 NOT_FOUND
- [ ] Admin 更新不存在的会话状态：404 NOT_FOUND
- [ ] Admin 更新会话为非法状态：400 VALIDATION_ERROR

### 边界场景
- [ ] Visitor 在网络断开后重连，消息能正常发送
- [ ] Visitor 快速连续发送多条消息，AI 不会重复回复
- [ ] Admin 同时查看多个会话，消息不会串
- [ ] 多个 visitor 同时发消息，系统能正常处理

## 性能和体验

### 响应时间
- [ ] Widget 打开速度 < 1s
- [ ] 消息发送响应 < 500ms
- [ ] AI 回复生成时间合理（取决于 Provider）
- [ ] 后台页面加载 < 2s

### UI/UX
- [ ] 消息气泡样式清晰（visitor 右侧蓝色，AI 左侧灰色，admin 左侧绿色）
- [ ] 状态 badge 颜色区分明显（needs_human 红色，human_active 蓝色）
- [ ] 按钮状态正确（disabled/loading 时不能重复点击）
- [ ] 错误提示能正确显示
- [ ] 空状态有合适的提示文案

### 移动端/小屏
- [ ] Widget 在手机屏幕上能正常显示
- [ ] 后台在小屏幕（< 1024px）上布局不崩溃
- [ ] 按钮和输入框在移动端可点击/可输入

## 数据一致性

### 状态机正确性
- [ ] 所有状态转换符合设计：
  - `open` → `pending` (visitor 发消息)
  - `pending` → `needs_human` (AI 失败)
  - `needs_human` → `human_active` (admin 接管)
  - `human_active` → `open` (交还 AI)
  - any → `closed` (关闭)
- [ ] 状态转换后，数据库记录正确
- [ ] WebSocket 推送的状态与数据库一致

### 消息完整性
- [ ] 所有 visitor 消息都入库
- [ ] 所有 AI 回复都入库
- [ ] 所有 admin 回复都入库
- [ ] sender_type 正确（visitor/assistant/admin/system）
- [ ] 时间戳正确

## 验收标准

- [ ] 以上所有核心流程测试通过
- [ ] 至少 80% 错误处理场景测试通过
- [ ] UI/UX 基本可用，无明显崩溃
- [ ] 状态机和数据一致性 100% 通过

## 测试环境

- 浏览器：Chrome 最新版
- 系统：Windows 11
- Docker：所有服务正常运行
- 数据库：PostgreSQL 干净状态
- Redis：正常运行

## 备注

测试前请确保：
1. `docker-compose up -d --build` 重建所有服务
2. 数据库迁移已执行
3. AI Provider 已配置（至少一个可用的 provider）
4. Widget settings 已初始化
