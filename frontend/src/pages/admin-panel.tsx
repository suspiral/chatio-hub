import type { ReactNode } from "react"
import { useEffect, useState } from "react"
import { Activity, FileText, KeyRound, ListChecks, RefreshCw, Save } from "lucide-react"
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
    <div className="space-y-5">
      <section className="rounded-xl border border-zinc-200 bg-white shadow-sm">
        <div className="flex flex-col gap-4 px-5 py-4 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex items-center gap-3">
            <div className="flex h-9 w-9 items-center justify-center rounded-lg border border-zinc-200 bg-zinc-50 text-zinc-500">
              <KeyRound className="h-4 w-4" />
            </div>
            <div>
              <h3 className="text-sm font-semibold text-zinc-950">Admin access</h3>
              <p className="text-xs text-zinc-500">Local control plane for channels, knowledge, and AI routing.</p>
            </div>
          </div>
          <div className="flex flex-col gap-2 sm:flex-row lg:w-[520px]">
            <Input value={token} onChange={(e) => setToken(e.target.value)} placeholder="Admin Token" className="h-9 bg-zinc-50" />
            <Button onClick={() => void refreshAll(token)} disabled={loading} className="h-9 sm:w-28">
              <RefreshCw className="h-4 w-4" />
              {loading ? "Loading" : "Refresh"}
            </Button>
          </div>
        </div>
        {error && <div className="border-t border-red-100 bg-red-50 px-5 py-3 text-sm text-red-700">{error}</div>}
      </section>

      <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_420px]">
        <section className="rounded-xl border border-zinc-200 bg-white shadow-sm">
          <PanelHeader icon={<FileText className="h-4 w-4" />} title="FAQ knowledge" meta={`${faqs.length} entries`} />

          <div>
            <div className="border-b border-zinc-200 bg-zinc-50 p-4">
              <div className="grid gap-3 lg:grid-cols-2">
                <Input placeholder="Question" value={newQuestion} onChange={(e) => setNewQuestion(e.target.value)} className="bg-white" />
                <Input
                  placeholder="Keywords, comma separated"
                  value={newKeywords}
                  onChange={(e) => setNewKeywords(e.target.value)}
                  className="bg-white"
                />
                <textarea
                  className="min-h-24 w-full rounded-md border border-input bg-white px-3 py-2 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring lg:col-span-2"
                  placeholder="Answer"
                  value={newAnswer}
                  onChange={(e) => setNewAnswer(e.target.value)}
                />
              </div>
              <div className="mt-3 flex justify-end">
                <Button onClick={createFAQ} disabled={loading}>
                  <Save className="h-4 w-4" />
                  Save FAQ
                </Button>
              </div>
            </div>

            <div className="max-h-[380px] overflow-auto">
              {faqs.length === 0 ? (
                <EmptyState text="No FAQ entries yet." />
              ) : (
                faqs.map((faq) => (
                  <article key={faq.id} className="border-b border-zinc-100 px-5 py-4 last:border-b-0">
                    <div className="flex items-start justify-between gap-3">
                      <div>
                        <h4 className="text-sm font-medium text-zinc-950">{faq.question}</h4>
                        <p className="mt-1 text-sm leading-6 text-zinc-600">{faq.answer}</p>
                        <p className="mt-2 text-xs text-zinc-400">{faq.keywords.join(", ") || "No keywords"}</p>
                      </div>
                      <Badge
                        variant="secondary"
                        className="shrink-0 border border-zinc-200 bg-zinc-50 text-zinc-700"
                      >
                        {faq.enabled ? "Enabled" : "Off"}
                      </Badge>
                    </div>
                  </article>
                ))
              )}
            </div>
          </div>
        </section>

        <aside className="space-y-5">
          <section className="rounded-xl border border-zinc-200 bg-white shadow-sm">
            <PanelHeader icon={<ListChecks className="h-4 w-4" />} title="Conversations" meta={`${conversations.length} total`} />
            <div className="max-h-[300px] overflow-auto">
              {conversations.length === 0 ? (
                <EmptyState text="No conversations yet." />
              ) : (
                conversations.map((conv) => (
                  <article key={conv.id} className="border-b border-zinc-100 px-5 py-3 last:border-b-0">
                    <div className="flex items-start justify-between gap-3">
                      <div className="min-w-0">
                        <p className="truncate text-sm font-medium text-zinc-950">{conv.title || conv.id}</p>
                        <p className="mt-1 line-clamp-1 text-xs text-zinc-500">{conv.last_message || "No message"}</p>
                      </div>
                      <Badge variant="secondary" className="shrink-0 border border-zinc-200 bg-zinc-50 text-zinc-700">
                        {conv.status}
                      </Badge>
                    </div>
                  </article>
                ))
              )}
            </div>
          </section>

          <section className="rounded-xl border border-zinc-200 bg-white shadow-sm">
            <PanelHeader icon={<Activity className="h-4 w-4" />} title="AI routing logs" meta={`${logs.length} latest`} />
            <div className="max-h-[340px] overflow-auto">
              {logs.length === 0 ? (
                <EmptyState text="No AI logs yet." />
              ) : (
                logs.map((log) => (
                  <article key={log.id} className="border-b border-zinc-100 px-5 py-3 last:border-b-0">
                    <div className="flex items-start justify-between gap-3">
                      <div>
                        <p className="text-sm font-medium text-zinc-950">
                          {log.provider} / {log.model}
                        </p>
                        <p className="mt-1 text-xs text-zinc-500">
                          {log.latency_ms}ms · in {log.input_tokens} / out {log.output_tokens}
                        </p>
                        {log.error_message && <p className="mt-1 text-xs text-red-600">{log.error_message}</p>}
                      </div>
                      <Badge variant={log.status === "success" ? "default" : "destructive"} className="shrink-0">
                        {log.status}
                      </Badge>
                    </div>
                  </article>
                ))
              )}
            </div>
          </section>
        </aside>
      </div>
    </div>
  )
}

function PanelHeader({ icon, title, meta }: { icon: ReactNode; title: string; meta: string }) {
  return (
    <div className="flex items-center justify-between gap-3 border-b border-zinc-200 px-5 py-4">
      <div className="flex items-center gap-2">
        <span className="text-zinc-500">{icon}</span>
        <h3 className="text-sm font-semibold text-zinc-950">{title}</h3>
      </div>
      <span className="text-xs text-zinc-500">{meta}</span>
    </div>
  )
}

function EmptyState({ text }: { text: string }) {
  return <div className="px-5 py-10 text-center text-sm text-zinc-500">{text}</div>
}

function parseKeywords(value: string) {
  return value
    .split(/[,，]/)
    .map((item) => item.trim())
    .filter(Boolean)
}
