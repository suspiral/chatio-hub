import { queryOptions } from '@tanstack/react-query'
import { getDashboard } from './api'
import type { DashboardRange } from './types'

export const dashboardQueryOptions = (days: DashboardRange, preview = false) =>
  queryOptions({
    queryKey: ['dashboard', days, preview],
    queryFn: ({ signal }) => getDashboard(days, preview, signal),
    staleTime: 60_000,
  })
