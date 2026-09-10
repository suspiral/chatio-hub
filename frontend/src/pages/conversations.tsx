import { useEffect, useRef, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { ArrowLeft, ChevronLeft, ChevronRight, MessageSquare, RefreshCw, Search, Send, UserCheck, UserRound } from "lucide-react"
import { API_BASE, IS_MOCK_API, api, type Conversation } from "@/api"
import { cn } from "@/lib/utils"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { ConversationSSEEvent, useConversationSSE } from "@/hooks/useConversationSSE"
import type { Message, ReasoningTrace } from "@/types/reasoning"
import { ExecutionTrace } from "@/components/ExecutionTrace"
import { MarkdownMessage } from "@/components/MarkdownMessage"

const STATUS_LABELS: Record<string, string> = {
  open: "进行中",
  needs_human: "待接管",
  human_active: "已接管",
  closed: "已关闭",
  pending: "待处理",
}

export function Conversations({ token }: { token: string }) {
  const messagesContainer = useRef<HTMLDivElement>(null)
  const selectedIdRef = useRef<string | null>(null)
  const [selectedConversation, setSelectedConversation] = useState<Conversation | null>(null)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState("")
  const [statusFilter, setStatusFilter] = useState("")
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [messages, setMessages] = useState<Message[]>([])
  const [loadingMessages, setLoadingMessages] = useState(false)
  const [loadingOlderMessages, setLoadingOlderMessages] = useState(false)
  const [hasMoreMessages, setHasMoreMessages] = useState(false)
  const [olderMessagesCursor, setOlderMessagesCursor] = useState("")
  const [replyContent, setReplyContent] = useState("")
  const [sending, setSending] = useState(false)
  const [error, setError] = useState("")
  const [accepting, setAccepting] = useState(false)
  const conversationsQuery = useQuery({
    queryKey: ["admin", "conversations", { keyword: keyword.trim(), status: statusFilter, page }],
    queryFn: () => api.listConversations(token, {
      keyword: keyword.trim(),
      status: statusFilter,
      page,
      page_size: 20,
    }),
    enabled: Boolean(token),
    refetchInterval: 5000,
  })
  const conversations = conversationsQuery.data?.items ?? []
  const loading = conversationsQuery.isLoading
  const listError = conversationsQuery.error instanceof Error
    ? conversationsQuery.error.message
    : conversationsQuery.error
      ? "加载管理数据失败。"
      : ""

  // 缓存 SSE 推送中的执行轨迹，以消息编号为键
  const [reasoningTraces, setReasoningTraces] = useState<Record<string, ReasoningTrace>>({})

  // 通过 SSE 接收实时消息，管理员使用请求头中的令牌完成鉴权
  const sseStatus = useConversationSSE({
    conversationId: IS_MOCK_API ? undefined : selectedId ?? undefined,
    apiBase: API_BASE,
    auth: { kind: "admin", token },
    onEvent: handleRealtimeEvent,
  })

  function handleRealtimeEvent(event: ConversationSSEEvent) {
    if (event.conversation_id !== selectedId) return

    if (event.type === "message.started" && event.stream_id) {
      const streamMessage: Message = {
        id: `stream:${event.stream_id}`,
        conversation_id: event.conversation_id,
        sender_type: "assistant",
        content: "",
        created_at: new Date().toISOString(),
        streaming: true,
        stream_id: event.stream_id,
      }
      setMessages((current) => [
        ...current.filter((message) => message.stream_id !== event.stream_id),
        streamMessage,
      ])
      setTimeout(scrollToBottom, 0)
      return
    }

    if (event.type === "message.delta" && event.stream_id && event.delta) {
      setMessages((current) => current.map((message) =>
        message.stream_id === event.stream_id
          ? { ...message, content: message.content + event.delta }
          : message
      ))
      setTimeout(scrollToBottom, 0)
      return
    }

    if (event.type === "message.reset" && event.stream_id) {
      setMessages((current) => current.map((message) =>
        message.stream_id === event.stream_id ? { ...message, content: "" } : message
      ))
      return
    }

    if (event.type === "message.failed" && event.stream_id) {
      setMessages((current) => current.filter((message) => message.stream_id !== event.stream_id))
      return
    }

    if ((event.type === "message" || event.type === "message.completed") && event.message) {
      if (event.reasoning_trace && event.message_id) {
        setReasoningTraces((current) => ({
          ...current,
          [event.message_id!]: event.reasoning_trace,
        }))
      }

      const persisted: Message = {
        ...event.message,
        conversation_id: event.conversation_id,
        sender_type: event.message.sender_type as Message["sender_type"],
        reasoning_trace: event.reasoning_trace,
      }
      setMessages((current) => {
        const withoutTransient = current.filter((message) =>
          (!event.stream_id || message.stream_id !== event.stream_id) && message.id !== persisted.id
        )
        return [...withoutTransient, persisted]
      })
      setTimeout(scrollToBottom, 0)
      void loadConversations()
    }
  }

  // 选择会话后立即加载消息
  useEffect(() => {
    if (selectedId) {
      setMessages([])
      setLoadingOlderMessages(false)
      setReasoningTraces({})
      setHasMoreMessages(false)
      setOlderMessagesCursor("")
      void loadMessages(selectedId)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedId])

  // SSE 未连接时快速轮询；连接正常时仍低频对账一次，避免 best-effort
  // Pub/Sub 恰好丢失 completed 事件后，临时流式气泡长期停留。
  useEffect(() => {
    if (!selectedId) return
    const intervalMs = sseStatus === "open" ? 15000 : 3000
    const interval = setInterval(() => loadMessages(selectedId, "", false, false), intervalMs)
    return () => clearInterval(interval)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sseStatus, selectedId])

  async function loadConversations() {
    await conversationsQuery.refetch()
  }

  async function loadMessages(
    conversationId: string,
    beforeId = "",
    showLoading = true,
    scrollAfterLoad = true,
  ) {
    if (beforeId) {
      setLoadingOlderMessages(true)
    } else if (showLoading) {
      setLoadingMessages(true)
    }
    if (showLoading) setError("")
    try {
      const result = await api.listConversationMessages(token, conversationId, {
        before_id: beforeId || undefined,
        limit: 50,
      })
      if (selectedIdRef.current !== conversationId) return
      if (beforeId) {
        setMessages((current) => {
          const known = new Set(current.map((message) => message.id))
          return [...result.items.filter((message) => !known.has(message.id)), ...current]
        })
      } else {
        setMessages((current) => {
          const transient = current.filter((message) => {
            if (!message.streaming) return false
            const startedAt = Date.parse(message.created_at)
            return !result.items.some((persisted) =>
              persisted.sender_type === "assistant" &&
              Date.parse(persisted.created_at) >= startedAt
            )
          })
          const persistedIDs = new Set(result.items.map((message) => message.id))
          return [
            ...current.filter(message => !message.streaming && message.conversation_id === conversationId && !persistedIDs.has(message.id)),
            ...result.items,
            ...transient.filter((message) => !persistedIDs.has(message.id)),
          ]
        })
        if (scrollAfterLoad) setTimeout(() => scrollToBottom(), 100)
      }
      // 轮询最新页不能覆盖已向前翻页的游标。
      if (beforeId || showLoading) {
        setHasMoreMessages(result.has_more)
        setOlderMessagesCursor(result.next_cursor || "")
      }
    } catch (error) {
      if (selectedIdRef.current !== conversationId) return
      console.error("加载管理数据失败。", error)
      setError(error instanceof Error ? error.message : "加载管理数据失败。")
    } finally {
      if (selectedIdRef.current === conversationId) {
        if (beforeId) {
          setLoadingOlderMessages(false)
        } else if (showLoading) {
          setLoadingMessages(false)
        }
      }
    }
  }

  async function sendReply() {
    if (!selectedId || !replyContent.trim() || sending) return
    setSending(true)
    setError("")
    try {
      await api.sendMessage(token, selectedId, replyContent.trim())
      if (selectedIdRef.current === selectedId) {
        setReplyContent("")
        await loadMessages(selectedId, "", false, true)
      }
      await loadConversations()
    } catch (error: any) {
      if (selectedIdRef.current === selectedId) setError(error.message || "发送消息失败。")
    } finally {
      setSending(false)
    }
  }

  async function acceptHandoff() {
    if (!selectedId || accepting) return
    setAccepting(true)
    try {
      await api.acceptHandoff(token, selectedId)
      await loadConversations()
      await loadMessages(selectedId, "", false, false)
    } catch (error: any) {
      setError(error.message || "接管失败")
    } finally {
      setAccepting(false)
    }
  }

  async function updateStatus(conversationId: string, status: string) {
    try {
      const updated = await api.updateConversationStatus(token, conversationId, status)
      if (selectedIdRef.current === conversationId) setSelectedConversation(updated)
      await loadConversations()
      if (selectedId === conversationId) {
        await loadMessages(conversationId, "", false, false)
      }
    } catch (error) {
      setError(error instanceof Error ? error.message : "更新会话状态失败")
    }
  }

  function scrollToBottom() {
    const container = messagesContainer.current
    if (container) {
      container.scrollTop = container.scrollHeight
    }
  }

  function selectConversation(conversation: Conversation) {
    selectedIdRef.current = conversation.id
    setSelectedConversation(conversation)
    setSelectedId(conversation.id)
    setError("")
    setReplyContent("")
  }

  const selectedConv = conversations.find(c => c.id === selectedId) ?? selectedConversation

  return (
    <div className="flex min-h-0 flex-1 gap-6">
      <section aria-label="会话列表" className={cn("flex min-h-0 w-full shrink-0 flex-col gap-3 sm:w-56 lg:w-72 2xl:w-80", selectedId && "hidden sm:flex")}>
        <div className="flex items-center justify-between py-2">
          <h1 className="text-2xl font-bold tracking-tight">会话</h1>
          <Button variant="ghost" size="icon" onClick={() => void loadConversations()} aria-label="刷新会话"><RefreshCw className={conversationsQuery.isFetching ? "animate-spin" : ""} /></Button>
        </div>
        <div className="relative">
          <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input aria-label="搜索会话" placeholder="搜索会话..." value={keyword} onChange={event => { setKeyword(event.target.value); setPage(1) }} className="h-10 pl-9" />
        </div>
        <select aria-label="会话状态" value={statusFilter} onChange={event => { setStatusFilter(event.target.value); setPage(1) }} className="h-9 shrink-0 rounded-md border bg-background px-2 text-sm">
          <option value="">全部状态</option><option value="needs_human">待接管</option><option value="human_active">已接管</option><option value="closed">已关闭</option>
        </select>
        {listError && <p className="text-sm text-destructive" role="alert">{listError}</p>}
        <div className="min-h-0 flex-1 overflow-y-auto">
          {loading ? [1, 2, 3, 4].map(item => <div key={item} className="mb-2 h-20 animate-pulse rounded-md bg-muted" />) : conversations.length === 0 ? (
            <p className="py-12 text-center text-sm text-muted-foreground">{listError ? "暂时无法加载会话" : "暂无符合条件的会话"}</p>
          ) : conversations.map(conv => (
            <button key={conv.id} type="button" aria-pressed={selectedId === conv.id} onClick={() => selectConversation(conv)} className={cn("mb-1 flex w-full gap-3 rounded-md px-2 py-3 text-left text-sm hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring", selectedId === conv.id && "bg-muted")}>
              <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"><UserRound className="size-4" /></span>
              <span className="min-w-0 flex-1">
                <span className="flex items-center justify-between gap-2"><span className="truncate font-medium">{conv.title || conv.visitor_id}</span><span className="shrink-0 text-[11px] text-muted-foreground">{conv.last_message_at ? new Date(conv.last_message_at).toLocaleDateString("zh-CN", { month: "numeric", day: "numeric" }) : ""}</span></span>
                <span className="mt-1 block truncate text-xs text-muted-foreground">{conv.last_message || conv.visitor_id}</span>
                <span className="mt-1 block text-xs text-muted-foreground">{STATUS_LABELS[conv.status] || "未知状态"}</span>
              </span>
            </button>
          ))}
        </div>
        <div className="flex shrink-0 items-center justify-between border-t pt-3 text-xs text-muted-foreground">
          <span>共 {conversationsQuery.data?.total ?? 0} 个会话</span>
          <div className="flex items-center gap-1">
            <Button size="icon" variant="ghost" className="size-7" disabled={page <= 1} onClick={() => setPage(value => value - 1)} aria-label="上一页会话"><ChevronLeft /></Button>
            <span>{page}</span>
            <Button size="icon" variant="ghost" className="size-7" disabled={page * 20 >= (conversationsQuery.data?.total ?? 0)} onClick={() => setPage(value => value + 1)} aria-label="下一页会话"><ChevronRight /></Button>
          </div>
        </div>
      </section>

      <section aria-label="会话消息" className={cn("min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-md border bg-background", selectedId ? "flex" : "hidden sm:flex")}>
        {!selectedId ? (
          <div className="flex flex-1 flex-col items-center justify-center gap-4 p-6 text-center">
            <div className="flex size-16 items-center justify-center rounded-full border-2"><MessageSquare className="size-7" /></div>
            <div className="space-y-2"><h2 className="text-xl font-semibold">会话消息</h2><p className="text-sm text-muted-foreground">选择左侧会话，查看消息与执行轨迹。</p></div>
          </div>
        ) : (
          <>
            <div className="flex shrink-0 flex-wrap items-center gap-3 border-b p-4">
              <Button variant="ghost" size="icon" className="-ml-2 size-8 sm:hidden" onClick={() => { selectedIdRef.current = null; setSelectedId(null) }} aria-label="返回会话列表"><ArrowLeft /></Button>
              <div className="min-w-0 flex-1">
                <h2 className="truncate text-sm font-semibold">{selectedConv?.title || selectedConv?.visitor_id || "访客会话"}</h2>
                <p className="mt-1 truncate text-xs text-muted-foreground" title={selectedId}>{IS_MOCK_API ? "演示数据" : sseStatus === "open" ? "实时连接已建立" : "正在同步消息"} · {STATUS_LABELS[selectedConv?.status || ""] || "未知状态"}</p>
              </div>
              <div className="flex items-center gap-2">
                {selectedConv?.status === "needs_human" && <Button size="sm" onClick={() => void acceptHandoff()} disabled={accepting}><UserCheck />{accepting ? "接管中..." : "接管"}</Button>}
                <Button size="sm" variant="outline" onClick={() => void updateStatus(selectedId, selectedConv?.status === "closed" ? "open" : "closed")}>{selectedConv?.status === "closed" ? "重新打开" : "关闭会话"}</Button>
              </div>
            </div>
            <div ref={messagesContainer} id="messages-container" className="min-h-0 flex-1 space-y-5 overflow-y-auto overscroll-contain p-4">
              {loadingMessages ? <p className="py-6 text-center text-sm text-muted-foreground">加载中...</p> : messages.length === 0 ? <p className="py-6 text-center text-sm text-muted-foreground">暂无消息</p> : (
                <>
                  {hasMoreMessages && olderMessagesCursor && <div className="text-center"><Button size="sm" variant="ghost" disabled={loadingOlderMessages} onClick={() => void loadMessages(selectedId, olderMessagesCursor)}>{loadingOlderMessages ? "加载中..." : "加载更早消息"}</Button></div>}
                  {messages.map(msg => (
                    <div key={msg.id} className={cn("flex min-w-0 flex-col", msg.sender_type === "visitor" ? "items-end" : "items-start")}>
                      <span className="mb-1 text-[11px] text-muted-foreground">{msg.sender_type === "visitor" ? "访客" : msg.sender_type === "assistant" ? "AI 助手" : msg.sender_type === "admin" ? "管理员" : "系统"}</span>
                      <div className={cn("min-w-0 max-w-[92%] break-words px-3 py-2 sm:max-w-[85%] lg:max-w-[75%]", msg.sender_type === "visitor" ? "rounded-[16px_16px_0_16px] bg-primary text-primary-foreground" : "rounded-[16px_16px_16px_0] bg-muted")}>
                        {msg.sender_type === "assistant" && !msg.streaming ? <MarkdownMessage content={msg.content} /> : <p className="whitespace-pre-wrap break-words text-sm leading-6">{msg.content || "正在生成…"}</p>}
                        <time className="mt-1 block text-right text-[11px] opacity-60">{new Date(msg.created_at).toLocaleTimeString("zh-CN", { hour: "2-digit", minute: "2-digit" })}</time>
                      </div>
                      {msg.sender_type === "assistant" && (msg.reasoning_trace || reasoningTraces[msg.id]) && <div className="mt-1 w-full min-w-0 max-w-[95%] lg:max-w-[85%]"><ExecutionTrace trace={msg.reasoning_trace ?? reasoningTraces[msg.id]} /></div>}
                    </div>
                  ))}
                </>
              )}
            </div>
            <div className="shrink-0 px-4 pb-4">
              {error && <p role="alert" className="mb-2 text-sm text-destructive">{error}</p>}
              <form onSubmit={event => { event.preventDefault(); void sendReply() }} className="flex items-end gap-2 rounded-md border bg-card p-2 focus-within:ring-1 focus-within:ring-ring">
                <textarea aria-label="回复内容" value={replyContent} onChange={event => setReplyContent(event.target.value)} onKeyDown={event => { if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing) { event.preventDefault(); void sendReply() } }} placeholder="输入回复，Shift + Enter 换行" rows={2} className="min-w-0 flex-1 resize-none bg-transparent px-1 py-1 text-sm leading-6 outline-none placeholder:text-muted-foreground" disabled={sending} />
                <Button type="submit" size="icon" className="size-8 shrink-0" aria-label="发送回复" disabled={!replyContent.trim() || sending}><Send /></Button>
              </form>
            </div>
          </>
        )}
      </section>
    </div>
  )
}
