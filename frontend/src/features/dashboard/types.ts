export type DashboardRange = 7 | 30

// 统计口径见 dashboard/README.md；字段名称不依赖具体界面组件。
export interface DashboardData {
  generatedAt: string
  timezone: 'Asia/Shanghai'
  days: DashboardRange
  summary: {
    conversations: number
    visitorMessages: number
    repliesSucceeded: number
    repliesFailed: number
    firstTokenMedianMs: number | null
    completionMedianMs: number | null
  }
  trend: { date: string; conversations: number; visitorMessages: number }[]
  pending: {
    id: string
    title: string
    preview: string
    waitingMinutes: number
  }[]
  knowledge: {
    total: number
    indexed: number
    indexing: number
    failed: number
  }
}

export type DashboardResponse =
  | { source: 'live'; data: DashboardData }
  | { source: 'demo'; data: DashboardData }
  | { source: 'unconfigured' }
