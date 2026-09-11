import { endSession } from '@/lib/session'
import { Button } from '@/components/ui/button'

export function DataState({
  loading,
  error,
  empty = '暂无数据',
  retry,
}: {
  loading?: boolean
  error?: Error | null
  empty?: string
  retry?: () => void
}) {
  return (
    <div
      className='flex min-h-40 flex-col items-center justify-center gap-3 p-6 text-center text-sm text-muted-foreground'
      role={error ? 'alert' : 'status'}
    >
      <p>{loading ? '正在加载…' : error ? error.message : empty}</p>
      {error && retry && (
        <Button variant='outline' size='sm' onClick={retry}>
          重试
        </Button>
      )}
    </div>
  )
}
export function ConnectionNotice() {
  return (
    <div className='rounded-lg border border-dashed p-8 text-center'>
      <p className='mb-4 text-sm text-muted-foreground'>
        当前为开发预览。登录后可加载真实数据。
      </p>
      <Button variant='outline' onClick={endSession}>
        连接后端
      </Button>
    </div>
  )
}
