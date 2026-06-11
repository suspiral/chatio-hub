import { useEffect, useMemo, useRef, useState } from "react"
import { Conversation, FAQ, Message, api } from "@/api"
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
      setError(err instanceof Error ? err.message : "发送失败")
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
    <div className="grid gap-4 md:grid-cols-[1.2fr_0.8fr]">
      <div className="rounded-lg border bg-white p-6 shadow-sm">
        <h2 className="mb-1 text-lg font-semibold text-gray-900">Widget Demo</h2>
        <p className="mb-4 text-sm text-gray-600">当前先用轮询展示 AI 回复，后续可替换成 WebSocket/SSE。</p>

        <div className="mb-4 h-[420px] overflow-auto rounded-lg border bg-gray-50 p-4">
          {messages.length === 0 ? (
            <div className="flex h-full items-center justify-center text-sm text-gray-500">
              创建会话后发送一条消息试试。
            </div>
          ) : (
            <>
              {messages.map((message) => (
                <div
                  key={message.id}
                  className={`mb-3 max-w-[75%] ${message.sender_type === "visitor" ? "ml-auto" : "mr-auto"}`}
                >
                  <span className="mb-1 block text-xs text-gray-500">{message.sender_type}</span>
                  <div
                    className={`rounded-lg p-3 ${
                      message.sender_type === "visitor"
                        ? "rounded-br-sm bg-blue-500 text-white"
                        : "rounded-bl-sm border border-gray-200 bg-white"
                    }`}
                  >
                    <p className="text-sm leading-relaxed">{message.content}</p>
                  </div>
                </div>
              ))}
              <div ref={chatEndRef} />
            </>
          )}
        </div>

        {error && <p className="mb-3 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>}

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
            placeholder="输入用户问题"
            className="flex-1"
          />
          <Button onClick={sendMessage} disabled={sending} className="px-6">
            {sending ? "发送中..." : "发送"}
          </Button>
        </div>
      </div>

      <FAQSidebar onPickQuestion={setContent} />
    </div>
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
    <div className="rounded-lg border bg-white p-6 shadow-sm">
      <div className="mb-4 flex items-start justify-between gap-3">
        <div>
          <h2 className="text-lg font-semibold text-gray-900">FAQ 预览</h2>
          <p className="mt-1 text-sm text-gray-600">来自 Admin FAQ，可点击问题填入输入框。</p>
        </div>
        <Button variant="outline" size="sm" onClick={() => void loadFAQs()} disabled={loading}>
          刷新
        </Button>
      </div>

      {error && <p className="mb-3 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>}

      <div className="max-h-[500px] space-y-3 overflow-auto">
        {loading && faqs.length === 0 ? (
          <div className="rounded-lg border border-dashed border-gray-200 p-4 text-sm text-gray-500">加载中...</div>
        ) : faqs.length === 0 ? (
          <div className="rounded-lg border border-dashed border-gray-200 p-4 text-sm text-gray-500">
            暂无 FAQ。可以先到 Admin 添加一条，再回来测试匹配效果。
          </div>
        ) : (
          faqs.map((faq) => (
            <button
              key={faq.id}
              type="button"
              className="block w-full rounded-lg border border-gray-200 bg-white p-3 text-left transition-colors hover:border-blue-500 hover:bg-blue-50"
              onClick={() => onPickQuestion(faq.question)}
            >
              <p className="mb-1 text-sm font-medium">{faq.question}</p>
              <p className="text-xs leading-relaxed text-gray-600">{faq.answer}</p>
              <p className="mt-2 text-xs text-gray-400">{faq.keywords.join(", ") || "无关键词"}</p>
            </button>
          ))
        )}
      </div>
    </div>
  )
}
