# Widget 主题预设

管理后台通过三套预设降低 Widget 外观配置复杂度，配置源位于
`frontend/src/config/widgetThemes.ts`，选择页面位于
`frontend/src/pages/widget-settings.tsx`。

## 当前预设

| 预设 | 启动器 | 动画 | 适用场景 |
| --- | --- | --- | --- |
| 科技动感 | `wordmark-ring` | 旋转文字环 | AI 与技术产品 |
| 专业简约 | `circle` | 无 | 企业与 B2B 场景 |
| 轻量扁平 | `pill` | 无 | 内容站点与轻量接入 |

每套预设最终都会转换成同一个 `appearance` 对象，通过
`PUT /api/admin/widget-settings` 保存到 PostgreSQL。真实 Widget 通过
`GET /api/widget/config?site_key=...` 获取配置，不维护另一份样式副本。

## 配置流向

```text
widgetThemes.ts
    -> Widget Settings 选择预设
    -> PUT /api/admin/widget-settings
    -> widget_settings.appearance
    -> GET /api/widget/config
    -> frontend/public/widget.js
```

`detectThemeFromAppearance()` 根据已保存的 `launcher_type` 和
`enable_rotation` 恢复后台选中状态，避免重新打开页面后错误覆盖主题。

## 修改要求

- 新增预设时同时补充 `ThemeStyle`、配置对象和检测逻辑。
- `icon_type`、`icon_content` 等值必须符合后端校验规则。
- Widget 样式只在 `widget.js` 中实现，测试页必须加载真实 Widget。
- 修改后运行 `npm run build`，并在 `/lab/widget` 验证三套预设。
