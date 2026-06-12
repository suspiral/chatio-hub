import { useEffect, useState } from "react"
import { MessageSquare, Search, Send } from "lucide-react"
import { api, Conversation, Message } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

export function Conversations() {
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [keyword, setKeyword] = useState("")
  const [statusFilter, setStatusFilter] = useState("")
  const [loading, setLoading] = useState(true)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [messages, setMessages] = useState<Message[]>([])
  const [loadingMessages, setLoadingMessages] = useState(false)
  const [replyContent, setReplyContent] = useState("")
  const [sending, setSending] = useState(false)
  const [error, setError] = useState("")

  useEffect(() => {
    loadConversations()
    const interval = setInterval(loadConversations, 5000)
    return () => clearInterval(interval)
  }, [keyword, statusFilter])

  useEffect(() => {
    if (selectedId) {
      loadMessages(selectedId)
      const interval = setInterval(() => loadMessages(selectedId), 3000)
      return () => clearInterval(interval)
    }
  }, [selectedId])

  async function loadConversations() {
    setLoading(true)
    try {
      const result = await api.listConversations(ADMIN_TOKEN(), {
        keyword: keyword.trim(),
        status: statusFilter
      })
      setConversations(result.items)
    } catch (error) {
      console.error("Failed to load conversations", error)
    } finally {
      setLoading(false)
    }
  }

  async function loadMessages(conversationId: string) {
    setLoadingMessages(true)
    try {
      const result = await api.listConversationMessages(ADMIN_TOKEN(), conversationId)
      setMessages(result.items)
      setTimeout(() => scrollToBottom(), 100)
    } catch (error) {
      console.error("Failed to load messages", error)
    } finally {
      setLoadingMessages(false)
    }
  }

  async function sendReply() {
    if (!selectedId || !replyContent.trim() || sending) return
    setSending(true)
    setError("")
    try {
      await api.sendAdminMessage(ADMIN_TOKEN(), selectedId, replyContent.trim())
      setReplyContent("")
      await loadMessages(selectedId)
      await loadConversations()
    } catch (error: any) {
      setError(error.message || "Failed to send message")
    } finally {
      setSending(false)
    }
  }

  async function updateStatus(conversationId: string, status: string) {
    try {
      await api.updateConversation(ADMIN_TOKEN(), conversationId, { status })
      await loadConversations()
      if (selectedId === conversationId) {
        await loadMessages(conversationId)
      }
    } catch (error) {
      console.error("Failed to update status", error)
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
          <h2 className="text-xl font-semibold text-slate-950">Conversations</h2>
          <p className="mt-1 text-sm text-slate-600">Manage visitor conversations</p>
        </div>

        <div className="flex gap-2">
          <Button
            size="sm"
            variant={statusFilter === "" ? "default" : "outline"}
            onClick={() => setStatusFilter("")}
          >
            All
          </Button>
          <Button
            size="sm"
            variant={statusFilter === "needs_human" ? "default" : "outline"}
            onClick={() => setStatusFilter("needs_human")}
          >
            Needs Human
          </Button>
          <Button
            size="sm"
            variant={statusFilter === "human_active" ? "default" : "outline"}
            onClick={() => setStatusFilter("human_active")}
          >
            Active
          </Button>
        </div>

        <div className="relative">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
          <Input
            placeholder="Search..."
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && loadConversations()}
            className="pl-9"
          />
        </div>

        <div className="flex-1 overflow-y-auto space-y-2">
          {loading ? (
            <p className="text-center text-sm text-slate-500 py-4">Loading...</p>
          ) : conversations.length === 0 ? (
            <div className="rounded-lg border border-dashed border-slate-200 bg-slate-50 p-6 text-center">
              <MessageSquare className="mx-auto h-10 w-10 text-slate-300" />
              <p className="mt-2 text-sm text-slate-600">No conversations</p>
            </div>
          ) : (
            conversations.map((conv) => (
              <div
                key={conv.id}
                onClick={() => setSelectedId(conv.id)}
                className={`rounded-lg border p-3 cursor-pointer transition-colors ${
                  selectedId === conv.id
                    ? "border-blue-500 bg-blue-50"
                    : "border-slate-200 bg-white hover:border-slate-300"
                }`}
              >
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0 flex-1">
                    <p className="font-medium text-sm text-slate-950 truncate">{conv.title || conv.visitor_id}</p>
                    {conv.last_message && (
                      <p className="mt-1 truncate text-xs text-slate-600">{conv.last_message}</p>
                    )}
                  </div>
                  <Badge variant={getStatusVariant(conv.status)} className="text-xs">
                    {conv.status}
                  </Badge>
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      {/* Right: Message Detail */}
      <div className="flex-1 flex flex-col border border-slate-200 rounded-lg bg-white">
        {!selectedId ? (
          <div className="flex-1 flex items-center justify-center text-slate-400">
            <div className="text-center">
              <MessageSquare className="mx-auto h-12 w-12 mb-3" />
              <p className="text-sm">Select a conversation to view messages</p>
            </div>
          </div>
        ) : (
          <>
            {/* Header */}
            <div className="border-b border-slate-200 p-4">
              <div className="flex items-center justify-between">
                <div>
                  <p className="font-medium text-slate-950">{selectedConv?.title || selectedConv?.visitor_id}</p>
                  <p className="text-xs text-slate-500">Visitor: {selectedConv?.visitor_id}</p>
                </div>
                <div className="flex gap-2">
                  {selectedConv?.status !== "human_active" && (
                    <Button size="sm" onClick={() => updateStatus(selectedId, "human_active")}>
                      Take Over
                    </Button>
                  )}
                  {selectedConv?.status === "human_active" && (
                    <Button size="sm" variant="outline" onClick={() => updateStatus(selectedId, "open")}>
                      Return to AI
                    </Button>
                  )}
                  <Button size="sm" variant="outline" onClick={() => updateStatus(selectedId, "closed")}>
                    Close
                  </Button>
                </div>
              </div>
            </div>

            {/* Messages */}
            <div id="messages-container" className="flex-1 overflow-y-auto p-4 space-y-3">
              {loadingMessages ? (
                <p className="text-center text-sm text-slate-500">Loading messages...</p>
              ) : messages.length === 0 ? (
                <p className="text-center text-sm text-slate-500">No messages</p>
              ) : (
                messages.map((msg) => (
                  <div
                    key={msg.id}
                    className={`flex ${msg.sender_type === "visitor" ? "justify-end" : "justify-start"}`}
                  >
                    <div
                      className={`max-w-lg rounded-lg px-4 py-2 ${
                        msg.sender_type === "visitor"
                          ? "bg-blue-600 text-white"
                          : msg.sender_type === "admin"
                          ? "bg-green-100 text-slate-900"
                          : "bg-slate-100 text-slate-900"
                      }`}
                    >
                      {msg.sender_type === "admin" && (
                        <p className="text-xs font-medium text-green-700 mb-1">Admin</p>
                      )}
                      {msg.sender_type === "assistant" && (
                        <p className="text-xs font-medium text-slate-500 mb-1">AI</p>
                      )}
                      <p className="text-sm whitespace-pre-wrap">{msg.content}</p>
                      <p className={`text-xs mt-1 ${msg.sender_type === "visitor" ? "text-blue-200" : "text-slate-400"}`}>
                        {new Date(msg.created_at).toLocaleTimeString()}
                      </p>
                    </div>
                  </div>
                ))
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
                  placeholder="Type your reply... (Enter to send, Shift+Enter for new line)"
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
