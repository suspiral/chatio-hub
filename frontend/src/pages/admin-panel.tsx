import { useEffect, useState } from "react"
import { APILog, Conversation, FAQ, api } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"

const ADMIN_TOKEN_STORAGE_KEY = "chatio_admin_token"
const DEFAULT_ADMIN_TOKEN = "dev-admin-token"

export function AdminPanel() {
  const [token, setToken] = useState(() => localStorage.getItem(ADMIN_TOKEN_STORAGE_KEY) || DEFAULT_ADMIN_TOKEN)
  const [faqs, setFaqs] = useState<FAQ[]>([])
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [logs, setLogs] = useState<APILog[]>([])
  const [newQuestion, setNewQuestion] = useState("")
  const [newAnswer, setNewAnswer] = useState("")
  const [newKeywords, setNewKeywords] = useState("")
  const [error, setError] = useState("")
  const [loading, setLoading] = useState(false)

  async function refreshAll(nextToken = token) {
    const trimmedToken = nextToken.trim()
    if (!trimmedToken) {
      setError("Admin Token 不能为空")
      return
    }

    setLoading(true)
    setError("")
    localStorage.setItem(ADMIN_TOKEN_STORAGE_KEY, trimmedToken)
    try {
      const [faqResult, conversationResult, logResult] = await Promise.all([
        api.listFAQs(trimmedToken),
        api.listConversations(trimmedToken),
        api.listAPILogs(trimmedToken),
      ])
      setFaqs(faqResult.items)
      setConversations(conversationResult.items)
      setLogs(logResult.items)
    } catch (err) {
      setError(err instanceof Error ? err.message : "加载管理数据失败")
    } finally {
      setLoading(false)
    }
  }

  async function createFAQ() {
    const question = newQuestion.trim()
    const answer = newAnswer.trim()
    if (!question || !answer) {
      setError("问题和答案都不能为空")
      return
    }

    setLoading(true)
    setError("")
    try {
      await api.createFAQ(token.trim(), {
        question,
        answer,
        keywords: parseKeywords(newKeywords),
        enabled: true,
        priority: 0,
      })
      setNewQuestion("")
      setNewAnswer("")
      setNewKeywords("")
      await refreshAll()
    } catch (err) {
      setError(err instanceof Error ? err.message : "保存 FAQ 失败")
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void refreshAll()
  }, [])

  return (
    <div className="space-y-6">
      <div className="rounded-lg border bg-white p-6 shadow-sm">
        <h2 className="mb-1 text-lg font-semibold text-gray-900">Admin Token</h2>
        <p className="mb-4 text-sm text-gray-600">本地默认使用 dev-admin-token，可按环境变量调整。</p>
        <div className="flex flex-col gap-3 sm:flex-row">
          <Input value={token} onChange={(e) => setToken(e.target.value)} placeholder="Admin Token" />
          <Button onClick={() => void refreshAll(token)} disabled={loading} className="sm:w-28">
            {loading ? "加载中" : "刷新"}
          </Button>
        </div>
        {error && (
          <p className="mt-3 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
        )}
      </div>

      <div className="rounded-lg border bg-white p-6 shadow-sm">
        <h2 className="mb-1 text-lg font-semibold text-gray-900">FAQ 管理</h2>
        <p className="mb-4 text-sm text-gray-600">添加常见问题，AI 会优先从这里匹配答案。</p>

        <div className="mb-4 space-y-3">
          <Input placeholder="问题" value={newQuestion} onChange={(e) => setNewQuestion(e.target.value)} />
          <textarea
            className="min-h-24 w-full rounded-md border border-input bg-transparent px-3 py-2 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
            placeholder="答案"
            value={newAnswer}
            onChange={(e) => setNewAnswer(e.target.value)}
          />
          <Input
            placeholder="关键词，逗号分隔"
            value={newKeywords}
            onChange={(e) => setNewKeywords(e.target.value)}
          />
          <Button onClick={createFAQ} disabled={loading}>
            添加 FAQ
          </Button>
        </div>

        <div className="max-h-[280px] space-y-2 overflow-auto">
          {faqs.length === 0 ? (
            <EmptyState text="暂无 FAQ，添加一条后可用于 AI 回复匹配。" />
          ) : (
            faqs.map((faq) => (
              <div key={faq.id} className="rounded-lg border border-gray-200 p-3">
                <p className="mb-1 text-sm font-medium">{faq.question}</p>
                <p className="text-xs text-gray-600">{faq.answer}</p>
                <p className="mt-2 text-xs text-gray-400">{faq.keywords.join(", ") || "无关键词"}</p>
              </div>
            ))
          )}
        </div>
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        <div className="rounded-lg border bg-white p-6 shadow-sm">
          <h2 className="mb-4 text-lg font-semibold">会话列表</h2>
          <div className="max-h-[320px] space-y-2 overflow-auto">
            {conversations.length === 0 ? (
              <EmptyState text="暂无会话，先在 Widget Demo 发送一条消息。" />
            ) : (
              conversations.map((conv) => (
                <div key={conv.id} className="rounded-lg border border-gray-200 p-3">
                  <p className="mb-1 text-sm font-medium">{conv.title || conv.id}</p>
                  <p className="mb-2 text-xs text-gray-600">{conv.last_message || "暂无消息"}</p>
                  <Badge variant="secondary" className="text-xs">
                    {conv.status}
                  </Badge>
                </div>
              ))
            )}
          </div>
        </div>

        <div className="rounded-lg border bg-white p-6 shadow-sm">
          <h2 className="mb-4 text-lg font-semibold">AI 调用日志</h2>
          <div className="max-h-[320px] space-y-2 overflow-auto">
            {logs.length === 0 ? (
              <EmptyState text="暂无 AI 调用日志，发送消息后 worker 会写入记录。" />
            ) : (
              logs.map((log) => (
                <div key={log.id} className="rounded-lg border border-gray-200 p-3">
                  <p className="mb-1 text-sm font-medium">
                    {log.provider} / {log.model}
                  </p>
                  <p className="text-xs text-gray-600">
                    <Badge variant={log.status === "success" ? "default" : "destructive"} className="mr-2">
                      {log.status}
                    </Badge>
                    {log.latency_ms}ms · in {log.input_tokens} / out {log.output_tokens}
                  </p>
                  {log.error_message && <p className="mt-1 text-xs text-red-600">{log.error_message}</p>}
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </div>
  )
}

function EmptyState({ text }: { text: string }) {
  return <div className="rounded-lg border border-dashed border-gray-200 p-4 text-sm text-gray-500">{text}</div>
}

function parseKeywords(value: string) {
  return value
    .split(/[,，]/)
    .map((item) => item.trim())
    .filter(Boolean)
}
