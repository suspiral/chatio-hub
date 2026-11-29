import { useEffect, useRef, useState } from 'react'
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import {
  AlertCircle,
  ArrowLeft,
  CheckCircle2,
  Loader2,
  MessageSquare,
  MinusCircle,
  RefreshCw,
  Send,
  UserRound,
} from 'lucide-react'
import {
  api,
  type Conversation,
  type Message,
  type MessagePage,
  type Page,
} from '@/lib/api'
import { useSession } from '@/lib/session'
import { cn } from '@/lib/utils'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { ConnectionNotice, DataState } from '@/components/data-state'
import { Header } from '@/components/layout/Header'
import { Main } from '@/components/layout/main'
import { Markdown } from '@/components/markdown'
import { ThemeSwitch } from '@/components/theme-switch'
import { mergeMessages, updateDrafts, type Draft } from './events'
import { useEvents } from './use-events'

const statuses: Record<string, string> = {
  open: '进行中',
  pending: '待回复',
  ai_active: 'AI 回复中',
  needs_human: '待接管',
  human_active: '人工处理中',
  closed: '已关闭',
}
const senders: Record<string, string> = {
  visitor: '访客',
  assistant: 'AI 助手',
  admin: '客服',
  system: '系统',
}
function date(value: string) {
  return new Date(value).toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function Conversations() {
  const session = useSession()
  return (
    <>
      <Header>
        <span className='me-auto text-sm font-medium'>会话中心</span>
        <ThemeSwitch />
      </Header>
      <Main fixed fluid id='content'>
        {session === 'authenticated' ? (
          <ConversationWorkspace />
        ) : (
          <ConnectionNotice />
        )}
      </Main>
    </>
  )
}

function ConversationWorkspace() {
  const [keyword, setKeyword] = useState('')
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState('all')
  const [page, setPage] = useState(1)
  const [selected, setSelected] = useState<Conversation | null>(null)
  useEffect(() => {
    const timer = setTimeout(() => {
      setSearch(keyword.trim())
      setPage(1)
    }, 300)
    return () => clearTimeout(timer)
  }, [keyword])
  const list = useQuery({
    queryKey: ['conversations', page, status, search],
    queryFn: ({ signal }) =>
      api<Page<Conversation>>(
        `/conversations?${new URLSearchParams({ page: String(page), page_size: '20', status: status === 'all' ? '' : status, keyword: search })}`,
        { signal }
      ),
    refetchInterval: 10000,
  })
  const current =
    list.data?.items?.find((item) => item.id === selected?.id) ?? selected
  return (
    <section className='flex min-h-0 flex-1 gap-6'>
      <aside
        className={cn(
          'flex w-full shrink-0 flex-col gap-4 md:w-64 xl:w-80',
          selected && 'hidden md:flex'
        )}
      >
        <div className='flex items-center justify-between'>
          <h1 className='text-2xl font-bold tracking-tight'>会话</h1>
          <Button
            size='icon'
            variant='ghost'
            aria-label='刷新会话'
            disabled={list.isFetching}
            onClick={() => void list.refetch()}
          >
            <RefreshCw className={cn(list.isFetching && 'animate-spin')} />
          </Button>
        </div>
        <Input
          aria-label='搜索会话'
          placeholder='搜索会话或访客…'
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
        />
        <Select
          value={status}
          onValueChange={(value) => {
            setStatus(value)
            setPage(1)
          }}
        >
          <SelectTrigger className='w-full' aria-label='会话状态'>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value='all'>全部状态</SelectItem>
            {Object.entries(statuses).map(([value, label]) => (
              <SelectItem key={value} value={value}>
                {label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <div className='min-h-0 flex-1 overflow-y-auto'>
          {list.isPending || list.isError || !list.data?.items?.length ? (
            <DataState
              loading={list.isPending}
              error={list.error}
              empty='没有符合条件的会话。可在组件体验中发起对话。'
              retry={() => void list.refetch()}
            />
          ) : (
            list.data.items.map((item) => (
              <button
                key={item.id}
                onClick={() => setSelected(item)}
                className={cn(
                  'mb-1 flex w-full gap-3 rounded-md p-3 text-left hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
                  selected?.id === item.id && 'bg-muted'
                )}
              >
                <Avatar className='size-9'>
                  <AvatarFallback>
                    <UserRound
                      className='size-5 text-muted-foreground'
                      aria-hidden='true'
                    />
                    <span className='sr-only'>访客头像</span>
                  </AvatarFallback>
                </Avatar>
                <div className='min-w-0 flex-1'>
                  <div className='flex items-center gap-2'>
                    <span className='truncate text-sm font-medium'>
                      {item.title || '未命名会话'}
                    </span>
                    <span className='ml-auto shrink-0 text-[10px] text-muted-foreground'>
                      {statuses[item.status] ?? item.status}
                    </span>
                  </div>
                  <p className='mt-1 line-clamp-2 text-xs leading-5 text-muted-foreground'>
                    {item.last_message || '暂无消息'}
                  </p>
                  <p className='mt-1 text-[10px] text-muted-foreground'>
                    {date(item.last_message_at || item.created_at)}
                  </p>
                </div>
              </button>
            ))
          )}
        </div>
        <div className='flex items-center justify-between border-t pt-3 text-xs text-muted-foreground'>
          <span>共 {list.data?.total ?? 0} 个</span>
          <div className='flex items-center gap-2'>
            <Button
              size='sm'
              variant='ghost'
              disabled={page === 1}
              onClick={() => setPage(page - 1)}
            >
              上一页
            </Button>
            <span>{page}</span>
            <Button
              size='sm'
              variant='ghost'
              disabled={!list.data || page * 20 >= list.data.total}
              onClick={() => setPage(page + 1)}
            >
              下一页
            </Button>
          </div>
        </div>
      </aside>
      {current ? (
        <ConversationThread
          key={current.id}
          conversation={current}
          onBack={() => setSelected(null)}
          onStatus={(status) => setSelected({ ...current, status })}
        />
      ) : (
        <div className='hidden min-w-0 flex-1 flex-col items-center justify-center rounded-lg border border-dashed text-muted-foreground md:flex'>
          <MessageSquare className='mb-4 size-10 stroke-1' />
          <h2 className='font-medium text-foreground'>选择一个会话</h2>
          <p className='mt-2 text-sm'>查看消息、AI 执行轨迹，或接管对话。</p>
        </div>
      )}
    </section>
  )
}

function ConversationThread({
  conversation,
  onBack,
  onStatus,
}: {
  conversation: Conversation
  onBack: () => void
  onStatus: (status: string) => void
}) {
  const id = conversation.id
  const client = useQueryClient()
  const [text, setText] = useState('')
  const [live, setLive] = useState<Message[]>([])
  const [drafts, setDrafts] = useState<Record<string, Draft>>({})
  const bottom = useRef<HTMLDivElement>(null)
  const follow = useRef(true)
  const history = useInfiniteQuery({
    queryKey: ['messages', id],
    initialPageParam: '',
    queryFn: ({ pageParam, signal }) =>
      api<MessagePage>(
        `/conversations/${id}/messages?${new URLSearchParams({ limit: '50', before_id: pageParam })}`,
        { signal }
      ),
    getNextPageParam: (last) => (last.has_more ? last.next_cursor : undefined),
  })
  const refresh = () => {
    void client.invalidateQueries({ queryKey: ['conversations'] })
    void client.invalidateQueries({ queryKey: ['messages', id] })
  }
  const connection = useEvents(
    id,
    (event) => {
      if (event.message) {
        const message = {
          ...event.message,
          reasoning_trace: event.reasoning_trace,
        }
        setLive((items) => mergeMessages([items], [message]))
        void client.invalidateQueries({ queryKey: ['conversations'] })
      }
      setDrafts((previous) => updateDrafts(previous, event))
    },
    () => {
      setDrafts({})
      refresh()
    }
  )
  const send = useMutation({
    mutationFn: (content: string) =>
      api<Message>(`/conversations/${id}/messages`, {
        method: 'POST',
        body: JSON.stringify({ content }),
      }),
    onSuccess: (message) => {
      setLive((items) => mergeMessages([items], [message]))
      setText('')
      follow.current = true
      refresh()
    },
  })
  const change = useMutation({
    mutationFn: (action: string) =>
      action === 'accept'
        ? api(`/conversations/${id}/accept-handoff`, {
            method: 'POST',
            body: '{}',
          })
        : api(`/conversations/${id}`, {
            method: 'PATCH',
            body: JSON.stringify({ status: action }),
          }),
    onSuccess: (_data, action) => {
      onStatus(action === 'accept' ? 'human_active' : action)
      refresh()
    },
  })
  const messages = mergeMessages(
    history.data?.pages.map((page) => page.items) ?? [],
    live
  )
  const tail = messages[messages.length - 1]
  const draftSignature = Object.values(drafts)
    .map(
      (draft) =>
        `${draft.content}|${(draft.steps ?? []).map((s) => `${s.step_id}:${s.status}`).join(',')}`
    )
    .join('')
  useEffect(() => {
    if (follow.current) bottom.current?.scrollIntoView({ block: 'end' })
  }, [tail?.id, draftSignature])
  return (
    <div className='flex min-h-0 min-w-0 flex-1 flex-col rounded-lg border'>
      <div className='flex flex-wrap items-center gap-3 border-b p-4'>
        <Button
          variant='ghost'
          size='icon'
          className='md:hidden'
          aria-label='返回会话列表'
          onClick={onBack}
        >
          <ArrowLeft />
        </Button>
        <Avatar>
          <AvatarFallback>
            <UserRound
              className='size-5 text-muted-foreground'
              aria-hidden='true'
            />
            <span className='sr-only'>访客头像</span>
          </AvatarFallback>
        </Avatar>
        <div className='min-w-0 flex-1'>
          <h2 className='truncate text-sm font-semibold'>
            {conversation.title || '未命名会话'}
          </h2>
          <p className='mt-1 text-xs text-muted-foreground'>
            {connection} · {statuses[conversation.status]}
          </p>
        </div>
        <div className='flex gap-2'>
          {conversation.status !== 'closed' &&
            conversation.status !== 'human_active' && (
              <Button
                size='sm'
                variant='outline'
                disabled={change.isPending}
                onClick={() => change.mutate('accept')}
              >
                人工接管
              </Button>
            )}
          <Button
            size='sm'
            variant='ghost'
            disabled={change.isPending}
            onClick={() =>
              change.mutate(
                conversation.status === 'closed' ? 'open' : 'closed'
              )
            }
          >
            {conversation.status === 'closed' ? '重新打开' : '关闭会话'}
          </Button>
        </div>
      </div>
      {conversation.handoff_reason && (
        <p className='border-b bg-muted/50 px-4 py-2 text-xs'>
          转人工原因：{conversation.handoff_reason}
        </p>
      )}
      {change.error && (
        <p role='alert' className='px-4 py-2 text-sm text-destructive'>
          {change.error.message}
        </p>
      )}
      <div
        className='min-h-0 flex-1 space-y-5 overflow-y-auto p-4 sm:p-6'
        onScroll={(e) => {
          const el = e.currentTarget
          follow.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80
        }}
      >
        {history.hasNextPage && (
          <div className='text-center'>
            <Button
              size='sm'
              variant='ghost'
              disabled={history.isFetchingNextPage}
              onClick={() => {
                follow.current = false
                const el = bottom.current?.parentElement
                const height = el?.scrollHeight ?? 0
                void history.fetchNextPage().then(() =>
                  requestAnimationFrame(() => {
                    if (el) el.scrollTop += el.scrollHeight - height
                  })
                )
              }}
            >
              {history.isFetchingNextPage ? '加载中…' : '加载更早消息'}
            </Button>
          </div>
        )}
        {(history.isPending || history.isError || !messages.length) && (
          <DataState
            loading={history.isPending}
            error={history.error}
            empty='暂无消息'
            retry={() => void history.refetch()}
          />
        )}
        {messages.map((message) => (
          <article
            key={message.id}
            className={cn(
              'flex flex-col items-start',
              message.sender_type === 'admin' && 'items-end'
            )}
          >
            <div className='mb-1.5 flex gap-2 text-xs text-muted-foreground'>
              <span>{senders[message.sender_type] ?? message.sender_type}</span>
              <time>{date(message.created_at)}</time>
            </div>
            <div
              className={cn(
                'max-w-full rounded-lg px-4 py-3 sm:max-w-[90%]',
                message.sender_type === 'admin'
                  ? 'bg-primary text-primary-foreground'
                  : message.sender_type === 'visitor'
                    ? 'bg-muted'
                    : 'border'
              )}
            >
              <Markdown>{message.content}</Markdown>
              {message.reasoning_trace && (
                <details className='mt-3 border-t pt-2 text-xs'>
                  <summary className='cursor-pointer text-muted-foreground'>
                    执行轨迹 · {message.reasoning_trace.steps.length} 步 ·{' '}
                    {(message.reasoning_trace.total_time_ms / 1000).toFixed(1)}{' '}
                    秒
                    {message.reasoning_trace.token_usage?.total_tokens
                      ? ` · ${message.reasoning_trace.token_usage.total_tokens} tokens`
                      : ''}
                  </summary>
                  <ol className='mt-3 space-y-3'>
                    {message.reasoning_trace.steps.map((step, index) => (
                      <li key={index} className='border-l-2 pl-3'>
                        <p className='font-medium'>
                          {step.title}{' '}
                          <span className='font-normal text-muted-foreground'>
                            {step.duration_ms} ms
                          </span>
                        </p>
                        <p className='mt-1 break-words whitespace-pre-wrap text-muted-foreground'>
                          {step.content}
                        </p>
                        {step.data && (
                          <details className='mt-1'>
                            <summary className='cursor-pointer'>
                              内部详情（仅管理员）
                            </summary>
                            <pre className='mt-2 max-h-56 overflow-auto rounded bg-muted p-2 break-all whitespace-pre-wrap'>
                              {JSON.stringify(step.data, null, 2)}
                            </pre>
                          </details>
                        )}
                      </li>
                    ))}
                  </ol>
                </details>
              )}
            </div>
          </article>
        ))}
        {Object.entries(drafts).map(([key, draft]) => (
          <article
            key={key}
            className='max-w-full rounded-lg border p-4 sm:max-w-[90%]'
          >
            <Badge variant='secondary' className='mb-2'>
              {draft.failed ? '生成中断，等待恢复' : 'AI 正在回复'}
            </Badge>
            {draft.steps && draft.steps.length > 0 && (
              <ul className='mb-3 space-y-1.5 rounded-md border bg-muted/40 p-2.5 text-xs'>
                {draft.steps.map((step) => (
                  <li
                    key={step.step_id}
                    className='flex items-center gap-2 text-muted-foreground'
                  >
                    {step.status === 'running' ? (
                      <Loader2 className='size-3.5 shrink-0 animate-spin text-primary' />
                    ) : step.status === 'success' ? (
                      <CheckCircle2 className='size-3.5 shrink-0 text-emerald-600' />
                    ) : step.status === 'skipped' ? (
                      <MinusCircle className='size-3.5 shrink-0 text-muted-foreground' />
                    ) : (
                      <AlertCircle className='size-3.5 shrink-0 text-destructive' />
                    )}
                    <span className='font-medium text-foreground'>
                      {step.title}
                    </span>
                    {step.tool_name && (
                      <code className='rounded bg-muted px-1 py-0.5 text-[10px]'>
                        {step.tool_name}
                      </code>
                    )}
                    {step.summary && (
                      <span className='truncate'>{step.summary}</span>
                    )}
                    {step.status !== 'running' &&
                      typeof step.duration_ms === 'number' && (
                        <span className='ml-auto shrink-0 text-[10px]'>
                          {step.duration_ms} ms
                        </span>
                      )}
                  </li>
                ))}
              </ul>
            )}
            <Markdown streaming>
              {draft.content ||
                (draft.steps?.some((step) => step.status === 'running')
                  ? '正在调用工具分析问题…'
                  : '正在处理…')}
            </Markdown>
          </article>
        ))}
        <div ref={bottom} />
      </div>
      <form
        className='border-t p-4'
        onSubmit={(e) => {
          e.preventDefault()
          if (text.trim() && !send.isPending) send.mutate(text.trim())
        }}
      >
        {send.error && (
          <p role='alert' className='mb-2 text-sm text-destructive'>
            {send.error.message} 内容已保留，可重试。
          </p>
        )}
        <div className='flex items-end gap-2'>
          <Textarea
            aria-label='客服回复'
            placeholder={
              conversation.status === 'closed'
                ? '重新打开会话后可回复'
                : '以客服身份回复…（Cmd/Ctrl + Enter 发送）'
            }
            value={text}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) => {
              if (
                e.key === 'Enter' &&
                (e.metaKey || e.ctrlKey) &&
                text.trim() &&
                !send.isPending &&
                conversation.status !== 'closed'
              ) {
                e.preventDefault()
                send.mutate(text.trim())
              }
            }}
            disabled={conversation.status === 'closed' || send.isPending}
            className='max-h-40 min-h-20 resize-y'
          />
          <Button
            type='submit'
            disabled={
              !text.trim() || send.isPending || conversation.status === 'closed'
            }
          >
            <Send className='size-4' />
            <span>{send.isPending ? '发送中' : '发送'}</span>
          </Button>
        </div>
        <p className='mt-2 text-xs text-muted-foreground'>
          以管理员身份发送。需要停止 AI 自动回复时，请先人工接管。
        </p>
      </form>
    </div>
  )
}
