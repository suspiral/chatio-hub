# ChatioHub 前端设计规范

## 设计原则

**风格定位：现代 SaaS 后台**
- 简洁、专业、留白充足
- 信息层级清晰
- 避免过度设计

**参考标杆**
- Chatwoot（客服系统参考）
- Stripe Dashboard（表格和数据展示）
- Linear（交互流畅度）
- Vercel Dashboard（整体审美）

## 禁止使用的设计

❌ 大面积渐变背景
❌ 玻璃拟态（backdrop-filter blur）
❌ 过度阴影（超过 2 层阴影）
❌ 花哨动画（除了必要的 loading 和 transition）
❌ 低对比度文字（灰度低于 #667085）
❌ 过小的可点击区域（按钮最小 32px 高度）

## 色彩系统

```css
/* 主色调 */
--primary: #2563eb;      /* 蓝色 - 主按钮、链接 */
--primary-hover: #1d4ed8;
--primary-light: #dbeafe; /* 浅蓝 - 背景高亮 */

/* 中性色 */
--gray-50: #f8fafc;      /* 背景 */
--gray-100: #f1f5f9;     /* 区块背景 */
--gray-200: #e3e8f2;     /* 边框 */
--gray-300: #d7deea;     /* 输入框边框 */
--gray-600: #475467;     /* 次要文字 */
--gray-700: #344054;     /* 正文 */
--gray-900: #172033;     /* 标题 */

/* 功能色 */
--success: #10b981;      /* 成功状态 */
--warning: #f59e0b;      /* 警告 */
--error: #ef4444;        /* 错误 */
--info: #3b82f6;         /* 信息提示 */
```

## 间距系统

**统一使用 8px 基准单位**

```
4px  - 极小间距（图标与文字）
8px  - 最小间距
12px - 紧凑间距
16px - 标准间距（组件内部）
24px - 组件间距
32px - 区块间距
48px - 页面分段间距
```

## 字体规范

```css
/* 字号 */
--text-xs: 12px;    /* 辅助信息、时间戳 */
--text-sm: 14px;    /* 正文、表格 */
--text-base: 16px;  /* 默认正文 */
--text-lg: 18px;    /* 小标题 */
--text-xl: 20px;    /* 卡片标题 */
--text-2xl: 24px;   /* 页面标题 */
--text-3xl: 30px;   /* 主标题 */

/* 字重 */
--font-normal: 400;  /* 正文 */
--font-medium: 500;  /* 按钮、标签 */
--font-semibold: 600; /* 小标题 */
--font-bold: 700;    /* 强调标题 */

/* 行高 */
--leading-tight: 1.25;  /* 标题 */
--leading-normal: 1.5;  /* 正文 */
--leading-relaxed: 1.75; /* 长文本 */
```

## 组件规范

### 按钮

```tsx
// 主按钮 - 页面核心操作
<button className="btn-primary">
  高度: 36-40px
  padding: 10px 16px
  圆角: 6px
  字号: 14px
  字重: 500
</button>

// 次要按钮 - 取消、返回
<button className="btn-secondary">
  背景: 透明或浅灰
  边框: 1px solid
  颜色: gray-700
</button>

// 危险按钮 - 删除操作
<button className="btn-danger">
  背景: error 色
  谨慎使用
</button>
```

### 表单

```tsx
// 输入框
<input>
  高度: 40px
  padding: 10px 12px
  边框: 1px solid gray-300
  圆角: 6px
  focus 状态: 蓝色边框 + 浅蓝阴影
</input>

// 标签
<label>
  字号: 14px
  字重: 500
  颜色: gray-700
  margin-bottom: 6px
</label>
```

### 卡片/面板

```tsx
<div className="panel">
  背景: 白色
  边框: 1px solid gray-200
  圆角: 8px
  padding: 18-24px
  阴影: 0 1px 3px rgba(0,0,0,0.05)
</div>
```

