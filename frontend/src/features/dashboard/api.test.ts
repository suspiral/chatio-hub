import { afterEach, describe, expect, it, vi } from 'vitest'
import { getDashboard } from './api'
import { createDemoDashboard } from './mock'
import { dashboardQueryOptions } from './queries'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
})
describe('仪表盘真实接口', () => {
  it('请求统计接口并传递取消信号，保留空耗时', async () => {
    const data = createDemoDashboard(30)
    data.summary.firstTokenMedianMs = null
    data.summary.completionMedianMs = null
    data.pending = []
    const fetch = vi
      .fn()
      .mockResolvedValue(new Response(JSON.stringify({ success: true, data })))
    vi.stubGlobal('fetch', fetch)
    const signal = new AbortController().signal
    expect(await getDashboard(30, false, signal)).toEqual({
      source: 'live',
      data,
    })
    expect(fetch.mock.calls[0][0]).toBe('/api/admin/stats?days=30')
    expect(fetch.mock.calls[0][1].signal).toBe(signal)
  })
  it('后端失败不会回退到演示统计', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          new Response(
            JSON.stringify({ success: false, error: { message: '统计失败' } }),
            { status: 500 }
          )
        )
    )
    await expect(getDashboard(7)).rejects.toThrow('统计失败')
  })
  it('显式开发预览不请求后端，缓存与真实数据隔离', async () => {
    vi.stubEnv('DEV', true)
    vi.stubEnv('VITE_DASHBOARD_DEMO', 'true')
    const fetch = vi.fn()
    vi.stubGlobal('fetch', fetch)
    expect((await getDashboard(7, true)).source).toBe('demo')
    expect(fetch).not.toHaveBeenCalled()
    expect(dashboardQueryOptions(7, true).queryKey).not.toEqual(
      dashboardQueryOptions(7, false).queryKey
    )
  })
  it('生产环境禁用演示统计', async () => {
    vi.stubEnv('DEV', false)
    expect(await getDashboard(7, true)).toEqual({ source: 'unconfigured' })
  })
})
