import { createFileRoute } from '@tanstack/react-router'
import { PendingIntegration } from '@/features/pending-integration'

export const Route = createFileRoute('/_authenticated/conversations/')({
  component: () => (
    <PendingIntegration
      title='会话中心'
      description='处理访客咨询，查看实时回复与执行轨迹。'
      tasks={[
        '会话列表、搜索、状态筛选与历史消息',
        'SSE 流式回复、断线恢复与人工接管',
        'Markdown 消息与工具执行详情',
      ]}
    />
  ),
})
