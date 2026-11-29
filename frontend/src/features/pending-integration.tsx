import { Link } from '@tanstack/react-router'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from '@/components/ui/card'
import { Header } from '@/components/layout/Header'
import { Main } from '@/components/layout/main'
import { ThemeSwitch } from '@/components/theme-switch'

// 分阶段迁移时明确展示接入边界，不提供假发送、假删除等业务操作。
export function PendingIntegration({
  title,
  description,
  tasks,
}: {
  title: string
  description: string
  tasks: string[]
}) {
  return (
    <>
      <Header>
        <span className='me-auto text-sm text-muted-foreground'>
          工作空间 / {title}
        </span>
        <ThemeSwitch />
      </Header>
      <Main id='content' className='space-y-6'>
        <div className='space-y-2'>
          <div className='flex items-center gap-3'>
            <h1 className='text-2xl font-bold'>{title}</h1>
            <Badge variant='outline'>待接入</Badge>
          </div>
          <p className='text-sm text-muted-foreground'>{description}</p>
        </div>
        <Card className='max-w-2xl'>
          <CardHeader>
            <CardTitle>下一阶段接入内容</CardTitle>
            <CardDescription>
              目前仅建立导航与路由，以下功能尚未迁移。
            </CardDescription>
          </CardHeader>
          <CardContent>
            <ul className='list-inside list-disc space-y-3 text-sm'>
              {tasks.map((task) => (
                <li key={task}>{task}</li>
              ))}
            </ul>
            <Button asChild variant='outline' className='mt-6'>
              <Link to='/'>返回仪表盘</Link>
            </Button>
          </CardContent>
        </Card>
      </Main>
    </>
  )
}
