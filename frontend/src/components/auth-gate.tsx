import { useEffect, useState, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import {
  endSession,
  startPreview,
  startSession,
  useSession,
} from '@/lib/session'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export function AuthGate({ children }: { children: ReactNode }) {
  const session = useSession()
  const client = useQueryClient()
  const [token, setToken] = useState('')
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)
  useEffect(() => {
    if (session === 'anonymous') client.clear()
  }, [client, session])
  if (session !== 'anonymous')
    return (
      <>
        {session === 'preview' && (
          <div className='flex items-center justify-center gap-3 border-b bg-muted px-4 py-2 text-xs'>
            开发预览 · 业务页面需连接后端
            <Button size='sm' variant='link' onClick={endSession}>
              连接后端
            </Button>
          </div>
        )}
        {children}
      </>
    )
  return (
    <main className='flex min-h-svh items-center justify-center bg-muted/30 p-4'>
      <Card className='w-full max-w-sm'>
        <CardHeader>
          <p className='mb-4 text-sm font-semibold'>ChatioHub</p>
          <CardTitle className='text-2xl'>登录工作空间</CardTitle>
          <CardDescription>输入管理员令牌，管理会话与知识库。</CardDescription>
        </CardHeader>
        <CardContent>
          <form
            className='space-y-4'
            onSubmit={async (event) => {
              event.preventDefault()
              setPending(true)
              setError('')
              try {
                await api('/conversations?page=1&page_size=1', {}, token.trim())
                client.clear()
                startSession(token.trim())
                setToken('')
              } catch (error) {
                setError(error instanceof Error ? error.message : '登录失败')
              } finally {
                setPending(false)
              }
            }}
          >
            <div className='space-y-2'>
              <Label htmlFor='admin-token'>管理员令牌</Label>
              <Input
                id='admin-token'
                type='password'
                autoComplete='current-password'
                required
                value={token}
                onChange={(e) => setToken(e.target.value)}
                placeholder='输入管理员令牌'
              />
            </div>
            {error && (
              <p role='alert' className='text-sm text-destructive'>
                {error}
              </p>
            )}
            <Button className='w-full' disabled={pending || !token.trim()}>
              {pending ? '正在连接…' : '进入工作空间'}
            </Button>
            <p className='text-xs text-muted-foreground'>
              令牌仅保存在当前标签页的会话中。
            </p>
            {import.meta.env.DEV && (
              <Button
                type='button'
                variant='outline'
                className='w-full'
                onClick={startPreview}
              >
                仅预览前端（无需后端）
              </Button>
            )}
          </form>
        </CardContent>
      </Card>
    </main>
  )
}
