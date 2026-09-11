import { createFileRoute } from '@tanstack/react-router'
import { PendingIntegration } from '@/features/pending-integration'

export const Route = createFileRoute('/_authenticated/widget/')({
  component: () => (
    <PendingIntegration
      title='组件体验'
      description='通过真实 Widget 验证访客对话链路。'
      tasks={[
        '恢复原 Widget 源码与独立构建入口',
        '读取数据库站点配置，不硬编码覆盖外观',
        '桌面与手机预览、工具调用和会话恢复',
      ]}
    />
  ),
})
