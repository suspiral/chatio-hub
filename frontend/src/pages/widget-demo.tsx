import { useEffect, useMemo, useRef, useState } from "react"
import { BookOpen, CheckCircle2, Circle, MessageSquare, RefreshCw, Send, Sparkles } from "lucide-react"
import { Conversation, FAQ, Message, api } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"

const ADMIN_TOKEN_STORAGE_KEY = "chatio_admin_token"
const DEFAULT_ADMIN_TOKEN = "dev-admin-token"

export function WidgetDemo() {
  const visitorId = useMemo(() => {
    const key = "chatio_demo_visitor_id"
    const existing = localStorage.getItem(key)
    if (existing) return existing
    const created = `visitor_${crypto.randomUUID()}`
    localStorage.setItem(key, created)
    return created
  }, [])

  const [conversation, setConversation] = useState<Conversation | null>(null)
  const [messages, setMessages] = useState<Message[]>([])
  const [content, setContent] = useState("")
  const [error, setError] = useState("")
  const [sending, setSending] = useState(false)
  const chatEndRef = useRef<HTMLDivElement>(null)

  async function ensureConversation() {
    if (conversation) return conversation
    const created = await api.createConversation(visitorId)
    setConversation(created)
    return created
  }

  async function refreshMessages(conversationId = conversation?.id) {
    if (!conversationId) return
    const result = await api.listWidgetMessages(conversationId)
    setMessages(result.items)
  }

  async function sendMessage() {
    setError("")
    const text = content.trim()
    if (!text || sending) return

    setSending(true)
    let messageAccepted = false
    const tempID = `temp_${Date.now()}`

    try {
      const current = await ensureConversation()
      const optimisticMsg: Message = {
        id: tempID,
        conversation_id: current.id,
        sender_type: "visitor",
        content: text,
        status: "pending",
        created_at: new Date().toISOString(),
      }
      setMessages((prev) => [...prev, optimisticMsg])
      setContent("")

      await api.sendWidgetMessage(current.id, visitorId, text)
      messageAccepted = true
      await refreshMessages(current.id)
    } catch (err) {
      if (!messageAccepted) {
        setMessages((prev) => prev.filter((message) => message.id !== tempID))
        setContent(text)
      }
      setError(err instanceof Error ? err.message : "Failed to send message.")
    } finally {
      setSending(false)
    }
  }

  useEffect(() => {
    chatEndRef.current?.scrollIntoView({ behavior: "smooth" })
  }, [messages])

  useEffect(() => {
    const timer = window.setInterval(() => {
      void refreshMessages()
    }, 2000)
    return () => window.clearInterval(timer)
  }, [conversation?.id])

  return (
    <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_380px]">
      <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
        <div className="flex flex-col gap-3 border-b border-slate-200 px-5 py-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <div className="flex items-center gap-2">
              <h3 className="text-sm font-semibold text-slate-950">Widget sandbox</h3>
              <Badge variant="secondary" className="border border-slate-200 bg-slate-50 text-slate-600">
                Polling
              </Badge>
            </div>
            <p className="mt-1 text-xs text-slate-500">
              {conversation ? `Conversation ${conversation.id.slice(0, 8)}` : "No active conversation"}
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={() => void refreshMessages()} disabled={!conversation}>
            <RefreshCw className="h-4 w-4" />
            Refresh
          </Button>
        </div>

        <div className="h-[500px] overflow-auto bg-[#fafafa] px-5 py-5">
          {messages.length === 0 ? (
            <div className="flex h-full items-center justify-center">
              <div className="max-w-sm text-center">
                <div className="mx-auto mb-3 flex h-10 w-10 items-center justify-center rounded-full border border-slate-200 bg-white text-slate-500">
                  <MessageSquare className="h-5 w-5" />
                </div>
                <p className="text-sm font-medium text-slate-800">No messages yet.</p>
                <p className="mt-1 text-sm leading-6 text-slate-500">Send a message to start the conversation.</p>
              </div>
            </div>
          ) : (
            <div className="space-y-4">
              {messages.map((message) => (
                <MessageBubble key={message.id} message={message} />
              ))}
              <div ref={chatEndRef} />
            </div>
          )}
        </div>

        {error && (
          <div className="border-t border-red-100 bg-red-50 px-5 py-3 text-sm text-red-700">{error}</div>
        )}

        <div className="border-t border-slate-200 bg-white p-4">
          <div className="flex gap-2">
            <Input
              value={content}
              onChange={(e) => setContent(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault()
                  void sendMessage()
                }
              }}
              placeholder="Ask about private deployment..."
              className="h-10 flex-1 border-slate-200 bg-slate-50"
            />
            <Button onClick={sendMessage} disabled={sending} className="h-10 px-4">
              <Send className="h-4 w-4" />
              {sending ? "Sending" : "Send"}
            </Button>
          </div>
        </div>
      </section>

      <aside className="space-y-5">
        <PipelinePanel active={Boolean(conversation)} messageCount={messages.length} />
        <FAQSidebar onPickQuestion={setContent} />
      </aside>
    </div>
  )
}

