import { describe, expect, it } from 'vitest'
import { isDashboardDemoEnabled } from './api'
import { createDemoDashboard } from './mock'

describe('仪表盘演示数据', () => {
  it('生产环境无法开启演示数据', () => {
    expect(isDashboardDemoEnabled(false, 'true')).toBe(false)
    expect(isDashboardDemoEnabled(true, 'false')).toBe(false)
    expect(isDashboardDemoEnabled(true)).toBe(true)
  })
  it('区间切换与北京时间日期保持一致', () => {
    const now = new Date('2026-09-10T17:00:00Z')
    const week = createDemoDashboard(7, now)
    const month = createDemoDashboard(30, now)
    expect(week.trend).toHaveLength(7)
    expect(month.trend).toHaveLength(30)
    expect(week.trend[week.trend.length - 1]?.date).toBe('2026-09-11')
    expect(month.trend.slice(-7)).toEqual(week.trend)
    expect(week.knowledge).toEqual(month.knowledge)
    expect(week.pending).toEqual(month.pending)
  })
  it('汇总与图表一致，文档状态数量守恒', () => {
    const data = createDemoDashboard(7)
    expect(data.summary.conversations).toBe(
      data.trend.reduce((sum, item) => sum + item.conversations, 0)
    )
    expect(data.summary.visitorMessages).toBe(
      data.trend.reduce((sum, item) => sum + item.visitorMessages, 0)
    )
    expect(data.knowledge.total).toBe(
      data.knowledge.indexed + data.knowledge.indexing + data.knowledge.failed
    )
  })
})