### 表格

```tsx
<table>
  表头背景: gray-50
  表头字重: 600
  表头字号: 12px (大写或正常 14px)
  行高: 48-52px
  边框: 底部 1px solid gray-200
  hover: 浅灰背景
  
  // 状态 Tag
  成功: 绿色背景 + 深绿文字
  处理中: 蓝色背景 + 深蓝文字
  失败: 红色背景 + 深红文字
</table>
```

### 对话气泡

```tsx
// 用户消息
<div className="bubble-visitor">
  背景: primary-light (#dbeafe)
  对齐: 右侧
  最大宽度: 70%
  圆角: 12px (右下角 4px)
</div>

// AI 回复
<div className="bubble-assistant">
  背景: 白色
  边框: 1px solid gray-200
  对齐: 左侧
  最大宽度: 70%
  圆角: 12px (左下角 4px)
</div>
```

## 布局规范

### 页面结构

```
顶部栏高度: 64px
侧边栏宽度: 240px
主内容区 padding: 24-32px
最大内容宽度: 1200px（居中）
响应式断点: 768px (移动), 1024px (平板)
```

### 栅格系统

```
容器最大宽度: 1200px
列间距: 16-24px
两列布局: 60% / 40% 或 1fr / 1fr
三列布局: repeat(3, 1fr)
移动端: 全部转为单列
```

## 状态设计

### Loading 状态

```tsx
// 按钮 loading
<button disabled>
  图标: 旋转动画
  文字: "加载中..."
  禁用交互
</button>

// 列表 loading
<div className="skeleton">
  高度: 与真实内容相同
  动画: 渐变扫光效果
  圆角: 与内容一致
</div>
```

### Empty 状态

```tsx
<div className="empty-state">
  图标: 灰色、大尺寸 (48-64px)
  标题: "暂无数据"
  描述: 提示操作方向
  按钮: 引导创建
</div>
```

### Error 状态

```tsx
<div className="error-state">
  颜色: error 红色
  图标: 警告图标
  文字: 清晰说明错误原因
  操作: "重试" 按钮
</div>
```

## 动画规范

```css
/* 允许的动画 */
--duration-fast: 150ms;    /* hover、active */
--duration-normal: 250ms;  /* 展开、收起 */
--duration-slow: 350ms;    /* 页面切换 */

--easing: cubic-bezier(0.4, 0, 0.2, 1); /* 标准缓动 */

/* 常用场景 */
button:hover {
  transition: background 150ms ease;
}

.modal {
  transition: opacity 250ms, transform 250ms;
}

.slide-in {
  transition: transform 350ms cubic-bezier(0.4, 0, 0.2, 1);
}
```

## 实施检查清单

开发任何页面前必须确认：

- [ ] 页面有明确的标题和描述
- [ ] 信息层级清晰（大小、颜色、间距区分）
- [ ] 主要操作按钮明显（颜色、位置、尺寸）
- [ ] 次要操作视觉上弱化
- [ ] 所有交互元素有 hover / active 状态
- [ ] 包含 loading、empty、error 三种状态
- [ ] 表格有筛选、分页、排序（如需要）
- [ ] 表单有验证提示、禁用状态
- [ ] 移动端适配（768px 以下）
- [ ] 间距统一使用 8 的倍数
- [ ] 颜色使用设计系统中的值
- [ ] 圆角统一（按钮 6px，卡片 8px，对话框 12px）

## AI 开发工作流

1. **先出设计方案** - 不要直接写代码
   - 列出页面结构
   - 说明信息层级
   - 确定组件拆分

2. **实现时使用 mock 数据**
   - 不要等后端接口
   - 专注 UI 实现

3. **完成后自查**
   - 运行项目看效果
   - 检查控制台错误
   - 对比设计规范

4. **反复修正**
   - 基于截图优化
   - 调整间距和层级
   - 确保专业感
