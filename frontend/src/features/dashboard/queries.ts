import { queryOptions } from '@tanstack/react-query'
import { getDashboard } from './api'
import type { DashboardRange } from './types'

export const dashboardQueryOptions = (days: DashboardRange) =>
  queryOptions({
    queryKey: ['dashboard', days],
    queryFn: () => getDashboard(days),
    staleTime: 60_000,
  })
