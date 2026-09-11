import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import {
  CheckCheck,
  Clock3,
  Database,
  MessageSquare,
  MessagesSquare,
  RefreshCw,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { ThemeSwitch } from '@/components/theme-switch'
import { ActivityChart } from './components/activity-chart'
import { dashboardQueryOptions } from './queries'
import type { DashboardRange } from './types'

const number = (value: number) => value.toLocaleString('zh-CN')
const duration = (value: number | null) =>
  value === null ? '暂无数据' : (value / 1000).toFixed(2) + ' 秒'

export function Dashboard() {
  const [days, setDays] = useState<DashboardRange>(7)
  const query = useQuery(dashboardQueryOptions(days))
  const data = query.data?.source === 'demo' ? query.data.data : undefined
  const summary = data?.summary
  const completed = summary
    ? summary.repliesSucceeded + summary.repliesFailed
    : 0
  const metrics = summary
    ? [
        {
          title: '新增会话',
          value: number(summary.conversations),
          description: '所选时间内创建的会话',
          icon: MessagesSquare,
        },
        {
          title: '访客消息',
          value: number(summary.visitorMessages),
          description: '不包含 AI 与人工客服消息',
          icon: MessageSquare,
        },
        {
          title: 'AI 回复成功率',
          value: completed
            ? ((summary.repliesSucceeded / completed) * 100).toFixed(1) + '%'
            : '暂无数据',
          description: completed
            ? number(completed) +
              ' 次已结束任务 · ' +
              number(summary.repliesFailed) +
              ' 次失败'
            : '暂无已结束的回复任务',
          icon: CheckCheck,
        },
        {
          title: '首字响应时间',
          value: duration(summary.firstTokenMedianMs),
          description: '中位数 · 包含排队与处理等待',
          icon: Clock3,
        },
      ]
    : []

  return (
    <>
      <Header>
        <span className='me-auto text-sm text-muted-foreground'>
          工作空间 / 仪表盘
        </span>
        <ThemeSwitch />
      </Header>
      <Main id='content' className='space-y-6'>
        <div className='flex flex-wrap items-start justify-between gap-4'>
          <div className='space-y-1'>
            <h1 className='text-2xl font-bold tracking-tight'>仪表盘</h1>
            <p className='text-sm text-muted-foreground'>
              了解会话活跃情况、回复表现与知识库状态。
            </p>
          </div>
          <div className='flex items-center gap-2'>
            <Select
              value={String(days)}
              onValueChange={(value) => setDays(value === '30' ? 30 : 7)}
            >
              <SelectTrigger aria-label='统计时间范围' className='w-32'>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value='7'>最近 7 天</SelectItem>
                <SelectItem value='30'>最近 30 天</SelectItem>
              </SelectContent>
            </Select>
            <Button
              variant='outline'
              disabled={query.isFetching}
              onClick={() => void query.refetch()}
            >
              <RefreshCw className={query.isFetching ? 'animate-spin' : ''} />
              刷新
            </Button>
          </div>
        </div>

        {data && (
          <div className='flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground'>
            <div className='flex items-center gap-2'>
              <Badge variant='secondary'>演示数据</Badge>
              <span>以下为开发样本，不代表线上运行情况。</span>
            </div>
            <span>
              北京时间 · 更新于{' '}
              {new Date(data.generatedAt).toLocaleTimeString('zh-CN', {
                timeZone: 'Asia/Shanghai',
                hour12: false,
              })}
            </span>
          </div>
        )}
        {query.isPending && (
          <div
            role='status'
            aria-label='正在加载仪表盘'
            className='grid gap-4 sm:grid-cols-2 xl:grid-cols-4'
          >
            {[1, 2, 3, 4].map((item) => (
              <Skeleton key={item} className='h-36 rounded-xl' />
            ))}
          </div>
        )}
        {query.isError && (
          <Card>
            <CardHeader>
              <CardTitle>统计数据加载失败</CardTitle>
              <CardDescription role='alert'>
                {query.error instanceof Error
                  ? query.error.message
                  : '请稍后重试。'}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <Button variant='outline' onClick={() => void query.refetch()}>
                重新加载
              </Button>
            </CardContent>
          </Card>
        )}
        {query.data?.source === 'unconfigured' && (
          <Card>
            <CardHeader>
              <CardTitle>统计接口尚未接入</CardTitle>
              <CardDescription>
                当前不显示演示指标。接入后端统计接口后，这里会展示真实运行数据。
              </CardDescription>
            </CardHeader>
            <CardContent className='text-sm text-muted-foreground'>
              开发预览可启用 VITE_DASHBOARD_DEMO；生产环境不会启用演示数据。
            </CardContent>
          </Card>
        )}

        {data && (
          <>
            <div className='grid gap-4 sm:grid-cols-2 xl:grid-cols-4'>
              {metrics.map((metric) => (
                <Card key={metric.title} className='gap-3'>
                  <CardHeader className='flex flex-row items-center justify-between space-y-0'>
                    <CardTitle className='text-sm font-medium'>
                      {metric.title}
                    </CardTitle>
                    <metric.icon className='size-4 text-muted-foreground' />
                  </CardHeader>
                  <CardContent>
                    <div className='text-2xl font-bold tracking-tight tabular-nums'>
                      {metric.value}
                    </div>
                    <p className='mt-1 text-xs leading-5 text-muted-foreground'>
                      {metric.description}
                    </p>
                  </CardContent>
                </Card>
              ))}
            </div>
            <div className='grid min-w-0 gap-4 xl:grid-cols-7'>
              <Card className='min-w-0 xl:col-span-4'>
                <CardHeader>
                  <CardTitle>会话与消息趋势</CardTitle>
                  <CardDescription>
                    最近 {days} 天，按北京时间自然日统计，包含今天。
                  </CardDescription>
                </CardHeader>
                <CardContent className='min-w-0'>
                  <ActivityChart data={data.trend} />
                </CardContent>
              </Card>
              <Card className='min-w-0 xl:col-span-3'>
                <CardHeader>
                  <div className='flex items-center justify-between gap-2'>
                    <CardTitle>待人工接管</CardTitle>
                    <Badge variant='secondary'>{data.pending.length} 个</Badge>
                  </div>
                  <CardDescription>
                    当前待处理会话，按等待时长排列。
                  </CardDescription>
                </CardHeader>
                <CardContent className='space-y-5'>
                  {data.pending.length ? (
                    data.pending.map((item) => (
                      <div key={item.id} className='flex items-start gap-3'>
                        <span className='flex size-9 shrink-0 items-center justify-center rounded-full bg-muted'>
                          <MessageSquare className='size-4 text-muted-foreground' />
                        </span>
                        <div className='min-w-0 flex-1'>
                          <div className='flex flex-wrap items-center justify-between gap-1'>
                            <p className='text-sm font-medium'>{item.title}</p>
                            <span className='text-xs whitespace-nowrap text-muted-foreground'>
                              {item.waitingMinutes} 分钟
                            </span>
                          </div>
                          <p className='mt-1 line-clamp-2 text-sm leading-6 text-muted-foreground'>
                            {item.preview}
                          </p>
                        </div>
                      </div>
                    ))
                  ) : (
                    <p className='py-8 text-center text-sm text-muted-foreground'>
                      暂无待接管会话
                    </p>
                  )}
                  <p className='border-t pt-4 text-xs leading-5 text-muted-foreground'>
                    以上为演示会话。接入会话中心后，可从这里直接进入处理。
                  </p>
                </CardContent>
              </Card>
            </div>
            <div className='grid gap-4 lg:grid-cols-2'>
              <Card>
                <CardHeader>
                  <div className='flex items-center justify-between'>
                    <CardTitle>知识库状态</CardTitle>
                    <Database className='size-4 text-muted-foreground' />
                  </div>
                  <CardDescription>
                    当前文档状态快照，不随上方时间范围变化。
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <dl className='grid grid-cols-2 gap-6 sm:grid-cols-4'>
                    {[
                      ['文档总数', data.knowledge.total],
                      ['已索引', data.knowledge.indexed],
                      ['索引中', data.knowledge.indexing],
                      ['索引失败', data.knowledge.failed],
                    ].map(([label, value]) => (
                      <div key={label}>
                        <dt className='text-xs text-muted-foreground'>
                          {label}
                        </dt>
                        <dd className='mt-2 text-2xl font-semibold tabular-nums'>
                          {value}
                        </dd>
                      </div>
                    ))}
                  </dl>
                  <div className='mt-6 border-t pt-4'>
                    <Button
                      variant='link'
                      className='h-auto p-0 text-sm'
                      asChild
                    >
                      <Link to='/knowledge'>知识库接入进度 →</Link>
                    </Button>
                  </div>
                </CardContent>
              </Card>
              <Card>
                <CardHeader>
                  <CardTitle>回复耗时说明</CardTitle>
                  <CardDescription>
                    衡量访客从发送消息到收到回复的等待时间。
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <dl className='space-y-3 text-sm'>
                    <div className='flex justify-between gap-4'>
                      <dt className='text-muted-foreground'>
                        首字响应时间 · 中位数
                      </dt>
                      <dd className='font-medium tabular-nums'>
                        {duration(data.summary.firstTokenMedianMs)}
                      </dd>
                    </div>
                    <div className='flex justify-between gap-4'>
                      <dt className='text-muted-foreground'>
                        完整回复耗时 · 中位数
                      </dt>
                      <dd className='font-medium tabular-nums'>
                        {duration(data.summary.completionMedianMs)}
                      </dd>
                    </div>
                  </dl>
                  <p className='mt-5 border-t pt-4 text-xs leading-5 text-muted-foreground'>
                    起点为服务端接收访客消息，包含排队和工具处理；不等同于模型调用耗时。成功率只统计已结束的回复任务，重试不重复计数。
                  </p>
                </CardContent>
              </Card>
            </div>
          </>
        )}
      </Main>
    </>
  )
}
