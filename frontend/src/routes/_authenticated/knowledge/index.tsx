import { createFileRoute } from '@tanstack/react-router'
import { PendingIntegration } from '@/features/pending-integration'

export const Route = createFileRoute('/_authenticated/knowledge/')({
  component: () => (
    <PendingIntegration
      title='知识库'
      description='管理知识文档，查看正文、切片和索引状态。'
      tasks={[
        '文档分页与状态筛选',
        '添加文档、重建索引与删除确认',
        '文档正文、完整切片与索引失败详情',
      ]}
    />
  ),
})
