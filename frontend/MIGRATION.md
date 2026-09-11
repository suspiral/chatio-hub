# 模板迁移状态

当前为 shadcn-admin 界面底座，尚未接入 ChatioHub 的登录鉴权、业务 API、SSE 和 Widget。
不要将此版本作为功能完整的生产前端部署。

## 本地验证

- 安装依赖：`pnpm install`
- 启动：`pnpm dev`
- 构建：`pnpm build`
- 静态检查：`pnpm lint`
- 测试：`pnpm test`（需要 Playwright 对应版本的 Chromium）
- 已安装 Chrome 的 Windows 环境可使用：`$env:TEST_BROWSER_CHANNEL='chrome'; pnpm test`

保留了模板的通用组件和四组现有测试，补齐其依赖。
搜索模块已在迁移中移除，因此同步删除其孤立测试。
账号、账单、通知及退出入口在接入真实业务前不展示。
模板原始许可证见 LICENSE。
