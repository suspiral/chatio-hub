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
  const [loading, setLoading] = useState(true)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [messages, setMessages] = useState<Message[]>([])
  const [loadingMessages, setLoadingMessages] = useState(false)
  const [replyContent, setReplyContent] = useState("")
  const [sending, setSending] = useState(false)

  useEffect(() => {
    loadConversations()
  }, [keyword])

  useEffect(() => {
    if (selectedId) {
      loadMessages(selectedId)
    }
  }, [selectedId])

  async function loadConversations() {
    setLoading(true)
    try {
      const result = await api.listConversations(ADMIN_TOKEN(), { keyword: keyword.trim() })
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
    } catch (error) {
      console.error("Failed to load messages", error)
    } finally {
      setLoadingMessages(false)
    }
  }

  async function sendReply() {
    if (!selectedId || !replyContent.trim() || sending) return
    setSending(true)
    try {
      await api.sendAdminMessage(ADMIN_TOKEN(), selectedId, replyContent.trim())
      setReplyContent("")
      await loadMessages(selectedId)
      await loadConversations()
    } catch (error) {
      console.error("Failed to send message", error)
    } finally {
      setSending(false)
    }
  }

  function getStatusVariant(status: string) {
    if (status === "needs_human") return "destructive"
    if (status === "human_active") return "default"
    return "secondary"
  }

  return (
    <div className="flex h-full gap-6">
      {/* Left: Conversation List */}
      <div className="w-96 space-y-4 overflow-hidden flex flex-col">
        <div>
          <h2 className="text-xl font-semibold text-slate-950">Conversations</h2>
          <p className="mt-1 text-sm text-slate-600">Manage visitor conversations</p>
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
              <p className="mt-2 text-sm text-slate-600">No conversations yet</p>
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
                    <p className="font-medium text-sm text-slate-950">{conv.title || conv.visitor_id}</p>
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
            {/* Messages */}
            <div className="flex-1 overflow-y-auto p-4 space-y-3">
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
                          : msg.sender_type === "assistant"
                          ? "bg-slate-100 text-slate-900"
                          : "bg-slate-50 text-slate-600"
                      }`}
                    >
                      {msg.sender_type === "admin" && (
                        <div className="text-xs font-semibold mb-1 text-green-700">Admin</div>
                      )}
                      <p className="text-sm whitespace-pre-wrap">{msg.content}</p>
                    </div>
                  </div>
                ))
              )}
            </div>

            {/* Reply Input */}
            <div className="border-t border-slate-200 p-4">
              <div className="flex gap-2">
                <Input
                  placeholder="Type your reply..."
                  value={replyContent}
                  onChange={(e) => setReplyContent(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" && !e.shiftKey) {
                      e.preventDefault()
                      sendReply()
                    }
                  }}
                  disabled={sending}
                  className="flex-1"
                />
                <Button onClick={sendReply} disabled={!replyContent.trim() || sending}>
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
