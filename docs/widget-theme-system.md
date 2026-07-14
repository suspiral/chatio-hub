# Widget 风格预设系统

## 改动说明

将 Widget 配置从复杂的自定义选项简化为 **3 种预设风格**，用户只需选择一种即可。

---

## 🎨 3 种预设风格

### 1. 科技动感（默认）
- **特点**：旋转文字环，现代科技感
- **适用**：AI 产品、科技公司、创新型企业
- **实现**：`launcher_type: 'wordmark-ring'` + 旋转动画

### 2. 专业简约
- **特点**：纯色圆形按钮，无动画，稳定专业
- **适用**：企业服务、B2B 产品、传统行业
- **实现**：`launcher_type: 'circle'` + 纯色背景

### 3. 轻量扁平
- **特点**：扁平化设计，圆角矩形带文字标签
- **适用**：内容型产品、博客、简约风格网站
- **实现**：`launcher_type: 'pill'` + 文字标签

---

## 📁 文件变更

### 新增文件

1. **`frontend/src/config/widgetThemes.ts`**
   - 定义 3 种风格的完整配置
   - 导出 `ThemeConfig` 类型
   - 提供 `getThemeConfig()`、`getAllThemes()` 等工具函数

2. **`frontend/public/theme-preview.html`**
   - 简化版风格选择演示页面
   - 用于快速预览风格卡片 UI

3. **`frontend/public/widget-styles-preview.html`**
   - 完整的 Widget 风格实际效果预览
   - 展示 3 种风格在真实页面上的样子

### 修改文件

1. **`frontend/src/pages/widget-settings.tsx`**
   - 完全重写为风格选择界面
   - 移除复杂的配置表单
   - 新增风格卡片选择 UI
   - 保存时自动应用风格的完整配置

---

## 🔄 工作流程

### 用户操作
1. 打开后台 → Widget 设置
2. 看到 3 个风格卡片（带预览）
3. 点击选择一个风格
4. 点击"保存设置"

### 系统处理
1. 前端从 `widgetThemes.ts` 读取风格配置
2. 调用 API 更新 `widget_settings` 表的 `appearance` 字段
3. Widget.js 读取新配置并重新渲染

---

## 🎯 配置结构

每个风格包含以下完整配置：

```typescript
{
  launcher_type: string        // 按钮类型：wordmark-ring | circle | pill
  panel_layout: string          // 面板布局：popup（默认）
  size: number                  // 按钮大小（px）
  position: string              // 位置：bottom-right
  background_style: string      // 背景样式：solid（默认）
  enable_rotation: boolean      // 是否启用旋转动画
  rotation_speed: number        // 旋转速度
  rotation_text: string         // 旋转文字内容
  icon_type: string             // 图标类型：text | preset
  icon_content: string          // 图标内容
  primary_color: string         // 主题颜色
}
```

---

## 🚀 如何测试

### 1. 预览演示页面
```bash
# 启动前端
cd frontend
npm run dev

# 浏览器打开
http://localhost:5173/widget-styles-preview.html
```

### 2. 测试后台配置
```bash
# 启动后端（需要 PostgreSQL）
cd backend
go run cmd/server/main.go

# 浏览器打开
http://localhost:5173/admin
# 进入 Widget 设置 tab
```

### 3. 测试实际 Widget
```html
<!-- 在任意 HTML 页面引入 -->
<!-- 注意：配置必须在加载 widget.js 之前 -->
<script>
  window.ChatioHub = {
    siteKey: 'site_demo',
    apiBase: 'http://localhost:8080'
  };
</script>
<script src="http://localhost:5173/widget.js"></script>
```
```

---

## 📝 后端改动

### 数据库
- ✅ `widget_settings.appearance` 字段已存在（JSONB）
- ✅ 支持完整的 `WidgetAppearance` 结构
- ✅ **已更新初始化数据**：默认使用"科技动感"风格

### 初始化改动
**文件：`backend/internal/repository/repository.go`**

修改了 `seed` 函数，为 `site_demo` 设置默认的"科技动感"风格：

```go
defaultAppearance := `{
  "launcher_type": "wordmark-ring",
  "panel_layout": "popup",
  "size": 60,
  "position": "bottom-right",
  "background_style": "solid",
  "enable_rotation": true,
  "rotation_speed": 0.5,
  "rotation_text": "CHATIOHUB • AI SUPPORT • ",
  "icon_type": "text",
  "icon_content": "AI",
  "primary_color": "#0066FF"
}`
```

**为什么要改？**
- 原来 `appearance` 字段是 NULL
- `ensureAppearanceDefaults` 会生成简单的默认值
- 新方案直接初始化完整的风格配置

### API
- ✅ `GET /api/widget/config` 已支持返回 `appearance`
- ✅ `PUT /api/admin/widget-settings` 已支持更新
- ❌ 无需改动 API 逻辑

---

## ✨ 优势

### 用户体验
- ✅ 一键选择，无需学习复杂配置
- ✅ 所见即所得的风格预览
- ✅ 减少决策疲劳

### 开发维护
- ✅ 配置集中管理，易于维护
- ✅ 新增风格只需添加一个配置对象
- ✅ 前后端类型安全

### 简历展示
- ✅ 体现产品思维（简化 > 复杂）
- ✅ 展示设计能力（3 种真实风格）
- ✅ 完整功能闭环

---

## 🔮 未来扩展

如果需要更多风格，只需：

1. 在 `widgetThemes.ts` 添加新配置
   ```typescript
   bubble: {
     id: 'bubble',
     nameCn: '对话气泡',
     appearance: { ... }
   }
   ```

2. 在 `widget-settings.tsx` 添加预览渲染
   ```typescript
   if (style === 'bubble') {
     return <BubblePreview />
   }
   ```

3. 完成！🎉

---

## 📚 参考

- Chatwoot: https://www.chatwoot.com/features/widget-customization
- Intercom: 圆角矩形 + 文字标签
- Zendesk: 简洁圆形按钮
