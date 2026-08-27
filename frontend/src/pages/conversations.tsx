import { useEffect, useState } from "react"
import { BellRing, MessageSquare, Search, Send, UserCheck } from "lucide-react"
import { API_BASE, api, Conversation } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { ConversationSSEEvent, useConversationSSE } from "@/hooks/useConversationSSE"
import { useTranslation } from "@/i18n"
import { ReasoningTrace, type Message } from "@/types/reasoning"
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
  const { t } = useTranslation()
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [keyword, setKeyword] = useState("")
  const [statusFilter, setStatusFilter] = useState("")
  const [loading, setLoading] = useState(true)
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
  const [listError, setListError] = useState("")

  // 缓存 SSE 推送中的执行轨迹，以消息编号为键
  const [reasoningTraces, setReasoningTraces] = useState<Record<string, any>>({})

  useEffect(() => {
    const debounceTimer = window.setTimeout(
      () => void loadConversations(true),
      keyword ? 250 : 0,
    )
    const interval = window.setInterval(() => void loadConversations(false), 5000)
    return () => {
      window.clearTimeout(debounceTimer)
      window.clearInterval(interval)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [keyword, statusFilter])

  // 通过 SSE 接收实时消息，管理员使用请求头中的令牌完成鉴权
  const sseStatus = useConversationSSE({
    conversationId: selectedId ?? undefined,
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
          message.stream_id !== event.stream_id && message.id !== persisted.id
        )
        return [...withoutTransient, persisted]
      })
      setTimeout(scrollToBottom, 0)
      void loadConversations(false)
    }
  }

  // 选择会话后立即加载消息
  useEffect(() => {
    if (selectedId) loadMessages(selectedId)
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

  async function loadConversations(showLoading = false) {
    if (showLoading) setLoading(true)
    setListError("")
    try {
      const result = await api.listConversations(token, {
        keyword: keyword.trim(),
        status: statusFilter
      })
      setConversations(result.items)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
      setListError(error instanceof Error ? error.message : t("errors.loadFailed"))
    } finally {
      if (showLoading) setLoading(false)
    }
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
    setError("")
    try {
      const result = await api.listConversationMessages(token, conversationId, {
        before_id: beforeId || undefined,
        limit: 50,
      })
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
            ...result.items,
            ...transient.filter((message) => !persistedIDs.has(message.id)),
          ]
        })
        if (scrollAfterLoad) setTimeout(() => scrollToBottom(), 100)
      }
      setHasMoreMessages(result.has_more)
      setOlderMessagesCursor(result.next_cursor || "")
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
      setError(error instanceof Error ? error.message : t("errors.loadFailed"))
    } finally {
      if (beforeId) {
        setLoadingOlderMessages(false)
      } else if (showLoading) {
        setLoadingMessages(false)
      }
    }
  }

  async function sendReply() {
    if (!selectedId || !replyContent.trim() || sending) return
    setSending(true)
    setError("")
    try {
      await api.sendMessage(token, selectedId, replyContent.trim())
      setReplyContent("")
      await loadMessages(selectedId, "", false, true)
      await loadConversations(false)
    } catch (error: any) {
      setError(error.message || t("errors.sendFailed"))
    } finally {
      setSending(false)
    }
  }

  async function acceptHandoff() {
    if (!selectedId || accepting) return
    setAccepting(true)
    try {
      await api.acceptHandoff(token, selectedId)
      await loadConversations(false)
      await loadMessages(selectedId, "", false, false)
    } catch (error: any) {
      setError(error.message || "接管失败")
    } finally {
      setAccepting(false)
    }
  }

  async function updateStatus(conversationId: string, status: string) {
    try {
      await api.updateConversationStatus(token, conversationId, status)
      await loadConversations(false)
      if (selectedId === conversationId) {
        await loadMessages(conversationId, "", false, false)
      }
    } catch (error) {
      console.error(t("errors.saveFailed"), error)
    }
  }

  function scrollToBottom() {
    const container = document.getElementById("messages-container")
    if (container) {
      container.scrollTop = container.scrollHeight
    }
  }

  function getStatusVariant(status: string) {
    if (status === "needs_human") return "destructive"
    if (status === "human_active") return "default"
    return "secondary"
  }

  const selectedConv = conversations.find(c => c.id === selectedId)

  return (
    <div className="grid min-h-[calc(100dvh-210px)] min-w-0 grid-cols-1 gap-4 xl:grid-cols-[360px_minmax(0,1fr)] xl:gap-6">
      {/* 会话列表 */}
      <div className="flex max-h-[420px] min-w-0 flex-col space-y-4 overflow-hidden xl:max-h-none">
        <div className="flex flex-wrap gap-2">
          <Button
            size="sm"
            variant={statusFilter === "" ? "default" : "outline"}
            onClick={() => setStatusFilter("")}
          >
            {t("admin.filterAll")}
          </Button>
          <Button
            size="sm"
            variant={statusFilter === "needs_human" ? "default" : "outline"}
            onClick={() => setStatusFilter("needs_human")}
          >
            <BellRing className="h-3.5 w-3.5" />
            待接管
          </Button>
          <Button
            size="sm"
            variant={statusFilter === "human_active" ? "default" : "outline"}
            onClick={() => setStatusFilter("human_active")}
          >
            已接管
          </Button>
          <Button
            size="sm"
            variant={statusFilter === "closed" ? "default" : "outline"}
            onClick={() => setStatusFilter("closed")}
          >
            {t("admin.filterClosed")}
          </Button>
        </div>

        <div className="relative">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
          <Input
            placeholder={t("admin.searchPlaceholder")}
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && loadConversations()}
            className="pl-9"
          />
        </div>

        {listError && (
          <p className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-700" role="alert">
            {listError}
          </p>
        )}

        <div className="flex-1 overflow-y-auto space-y-2">
          {loading ? (
            <div className="space-y-2">
              {[1,2,3,4].map(i => (
                <div key={i} className="h-20 animate-pulse rounded-lg bg-slate-100" />
              ))}
            </div>
          ) : conversations.length === 0 ? (
            <div className="flex items-start gap-4 rounded-lg border border-slate-200 bg-slate-50 p-6">
              <div className="rounded-lg bg-white p-3 shadow-sm">
                <MessageSquare className="h-6 w-6 text-slate-400" />
              </div>
              <div>
                <p className="text-sm font-medium text-slate-900">{t("admin.noConversations")}</p>
                <p className="mt-1 text-sm text-slate-600">等待访客发起对话</p>
              </div>
            </div>
          ) : (
            conversations.map((conv) => (
              <div
                key={conv.id}
                onClick={() => setSelectedId(conv.id)}
                className={`cursor-pointer rounded-lg border p-3 transition-colors ${
                  selectedId === conv.id
                    ? "border-blue-500 bg-blue-50"
                    : "border-slate-200 bg-white hover:bg-slate-50"
                }`}
              >
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0 flex-1">
                    <p className="text-sm font-medium text-slate-950 truncate">
                      {conv.visitor_id.slice(0, 20)}...
                    </p>
                    <p className="mt-0.5 text-xs text-slate-500">
                      {t("admin.lastMessage")}: {conv.last_message_at ? new Date(conv.last_message_at).toLocaleString("zh-CN") : "暂无"}
                    </p>
                  </div>
                  <Badge variant={getStatusVariant(conv.status)}>{STATUS_LABELS[conv.status] || "未知状态"}</Badge>
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      {/* 消息区域 */}
      <div className="flex min-h-[520px] min-w-0 flex-col overflow-hidden rounded-lg border border-slate-200 bg-white">
        {!selectedId ? (
          <div className="flex-1 flex items-center justify-center">
            <div className="text-center">
              <MessageSquare className="mx-auto h-16 w-16 text-slate-300" />
              <p className="mt-4 text-sm text-slate-600">{t("admin.selectConversation")}</p>
            </div>
          </div>
        ) : (
          <>
            {/* 会话信息 */}
            <div className="flex flex-col gap-3 border-b border-slate-200 p-4 sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0">
                <p className="font-medium text-slate-950">{selectedConv?.visitor_id}</p>
                <p className="truncate text-xs text-slate-500">会话编号：{selectedConv?.id}</p>
              </div>
              <div className="flex flex-wrap gap-2">
                {selectedConv?.status === "needs_human" && (
                  <Button
                    size="sm"
                    onClick={acceptHandoff}
                    disabled={accepting}
                  >
                    <UserCheck className="h-4 w-4" />
                    {accepting ? "接管中..." : "接管对话"}
                  </Button>
                )}
                <Button
                  size="sm"
                  variant={selectedConv?.status === "open" ? "default" : "outline"}
                  onClick={() => updateStatus(selectedId, "open")}
                >
                  进行中
                </Button>
                <Button
                  size="sm"
                  variant={selectedConv?.status === "closed" ? "secondary" : "outline"}
                  onClick={() => updateStatus(selectedId, "closed")}
                >
                  {t("admin.filterClosed")}
                </Button>
              </div>
            </div>

            {/* 消息列表 */}
            <div id="messages-container" className="flex-1 overflow-y-auto p-4 space-y-3 bg-slate-50">
              {loadingMessages ? (
                <p className="text-center text-sm text-slate-500">{t("common.loading")}</p>
              ) : messages.length === 0 ? (
                <p className="text-center text-sm text-slate-500">{t("admin.noMessages")}</p>
              ) : (
                <>
                  {hasMoreMessages && olderMessagesCursor && (
                    <div className="flex justify-center pb-2">
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={loadingOlderMessages}
                        onClick={() => loadMessages(selectedId, olderMessagesCursor)}
                      >
                        {loadingOlderMessages ? t("common.loading") : "加载更早消息"}
                      </Button>
                    </div>
                  )}
                  {messages.map((msg) => (
                  <div
                    key={msg.id}
                    className={`flex flex-col ${msg.sender_type === "visitor" ? "items-end" : "items-start"}`}
                  >
                    <div
                      className={`max-w-[88%] rounded-lg px-4 py-2 sm:max-w-[70%] ${
                        msg.sender_type === "visitor"
                          ? "bg-blue-500 text-white"
                          : "bg-white text-slate-950 border border-slate-200"
                      }`}
                    >
                      {msg.sender_type === "assistant" ? (
                        msg.streaming ? (
                          <p className="text-sm whitespace-pre-wrap break-words">
                            {msg.content || "正在生成…"}
                          </p>
                        ) : (
                          <MarkdownMessage content={msg.content} />
                        )
                      ) : (
                        <p className="text-sm whitespace-pre-wrap break-words">{msg.content}</p>
                      )}
                      <p className={`text-xs mt-1 ${msg.sender_type === "visitor" ? "text-blue-200" : "text-slate-400"}`}>
                        {new Date(msg.created_at).toLocaleTimeString()}
                      </p>
                    </div>

                    {/* 显示推理追踪 (仅 AI 回复) */}
                    {msg.sender_type === "assistant" && (msg.reasoning_trace || reasoningTraces[msg.id]) && (
                      <div className="mt-2 max-w-[88%] sm:max-w-[70%]">
                        <ExecutionTrace trace={msg.reasoning_trace ?? reasoningTraces[msg.id]} />
                      </div>
                    )}
                  </div>
                  ))}
                </>
              )}
            </div>

            {/* 回复输入框 */}
            <div className="border-t border-slate-200 p-4 space-y-2">
              {error && (
                <div className="text-sm text-red-600 bg-red-50 px-3 py-2 rounded">{error}</div>
              )}
              <div className="flex gap-2">
                <textarea
                  value={replyContent}
                  onChange={(e) => setReplyContent(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" && !e.shiftKey) {
                      e.preventDefault()
                      sendReply()
                    }
                  }}
                  placeholder={t("admin.replyPlaceholder")}
                  className="flex-1 min-h-[60px] px-3 py-2 border border-slate-200 rounded-md text-sm resize-none focus:outline-none focus:ring-2 focus:ring-blue-500"
                  disabled={sending}
                />
                <Button
                  onClick={sendReply}
                  disabled={!replyContent.trim() || sending}
                  className="self-end"
                  aria-label="发送回复"
                >
                  <Send className="h-4 w-4" />
                </Button>
              </div>
            </div>
          </>
        )}
      </div>
    </div>
  )
}
