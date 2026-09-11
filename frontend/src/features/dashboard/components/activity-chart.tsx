import { useState } from 'react'
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import type { DashboardData } from '../types'

export function ActivityChart({ data }: { data: DashboardData['trend'] }) {
  const [metric, setMetric] = useState<'conversations' | 'visitorMessages'>(
    'conversations'
  )
  const label = metric === 'conversations' ? '会话量' : '访客消息量'
  return (
    <div className='min-w-0 space-y-4'>
      <div
        role='group'
        aria-label='趋势指标'
        className='inline-flex rounded-lg bg-muted p-1 text-sm'
      >
        <button
          type='button'
          aria-pressed={metric === 'conversations'}
          onClick={() => setMetric('conversations')}
          className={
            'rounded-md px-3 py-1.5 focus-visible:outline-2 focus-visible:outline-ring ' +
            (metric === 'conversations'
              ? 'bg-background shadow-xs'
              : 'text-muted-foreground')
          }
        >
          会话量
        </button>
        <button
          type='button'
          aria-pressed={metric === 'visitorMessages'}
          onClick={() => setMetric('visitorMessages')}
          className={
            'rounded-md px-3 py-1.5 focus-visible:outline-2 focus-visible:outline-ring ' +
            (metric === 'visitorMessages'
              ? 'bg-background shadow-xs'
              : 'text-muted-foreground')
          }
        >
          访客消息量
        </button>
      </div>
      <div
        className='h-64 w-full min-w-0 sm:h-72'
        role='img'
        aria-label={label + '每日趋势，可展开下方数据表查看具体数值'}
      >
        <ResponsiveContainer width='100%' height='100%' minWidth={0}>
          <BarChart
            data={data}
            margin={{ top: 8, right: 8, bottom: 0, left: -12 }}
            accessibilityLayer
          >
            <CartesianGrid vertical={false} stroke='var(--border)' />
            <XAxis
              dataKey='date'
              tickFormatter={(value) =>
                String(value).slice(5).replace('-', '/')
              }
              axisLine={false}
              tickLine={false}
              minTickGap={28}
              tick={{ fill: 'var(--muted-foreground)', fontSize: 12 }}
              dy={8}
            />
            <YAxis
              allowDecimals={false}
              axisLine={false}
              tickLine={false}
              tick={{ fill: 'var(--muted-foreground)', fontSize: 12 }}
            />
            <Tooltip
              cursor={{ fill: 'var(--muted)' }}
              contentStyle={{
                background: 'var(--popover)',
                color: 'var(--popover-foreground)',
                border: '1px solid var(--border)',
                borderRadius: 8,
                fontSize: 12,
              }}
            />
            <Bar
              dataKey={metric}
              name={label}
              fill='var(--primary)'
              radius={[4, 4, 0, 0]}
              maxBarSize={44}
              isAnimationActive={false}
            />
          </BarChart>
        </ResponsiveContainer>
      </div>
      <details className='text-xs text-muted-foreground'>
        <summary className='w-fit cursor-pointer rounded-sm focus-visible:outline-2 focus-visible:outline-ring'>
          查看每日数据
        </summary>
        <div className='mt-3 max-h-52 overflow-auto'>
          <table className='w-full text-left tabular-nums'>
            <caption className='sr-only'>每日会话与访客消息统计</caption>
            <thead>
              <tr>
                <th className='py-2'>日期（北京时间）</th>
                <th>会话量</th>
                <th>访客消息量</th>
              </tr>
            </thead>
            <tbody>
              {data.map((item) => (
                <tr key={item.date} className='border-t'>
                  <td className='py-2'>{item.date}</td>
                  <td>{item.conversations}</td>
                  <td>{item.visitorMessages}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </details>
    </div>
  )
}
