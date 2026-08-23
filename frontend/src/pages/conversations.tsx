import { useEffect, useState } from "react"
import { MessageSquare, Search, Send } from "lucide-react"
import { API_BASE, api, Conversation } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { useConversationSSE } from "@/hooks/useConversationSSE"
import { useTranslation } from "@/i18n"
import { ReasoningTrace, type Message } from "@/types/reasoning"
import { ExecutionTrace } from "@/components/ExecutionTrace"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

export function Conversations() {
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

  // Cache reasoning traces from SSE pushes (keyed by message_id)
  const [reasoningTraces, setReasoningTraces] = useState<Record<string, any>>({})

  useEffect(() => {
    loadConversations()
    const interval = setInterval(loadConversations, 5000)
    return () => clearInterval(interval)
  }, [keyword, statusFilter])

  // Live messages via SSE. The admin authenticates with X-Admin-Token header.
  // Both the visitor and the admin subscribe to the same conversation,
  // so a message from either side is pushed to this page instantly.
  const sseStatus = useConversationSSE({
    conversationId: selectedId ?? undefined,
    apiBase: API_BASE,
    auth: { kind: "admin", token: ADMIN_TOKEN() },
    onMessage: (event) => {
      // Cache reasoning trace if present
      if (event?.reasoning_trace && event?.message_id) {
        setReasoningTraces(prev => ({
          ...prev,
          [event.message_id]: event.reasoning_trace
        }))
      }
      // Then refresh messages
      if (selectedId) void loadMessages(selectedId)
    },
  })

  // Load immediately when a conversation is selected.
  useEffect(() => {
    if (selectedId) loadMessages(selectedId)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedId])

  // Fallback: while SSE is not open, poll messages every 3s so nothing
  // is missed during reconnect or if SSE is unreachable.
  useEffect(() => {
    if (sseStatus === "open" || !selectedId) return
    const interval = setInterval(() => loadMessages(selectedId), 3000)
    return () => clearInterval(interval)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sseStatus, selectedId])

  async function loadConversations() {
    setLoading(true)
    try {
      const result = await api.listConversations(ADMIN_TOKEN(), {
        keyword: keyword.trim(),
        status: statusFilter
      })
      setConversations(result.items)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    } finally {
      setLoading(false)
    }
  }

  async function loadMessages(conversationId: string, beforeId = "") {
    if (beforeId) {
      setLoadingOlderMessages(true)
    } else {
      setLoadingMessages(true)
    }
    try {
      const result = await api.listConversationMessages(ADMIN_TOKEN(), conversationId, {
        before_id: beforeId || undefined,
        limit: 50,
      })
      if (beforeId) {
        setMessages((current) => {
          const known = new Set(current.map((message) => message.id))
          return [...result.items.filter((message) => !known.has(message.id)), ...current]
        })
      } else {
        setMessages(result.items)
        setTimeout(() => scrollToBottom(), 100)
      }
      setHasMoreMessages(result.has_more)
      setOlderMessagesCursor(result.next_cursor || "")
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    } finally {
      if (beforeId) {
        setLoadingOlderMessages(false)
      } else {
        setLoadingMessages(false)
      }
    }
  }

  async function sendReply() {
    if (!selectedId || !replyContent.trim() || sending) return
    setSending(true)
    setError("")
    try {
      await api.sendMessage(ADMIN_TOKEN(), selectedId, replyContent.trim())
      setReplyContent("")
      await loadMessages(selectedId)
      await loadConversations()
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
      await api.acceptHandoff(ADMIN_TOKEN(), selectedId)
      await loadConversations()
      await loadMessages(selectedId)
    } catch (error: any) {
      setError(error.message || "接管失败")
    } finally {
      setAccepting(false)
    }
  }

  async function updateStatus(conversationId: string, status: string) {
    try {
      await api.updateConversationStatus(ADMIN_TOKEN(), conversationId, status)
      await loadConversations()
      if (selectedId === conversationId) {
        await loadMessages(conversationId)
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
    <div className="flex h-full gap-6">
      {/* Left: Conversation List */}
      <div className="w-96 space-y-4 overflow-hidden flex flex-col">
        <div>
          <h2 className="text-xl font-semibold text-slate-950">{t("admin.conversationsTitle")}</h2>
          <p className="mt-1 text-sm text-slate-600">{t("admin.conversationsSubtitle")}</p>
        </div>

        <div className="flex gap-2">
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
            🔔 待接管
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
                    <p className="text-xs text-slate-500 mt-0.5">
                      {t("admin.lastMessage")}: {conv.last_message_at ? new Date(conv.last_message_at).toLocaleString() : 'N/A'}
                    </p>
                  </div>
                  <Badge variant={getStatusVariant(conv.status)}>{conv.status}</Badge>
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      {/* Right: Messages */}
      <div className="flex-1 flex flex-col bg-white border border-slate-200 rounded-lg overflow-hidden">
        {!selectedId ? (
          <div className="flex-1 flex items-center justify-center">
            <div className="text-center">
              <MessageSquare className="mx-auto h-16 w-16 text-slate-300" />
              <p className="mt-4 text-sm text-slate-600">{t("admin.selectConversation")}</p>
            </div>
          </div>
        ) : (
          <>
            {/* Header */}
            <div className="border-b border-slate-200 p-4 flex items-center justify-between">
              <div>
                <p className="font-medium text-slate-950">{selectedConv?.visitor_id}</p>
                <p className="text-xs text-slate-500">ID: {selectedConv?.id}</p>
              </div>
              <div className="flex gap-2">
                {selectedConv?.status === "needs_human" && (
                  <Button
                    size="sm"
                    onClick={acceptHandoff}
                    disabled={accepting}
                  >
                    {accepting ? "接管中..." : "✅ 接管对话"}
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

            {/* Messages */}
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
                      className={`max-w-[70%] rounded-lg px-4 py-2 ${
                        msg.sender_type === "visitor"
                          ? "bg-blue-500 text-white"
                          : "bg-white text-slate-950 border border-slate-200"
                      }`}
                    >
                      <p className="text-sm whitespace-pre-wrap break-words">{msg.content}</p>
                      <p className={`text-xs mt-1 ${msg.sender_type === "visitor" ? "text-blue-200" : "text-slate-400"}`}>
                        {new Date(msg.created_at).toLocaleTimeString()}
                      </p>
                    </div>

                    {/* 显示推理追踪 (仅 AI 回复) */}
                    {msg.sender_type === "assistant" && (msg.reasoning_trace || reasoningTraces[msg.id]) && (
                      <div className="max-w-[70%] mt-2">
                        <ExecutionTrace trace={msg.reasoning_trace ?? reasoningTraces[msg.id]} />
                      </div>
                    )}
                  </div>
                  ))}
                </>
              )}
            </div>

            {/* Reply Box */}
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
                <Button onClick={sendReply} disabled={!replyContent.trim() || sending} className="self-end">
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