function MessageBubble({ message }: { message: Message }) {
  const isVisitor = message.sender_type === "visitor"

  return (
    <div className={`flex ${isVisitor ? "justify-end" : "justify-start"}`}>
      <div className={`max-w-[76%] ${isVisitor ? "text-right" : "text-left"}`}>
        <div className="mb-1 text-[11px] font-medium uppercase tracking-wide text-slate-400">{message.sender_type}</div>
        <div
          className={`rounded-2xl px-3.5 py-2.5 text-sm leading-6 shadow-sm ${
            isVisitor
              ? "rounded-br-md bg-slate-950 text-white"
              : "rounded-bl-md border border-slate-200 bg-white text-slate-800"
          }`}
        >
          {message.content}
        </div>
      </div>
    </div>
  )
}

function PipelinePanel({ active, messageCount }: { active: boolean; messageCount: number }) {
  const steps = [
    { label: "HTTP message", done: messageCount > 0 },
    { label: "Redis stream", done: messageCount > 0 },
    { label: "Worker reply", done: messageCount > 1 },
    { label: "AI log", done: messageCount > 1 },
  ]

  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="text-sm font-semibold text-slate-950">Reply pipeline</h3>
          <p className="mt-1 text-xs leading-5 text-slate-500">{active ? "Conversation active." : "Waiting for first message."}</p>
        </div>
        <Sparkles className="h-4 w-4 text-slate-400" />
      </div>

      <div className="mt-4 divide-y divide-slate-100">
        {steps.map((step) => (
          <div key={step.label} className="flex items-center justify-between py-2.5 text-sm">
            <span className="text-slate-600">{step.label}</span>
            {step.done ? <CheckCircle2 className="h-4 w-4 text-emerald-500" /> : <Circle className="h-4 w-4 text-slate-300" />}
          </div>
        ))}
      </div>
    </section>
  )
}

function FAQSidebar({ onPickQuestion }: { onPickQuestion: (question: string) => void }) {
  const [faqs, setFaqs] = useState<FAQ[]>([])
  const [error, setError] = useState("")
  const [loading, setLoading] = useState(false)

  async function loadFAQs() {
    setLoading(true)
    setError("")
    try {
      const token = localStorage.getItem(ADMIN_TOKEN_STORAGE_KEY) || DEFAULT_ADMIN_TOKEN
      const result = await api.listFAQs(token)
      setFaqs(result.items)
    } catch (err) {
      setError(err instanceof Error ? err.message : "加载 FAQ 失败")
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void loadFAQs()
  }, [])

  return (
    <section className="rounded-xl border border-slate-200 bg-white shadow-sm">
      <div className="flex items-start justify-between gap-3 border-b border-slate-200 px-5 py-4">
        <div>
          <div className="flex items-center gap-2">
            <BookOpen className="h-4 w-4 text-slate-500" />
            <h3 className="text-sm font-semibold text-slate-950">FAQ knowledge</h3>
          </div>
          <p className="mt-1 text-xs text-slate-500">{faqs.length} active entries</p>
        </div>
        <Button variant="outline" size="sm" onClick={() => void loadFAQs()} disabled={loading}>
          <RefreshCw className="h-4 w-4" />
        </Button>
      </div>

      {error && <div className="border-b border-red-100 bg-red-50 px-5 py-3 text-sm text-red-700">{error}</div>}

      <div className="max-h-[360px] overflow-auto">
        {loading && faqs.length === 0 ? (
          <EmptyRow text="Loading knowledge..." />
        ) : faqs.length === 0 ? (
          <EmptyRow text="No FAQ entries yet." />
        ) : (
          faqs.map((faq) => (
            <button
              key={faq.id}
              type="button"
              className="block w-full border-b border-slate-100 px-5 py-3 text-left transition-colors last:border-b-0 hover:bg-slate-50"
              onClick={() => onPickQuestion(faq.question)}
            >
              <p className="line-clamp-1 text-sm font-medium text-slate-900">{faq.question}</p>
              <p className="mt-1 line-clamp-2 text-xs leading-5 text-slate-500">{faq.answer}</p>
              <p className="mt-2 text-[11px] text-slate-400">{faq.keywords.join(", ") || "No keywords"}</p>
            </button>
          ))
        )}
      </div>
    </section>
  )
}

function EmptyRow({ text }: { text: string }) {
  return <div className="px-5 py-8 text-center text-sm text-slate-500">{text}</div>
}
