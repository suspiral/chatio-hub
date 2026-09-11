import type { DashboardRange, DashboardResponse } from './types'

export function isDashboardDemoEnabled(isDev: boolean, setting?: string) {
  // 生产构建始终禁用演示数据，不能因为环境变量误设而显示假统计。
  return isDev && setting !== 'false'
}

export async function getDashboard(
  days: DashboardRange
): Promise<DashboardResponse> {
  if (
    !isDashboardDemoEnabled(
      import.meta.env.DEV,
      import.meta.env.VITE_DASHBOARD_DEMO
    )
  ) {
    return { source: 'unconfigured' }
  }
  const { createDemoDashboard } = await import('./mock')
  return { source: 'demo', data: createDemoDashboard(days) }
}
