# AI 前端开发协作规范

## 核心原则

**小步实现，频繁验证**
- 每次只实现一个页面或模块
- 实现后必须运行项目检查效果
- 发现问题立即修正，不要堆积

**规范优先，不要创新**
- 严格遵守 `docs/frontend-style.md` 设计规范
- 不要自创设计语言
- 不要引入未经批准的新组件库

## 禁止行为

❌ **禁止一次性生成整个项目**
❌ **禁止无关重构**（只改需求相关的代码）
❌ **禁止私自更换技术栈**
❌ **禁止引入大型依赖**（除非说明原因并获批）
❌ **禁止使用 `any` 类型**（除非有充分理由）
❌ **禁止写 inline styles**（必须用 CSS 类）
❌ **禁止编造后端接口**（使用 mock 数据）

## 标准工作流程

### 第一步：理解需求并设计

**输出设计方案，不要直接写代码**

```markdown
## 页面: Conversations 列表

### 布局结构
- 顶部：搜索框 + 状态筛选 + 刷新按钮
- 主体：表格（会话ID、访客、状态、最后消息、时间）
- 底部：分页器

### 信息层级
1. 会话标题 - 最突出（font-semibold, 14px）
2. 状态 Tag - 次要（colored badge）
3. 时间戳 - 辅助（gray-600, 12px）

### 组件拆分
- ConversationsPage.tsx（页面容器）
- ConversationsTable.tsx（表格）
- ConversationStatusBadge.tsx（状态标签）
- useConversations.ts（数据 hook）

### 交互状态
- Loading: 显示骨架屏
- Empty: "暂无会话" + 引导按钮
- Error: 错误提示 + 重试按钮
```

等待确认后再实施。

### 第二步：实现组件

**使用 mock 数据，不依赖后端**

```typescript
// ❌ 错误 - 直接调接口
const data = await api.getConversations();

// ✅ 正确 - 先用 mock
const mockData: Conversation[] = [
  { id: '1', title: '用户咨询', status: 'active', ... },
  { id: '2', title: '技术支持', status: 'closed', ... },
];
```

### 第三步：类型检查

```bash
# 运行 TypeScript 检查
npm run build

# 确保没有类型错误
```

### 第四步：运行项目并检查

```bash
# 启动开发服务器
npm run dev

# 打开浏览器访问 http://localhost:5173
# 检查：
# 1. 页面是否正常渲染
# 2. 控制台是否有错误
# 3. 布局是否符合设计规范
# 4. 间距是否统一
# 5. 交互状态是否完整
```

### 第五步：自查并修正

**对照设计规范检查**

- [ ] 颜色使用是否符合设计系统
- [ ] 间距是否使用 8 的倍数
- [ ] 字体大小和字重是否规范
- [ ] 按钮高度是否足够（最小 36px）
- [ ] 圆角是否统一
- [ ] Loading/Empty/Error 状态是否完整
- [ ] 移动端是否适配

**发现问题立即修正，直到通过检查**

## 文件组织规范

```
src/
  components/          # 通用组件
    Button/
      Button.tsx
      Button.module.css
    Table/
    Badge/
  
  pages/              # 页面组件
    Conversations/
      ConversationsPage.tsx
      ConversationsTable.tsx
      useConversations.ts
    
  api/                # API 层
    types.ts          # 类型定义
    client.ts         # 请求封装
    endpoints/
      conversations.ts
  
  styles/             # 全局样式
    variables.css     # CSS 变量
    global.css        # 全局样式
```

## 代码风格

### 组件结构

```typescript
// ✅ 标准结构
export function ConversationsTable({ data, loading }: Props) {
  // 1. hooks
  const [selected, setSelected] = useState<string[]>([]);
  
  // 2. derived state
  const hasData = data.length > 0;
  
  // 3. handlers
  function handleSelect(id: string) {
    // ...
  }
  
  // 4. effects
  useEffect(() => {
    // ...
  }, []);
  
  // 5. early returns
  if (loading) return <Loading />;
  if (!hasData) return <Empty />;
  
  // 6. main render
  return (
    <div className="table-wrapper">
      {/* ... */}
    </div>
  );
}
```

### 命名规范

