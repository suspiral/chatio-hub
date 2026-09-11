import type { DashboardData, DashboardRange } from './types'

// 仅用于界面开发的确定性样本，不代表线上统计，切换区间时不随机改变数据。
export function createDemoDashboard(
  days: DashboardRange,
  now = new Date()
): DashboardData {
  const today = new Intl.DateTimeFormat('en-CA', {
    timeZone: 'Asia/Shanghai',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(now)
  const end = Date.parse(today + 'T00:00:00Z')
  const allDays = Array.from({ length: 30 }, (_, index) => {
    const conversations = 18 + ((index * 13) % 29) + Math.floor(index / 5)
    return {
      date: new Date(end - (29 - index) * 86400000).toISOString().slice(0, 10),
      conversations,
      visitorMessages: conversations * 3 + ((index * 7) % 21),
    }
  })
  const trend = allDays.slice(-days)
  const visitorMessages = trend.reduce(
    (sum, item) => sum + item.visitorMessages,
    0
  )
  const finished = Math.floor(visitorMessages * 0.9)
  const failed = Math.round(finished * 0.018)
  return {
    generatedAt: now.toISOString(),
    timezone: 'Asia/Shanghai',
    days,
    summary: {
      conversations: trend.reduce((sum, item) => sum + item.conversations, 0),
      visitorMessages,
      repliesSucceeded: finished - failed,
      repliesFailed: failed,
      firstTokenMedianMs: days === 7 ? 1280 : 1460,
      completionMedianMs: days === 7 ? 4860 : 5240,
    },
    trend,
    pending: [
      {
        id: 'demo-handoff-1',
        title: '知识库文档导入失败',
        preview: '文档已经上传，但索引状态一直显示失败。',
        waitingMinutes: 18,
      },
      {
        id: 'demo-handoff-2',
        title: '模型调用返回限流错误',
        preview: '调整请求频率后仍然返回 429，需要人工协助排查。',
        waitingMinutes: 12,
      },
      {
        id: 'demo-handoff-3',
        title: 'Function Calling 参数校验',
        preview: '工具参数不符合定义的结构，想确认接入方式。',
        waitingMinutes: 5,
      },
    ],
    knowledge: { total: 128, indexed: 121, indexing: 3, failed: 4 },
  }
}
