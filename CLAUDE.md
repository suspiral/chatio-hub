# ChatioHub 项目开发规范

## 项目概述

**ChatioHub** - Web Widget first, multi-channel ready AI support hub
一个以 Web Widget 为核心的多渠道 AI 客服支持平台。

### 技术栈

**Frontend**
- React 19 + TypeScript 5.7
- Vite 6
- 纯 CSS（不使用 Tailwind/CSS-in-JS）
- 目标：现代 SaaS 后台审美

**Backend**
- Go + Gin
- PostgreSQL
- Redis

**部署**
- Docker Compose

## 前端开发规范

### 必读文档

开发前端功能前，**必须先阅读**：

1. **`docs/frontend-style.md`** - 设计规范（颜色、间距、字体、组件）
2. **`docs/ai-workflow.md`** - AI 协作工作流程

### 核心原则

1. **严格遵守设计规范**
   - 不要自创设计语言
   - 使用规范中定义的颜色、间距、字体
   - 参考 Chatwoot、Stripe Dashboard、Linear 审美

2. **小步实现，频繁验证**
   - 每次只实现一个页面/模块
   - 实现后必须运行项目检查效果
   - 发现问题立即修正

3. **先设计，后实现**
   - 不要直接写代码
   - 先输出设计方案（布局、层级、组件拆分）
   - 方案确认后再实施

4. **使用 mock 数据**
   - 前端实现不依赖后端接口
   - 后期再对接真实 API

### 禁止行为

❌ 一次性生成整个项目
❌ 无关代码重构
❌ 私自更换技术栈
❌ 使用 `any` 类型（除非有充分理由）
❌ 引入未经批准的组件库
❌ 大面积渐变、玻璃拟态、过度阴影
❌ inline styles

### 质量标准

每个功能必须包含：
- ✅ Loading 状态
- ✅ Empty 状态
- ✅ Error 状态
- ✅ TypeScript 类型完整
- ✅ 移动端适配
- ✅ 无 console 错误

### 标准工作流

```
1. 理解需求 → 输出设计方案（等待确认）
2. 实现组件 → 使用 mock 数据
3. 类型检查 → npm run build
4. 运行项目 → npm run dev
5. 浏览器检查 → 布局、控制台、交互
6. 自查修正 → 对照设计规范
7. 说明变更 → 列出修改的文件
```

## 项目结构

```
chatio-hub/
├── frontend/              # React 前端
│   ├── src/
│   │   ├── components/   # 通用组件
│   │   ├── pages/        # 页面组件
│   │   ├── api/          # API 封装
│   │   └── styles/       # 全局样式
│   └── docs/             # 前端文档
│
├── backend/              # Go 后端
│   ├── cmd/
│   ├── internal/
│   └── pkg/
│
└── docs/                 # 项目文档
    ├── frontend-style.md # 前端设计规范 ⭐
    ├── ai-workflow.md    # AI 协作规范 ⭐
    └── api.md            # API 接口文档
```

## 开发环境

### 启动前端

```bash
cd frontend
npm install
npm run dev
# 访问 http://localhost:5173
```

### 启动后端

```bash
cd backend
go run cmd/server/main.go
# 访问 http://localhost:8080
```

### Docker 部署

```bash
docker-compose up -d
```

## Git 规范

### 提交信息格式

```
feat: 添加会话列表页面
fix: 修复表格分页问题
style: 优化对话气泡间距
refactor: 重构 API 请求层
docs: 更新设计规范文档
test: 添加组件单元测试
chore: 更新依赖版本
```

### 提交前检查

```bash
# TypeScript 检查
npm run build

# 查看改动
git status
git diff

# 提交
git add .
git commit -m "feat: xxx"
```

## 后端开发规范

### API 设计原则

1. RESTful 风格
2. 统一响应格式
3. 清晰的错误码
4. 完整的文档

### 响应格式

```json
{
  "success": true,
  "data": { ... },
  "error": {
    "code": "ERROR_CODE",
    "message": "错误描述"
  },
  "request_id": "uuid"
}
```

## 最佳实践

### 前端性能

- 长列表使用虚拟滚动（>100 条）
- 大组件懒加载
- 搜索框防抖（300ms）
- 合理使用 React.memo

### 错误处理

```typescript
try {
  const data = await api.getConversations();
  setData(data);
} catch (error) {
  console.error('获取失败:', error);
  setError(error.message);
  // 显示错误 UI
}
```

### 类型安全

```typescript
// ✅ 明确的类型
type Conversation = {
  id: string;
  title: string;
  status: 'active' | 'closed';
};

// ❌ 避免 any
function process(data: any) {} // 禁止
```

## 参考资源

**设计参考**
- Chatwoot - 客服系统 UI
- Stripe Dashboard - 数据展示
- Linear - 交互流畅度
- Vercel Dashboard - 整体审美

**技术文档**
- React 19: https://react.dev
- TypeScript: https://www.typescriptlang.org
- Vite: https://vitejs.dev

## 关键提醒

### 给 AI Agent 的指令

当你（AI）开发前端功能时：

1. **不要急于写代码** - 先输出设计方案
2. **必须运行项目** - 写完代码后启动开发服务器
3. **必须检查效果** - 打开浏览器查看页面
4. **严格遵守规范** - 对照 `docs/frontend-style.md`
5. **完整实现状态** - Loading/Empty/Error 必须包含
6. **说明所有变更** - 列出修改的文件和原因

### 验收标准

功能只有在以下条件全部满足时才算完成：
- [ ] 功能正常工作
- [ ] TypeScript 无错误
- [ ] 样式符合设计规范
- [ ] 三种状态完整（Loading/Empty/Error）
- [ ] 移动端适配
- [ ] 无 console 错误/警告
- [ ] 代码已提交
- [ ] 已在浏览器验证

**"代码写完但没运行" = 未完成**
**"有点小问题但功能能用" = 未完成**
**"TypeScript 报错但不影响" = 未完成**

必须全部通过验收标准！
