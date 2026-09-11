import path from 'node:path'
import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'
import { playwright } from '@vitest/browser-playwright'

// 保留模板已有的浏览器组件测试，与生产构建配置分离。
export default defineConfig({
  plugins: [react()],
  optimizeDeps: { include: ['react-markdown', 'remark-gfm'] },
  resolve: { alias: { '@': path.resolve(import.meta.dirname, 'src') } },
  test: {
    unstubEnvs: true,
    browser: {
      enabled: true,
      headless: true,
      // 可复用本机 Chrome；未指定时使用 Playwright 管理的 Chromium。
      provider: playwright({ launchOptions: { channel: process.env.TEST_BROWSER_CHANNEL || undefined } }),
      instances: [{ browser: 'chromium' }],
    },
  },
})
