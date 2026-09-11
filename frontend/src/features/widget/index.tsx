import { useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Copy, Monitor, RotateCcw, Smartphone } from 'lucide-react'
import { toast } from 'sonner'
import { api } from '@/lib/api'
import { useSession } from '@/lib/session'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { ConnectionNotice, DataState } from '@/components/data-state'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { ThemeSwitch } from '@/components/theme-switch'

export function WidgetExperience() {
  const session = useSession()
  return (
    <>
      <Header>
        <span className='me-auto text-sm font-medium'>组件体验</span>
        <ThemeSwitch />
      </Header>
      <Main id='content'>
        {session === 'authenticated' ? <Experience /> : <ConnectionNotice />}
      </Main>
    </>
  )
}
function Experience() {
  const [mobile, setMobile] = useState(false)
  const [version, setVersion] = useState(0)
  const frame = useRef<HTMLIFrameElement>(null)
  const settings = useQuery({
    queryKey: ['widget-settings'],
    queryFn: ({ signal }) =>
      api<{ site_key: string; site_name: string }>('/widget-settings', {
        signal,
      }),
  })
  if (!settings.data)
    return (
      <DataState
        loading={settings.isPending}
        error={settings.error}
        retry={() => void settings.refetch()}
      />
    )
  const code = `<script>\n  window.ChatioHub = { siteKey: ${JSON.stringify(settings.data.site_key).replace(/</g, '\\u003c')}, apiBase: ${JSON.stringify(location.origin)} };\n</script>\n<script src="${location.origin}/widget.js" defer></script>`
  return (
    <div className='space-y-6'>
      <div className='flex flex-wrap items-start justify-between gap-4'>
        <div>
          <h1 className='text-2xl font-bold tracking-tight'>组件体验</h1>
          <p className='mt-1 text-sm text-muted-foreground'>
            以访客身份发起对话，验证 AI 回复、工具调用和人工接管。
          </p>
        </div>
        <Button
          onClick={() =>
            frame.current?.contentWindow?.postMessage(
              { type: 'chatio:open' },
              location.origin
            )
          }
        >
          打开客服
        </Button>
      </div>
      <div className='flex flex-wrap items-center gap-2'>
        <div className='flex rounded-lg border p-1'>
          <Button
            size='sm'
            variant={!mobile ? 'secondary' : 'ghost'}
            aria-pressed={!mobile}
            onClick={() => setMobile(false)}
          >
            <Monitor />
            桌面
          </Button>
          <Button
            size='sm'
            variant={mobile ? 'secondary' : 'ghost'}
            aria-pressed={mobile}
            onClick={() => setMobile(true)}
          >
            <Smartphone />
            手机
          </Button>
        </div>
        <Button
          variant='outline'
          size='sm'
          onClick={() => setVersion(version + 1)}
        >
          <RotateCcw />
          重新加载
        </Button>
        <span className='ml-auto text-xs text-muted-foreground'>
          配置来自：{settings.data.site_name || settings.data.site_key}
        </span>
      </div>
      <div className='rounded-xl border bg-muted/40 p-3 sm:p-6'>
        <iframe
          ref={frame}
          key={version}
          title='访客客服组件预览'
          src={`/widget-preview.html?site_key=${encodeURIComponent(settings.data.site_key)}`}
          className='mx-auto h-[640px] max-w-full rounded-lg border bg-white shadow-sm'
          style={{ width: mobile ? 390 : '100%' }}
        />
      </div>
      <div className='grid gap-6 lg:grid-cols-2'>
        <Card>
          <CardHeader>
            <CardTitle>验证一轮完整对话</CardTitle>
            <CardDescription>
              这里运行的是实际 Widget，不是样式副本。
            </CardDescription>
          </CardHeader>
          <CardContent>
            <ol className='list-decimal space-y-3 pl-5 text-sm text-muted-foreground'>
              <li>打开客服，询问知识库内容，或发送「现在北京时间几点」。</li>
              <li>观察流式回复和脱敏后的工具执行步骤。</li>
              <li>切换到会话中心，查看执行轨迹或进行人工接管。</li>
              <li>返回此页或重新加载，检查历史消息能否恢复。</li>
            </ol>
            <p className='mt-4 text-xs text-muted-foreground'>
              桌面与手机预览共享当前浏览器的访客身份。调整预览尺寸不会修改数据库配置。
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <div className='flex items-center justify-between'>
              <CardTitle>嵌入代码</CardTitle>
              <Button
                variant='ghost'
                size='sm'
                onClick={() => {
                  void navigator.clipboard
                    .writeText(code)
                    .then(() => toast.success('嵌入代码已复制'))
                    .catch(() => toast.error('复制失败，请手动复制代码。'))
                }}
              >
                <Copy />
                复制
              </Button>
            </div>
            <CardDescription>
              部署后在正式站点复制。目标网站域名需在站点允许来源中。
            </CardDescription>
          </CardHeader>
          <CardContent>
            <pre className='overflow-x-auto rounded-md bg-muted p-4 text-xs leading-6'>
              {code}
            </pre>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