```typescript
// 组件：PascalCase
function ConversationCard() {}

// 函数：camelCase，动词开头
function handleClick() {}
function fetchConversations() {}

// 常量：UPPER_SNAKE_CASE
const MAX_PAGE_SIZE = 50;

// 类型：PascalCase
type ConversationStatus = 'active' | 'closed';

// CSS 类：kebab-case
.conversation-card {}
.status-badge {}
```

### TypeScript 规范

```typescript
// ✅ 明确的类型定义
type ConversationProps = {
  id: string;
  title: string;
  status: 'active' | 'closed' | 'pending';
  onSelect?: (id: string) => void;
};

// ❌ 避免 any
function process(data: any) {} // 禁止

// ✅ 使用具体类型
function process(data: Conversation) {}

// ❌ 避免类型断言（除非必要）
const value = data as string; // 尽量避免

// ✅ 类型守卫
if (typeof data === 'string') {
  // TypeScript 自动推断
}
```

## 变更管理

### 每次修改后必须说明

```markdown
## 变更说明

**修改文件**
- src/pages/Conversations/ConversationsPage.tsx（新增）
- src/components/Table/Table.tsx（新增）
- src/api/endpoints/conversations.ts（新增）

**主要改动**
- 实现了会话列表页面
- 新增了通用表格组件
- 添加了会话相关 API 封装

**未修改**
- 没有改动现有组件
- 没有更改路由配置
```

### Git 提交规范

```bash
# 提交前检查
git status
git diff

# 清晰的提交信息
git commit -m "feat: 添加会话列表页面"
git commit -m "fix: 修复表格分页问题"
git commit -m "style: 优化会话卡片间距"

# 类型前缀
feat:     新功能
fix:      修复
style:    样式调整
refactor: 重构
docs:     文档
test:     测试
chore:    构建/工具
```

## 性能考虑

### 必须做的优化

```typescript
// ✅ 长列表虚拟滚动（超过 100 条）
import { VirtualList } from 'react-virtual';

// ✅ 大组件懒加载
const HeavyComponent = lazy(() => import('./Heavy'));

// ✅ 防抖搜索
const debouncedSearch = useMemo(
  () => debounce(search, 300),
  []
);

// ✅ memo 避免重渲染
export const ExpensiveComponent = memo(function({ data }) {
  // ...
});
```

### 不需要做的优化

❌ 过早优化（没有性能问题时不要优化）
❌ 复杂的状态管理（小项目不需要 Redux）
❌ 服务端渲染（非 SEO 场景）

## 与后端联调

### 接口对接前

1. 先完成 UI 实现（用 mock 数据）
2. 确认设计和交互无误
3. 准备好类型定义

### 接口对接时

```typescript
// 1. 定义类型（基于后端接口文档）
type ConversationResponse = {
  success: boolean;
  data: {
    items: Conversation[];
    total: number;
  };
};

// 2. 封装 API 调用
async function getConversations(params: ConversationQuery) {
  const response = await fetch('/api/conversations', {
    method: 'POST',
    body: JSON.stringify(params),
  });
  return response.json() as Promise<ConversationResponse>;
}

// 3. 错误处理
try {
  const data = await getConversations(query);
  setConversations(data.data.items);
} catch (error) {
  console.error('获取会话失败:', error);
  setError(error.message);
}
```

## 调试技巧

### 使用 React DevTools

- 检查组件树结构
- 查看 props 和 state
- 分析重渲染原因

### 浏览器 Console

```typescript
// 开发环境调试日志
if (import.meta.env.DEV) {
  console.log('Conversations loaded:', data);
}
```

### Network 面板

- 检查 API 请求是否正确
- 查看响应数据结构
- 排查 CORS 问题

## 质量标准

### 完成的定义

一个功能只有满足以下条件才算完成：

- [ ] 功能正常工作
- [ ] TypeScript 无错误
- [ ] 样式符合设计规范
- [ ] 包含 Loading/Empty/Error 状态
- [ ] 移动端适配
- [ ] 无 console 错误/警告
- [ ] 代码已提交
- [ ] 已验证效果

### 不合格的表现

❌ "代码写完了但没运行"
❌ "样式有点问题但功能没问题"
❌ "TypeScript 报错但不影响使用"
❌ "Loading 状态还没做完"
❌ "移动端还没适配"

**这些都不算完成！必须全部修正。**
