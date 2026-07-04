import { useEffect, useMemo, useRef, useState } from "react"
import { BookOpen, CheckCircle2, Circle, MessageSquare, RefreshCw, Send, Sparkles } from "lucide-react"
import { API_BASE, Conversation, FAQ, Message, api } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useConversationSocket } from "@/hooks/useConversationSocket"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN_STORAGE_KEY = "chatio_admin_token"
const DEFAULT_ADMIN_TOKEN = "dev-admin-token"

export function WidgetDemo() {
  const { t } = useTranslation()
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
      setError(err instanceof Error ? err.message : t("errors.sendFailed"))
    } finally {
      setSending(false)
    }
  }

  useEffect(() => {
    chatEndRef.current?.scrollIntoView({ behavior: "smooth" })
  }, [messages])

  // WebSocket drives live updates: the server pushes a "new message" event and
  // we refetch via HTTP to get the full, authoritative message rows (including
  // id/status so optimistic temp messages get replaced correctly).
  const socketStatus = useConversationSocket({
    conversationId: conversation?.id,
    apiBase: API_BASE,
    auth: { kind: "visitor", visitorId },
    onMessage: () => { void refreshMessages() },
  })

  // Fallback: while the socket is not open (connecting / closed / idle), poll
  // every 2s so messages are never missed. Cleared once the socket is live.
  useEffect(() => {
    if (socketStatus === "open" || !conversation?.id) return
    const timer = window.setInterval(() => {
      void refreshMessages()
    }, 2000)
    return () => window.clearInterval(timer)
  }, [socketStatus, conversation?.id])

  return (
    <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_380px]">
      <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
        <div className="flex flex-col gap-3 border-b border-slate-200 px-5 py-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <div className="flex items-center gap-2">
              <h3 className="text-sm font-semibold text-slate-950">{t("widget.title")}</h3>
              <Badge
                variant="secondary"
                className={
                  socketStatus === "open"
                    ? "border border-emerald-200 bg-emerald-50 text-emerald-700"
                    : socketStatus === "connecting"
                      ? "border border-amber-200 bg-amber-50 text-amber-700"
                      : "border border-slate-200 bg-slate-50 text-slate-600"
                }
              >
                {t(`widget.socket.${socketStatus}`)}
              </Badge>
            </div>
            <p className="mt-1 text-xs text-slate-500">
              {conversation ? `${t("widget.conversation")} ${conversation.id.slice(0, 8)}` : t("widget.noConversation")}
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={() => void refreshMessages()} disabled={!conversation}>
            <RefreshCw className="h-4 w-4" />
            {t("common.refresh")}
          </Button>
        </div>

        <div className="h-[500px] overflow-auto bg-[#fafafa] px-5 py-5">
          {messages.length === 0 ? (
            <div className="flex h-full items-center justify-center">
              <div className="max-w-sm text-center">
                <div className="mx-auto mb-3 flex h-10 w-10 items-center justify-center rounded-full border border-slate-200 bg-white text-slate-500">
                  <MessageSquare className="h-5 w-5" />
                </div>
                <p className="text-sm font-medium text-slate-800">{t("widget.noMessages")}</p>
                <p className="mt-1 text-sm leading-6 text-slate-500">{t("widget.startChat")}</p>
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
              placeholder={t("widget.placeholder")}
              className="h-10 flex-1 border-slate-200 bg-slate-50"
            />
            <Button onClick={sendMessage} disabled={sending} className="h-10 px-4">
              <Send className="h-4 w-4" />
              {sending ? t("widget.sending") : t("common.send")}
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
  const { t } = useTranslation()
  const steps = [
    { label: t("widget.pipelineSteps.httpMessage"), done: messageCount > 0 },
    { label: t("widget.pipelineSteps.redisStream"), done: messageCount > 0 },
    { label: t("widget.pipelineSteps.workerReply"), done: messageCount > 1 },
    { label: t("widget.pipelineSteps.aiLog"), done: messageCount > 1 },
  ]

  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="text-sm font-semibold text-slate-950">{t("widget.pipelineTitle")}</h3>
          <p className="mt-1 text-xs leading-5 text-slate-500">{active ? t("widget.pipelineActive") : t("widget.pipelineWaiting")}</p>
        </div>
        <Sparkles className={`h-5 w-5 ${active ? "text-blue-500" : "text-slate-300"}`} />
      </div>
      <div className="mt-4 space-y-2.5">
        {steps.map((step, index) => (
          <div key={index} className="flex items-center gap-2 text-sm">
            {step.done ? (
              <CheckCircle2 className="h-4 w-4 shrink-0 text-green-600" />
            ) : (
              <Circle className="h-4 w-4 shrink-0 text-slate-300" />
            )}
            <span className={step.done ? "text-slate-800" : "text-slate-400"}>{step.label}</span>
          </div>
        ))}
      </div>
    </section>
  )
}

function FAQSidebar({ onPickQuestion }: { onPickQuestion: (question: string) => void }) {
  const { t } = useTranslation()
  const [faqs, setFaqs] = useState<FAQ[]>([])

  useEffect(() => {
    const token = localStorage.getItem(ADMIN_TOKEN_STORAGE_KEY) || DEFAULT_ADMIN_TOKEN
    void api
      .listFAQs(token)
      .then((result) => setFaqs(result.items.filter((faq) => faq.enabled)))
      .catch(() => setFaqs([]))
  }, [])

  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
      <div className="flex items-center gap-2">
        <BookOpen className="h-4 w-4 text-slate-500" />
        <h3 className="text-sm font-semibold text-slate-950">{t("widget.faqTitle")}</h3>
      </div>
      <p className="mt-1 text-xs text-slate-500">{t("widget.faqSubtitle")}</p>
      <div className="mt-4 space-y-2">
        {faqs.length === 0 ? (
          <p className="rounded-lg border border-dashed border-slate-200 bg-slate-50 px-3 py-4 text-center text-xs text-slate-500">
            {t("widget.faqEmpty")}
          </p>
        ) : (
          faqs.map((faq) => (
            <button
              key={faq.id}
              onClick={() => onPickQuestion(faq.question)}
              className="w-full rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 text-left text-xs text-slate-700 transition-colors hover:border-slate-300 hover:bg-white"
            >
              {faq.question}
            </button>
          ))
        )}
      </div>
    </section>
  )
}
