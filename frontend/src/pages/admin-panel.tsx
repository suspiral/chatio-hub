import type { ReactNode } from "react"
import { useEffect, useState } from "react"
import { Activity, Bot, FileText, KeyRound, ListChecks, RefreshCw, Save, Settings } from "lucide-react"
import { AIProviderSettings, APILog, Conversation, FAQ, WidgetSettings, api } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN_STORAGE_KEY = "chatio_admin_token"
const DEFAULT_ADMIN_TOKEN = "dev-admin-token"

export function AdminPanel() {
  const { t } = useTranslation()
  const [token, setToken] = useState(() => localStorage.getItem(ADMIN_TOKEN_STORAGE_KEY) || DEFAULT_ADMIN_TOKEN)
  const [faqs, setFaqs] = useState<FAQ[]>([])
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [logs, setLogs] = useState<APILog[]>([])
  const [provider, setProvider] = useState<AIProviderSettings | null>(null)
  const [widgetSettings, setWidgetSettings] = useState<WidgetSettings | null>(null)
  const [newQuestion, setNewQuestion] = useState("")
  const [newAnswer, setNewAnswer] = useState("")
  const [newKeywords, setNewKeywords] = useState("")
  const [error, setError] = useState("")
  const [loading, setLoading] = useState(false)

  async function refreshAll(nextToken = token) {
    const trimmedToken = nextToken.trim()
    if (!trimmedToken) {
      setError(t("errors.tokenRequired"))
      return
    }

    setLoading(true)
    setError("")
    localStorage.setItem(ADMIN_TOKEN_STORAGE_KEY, trimmedToken)
    try {
      const [faqResult, conversationResult, logResult, providerResult, widgetResult] = await Promise.all([
        api.listFAQs(trimmedToken),
        api.listConversations(trimmedToken),
        api.listAPILogs(trimmedToken),
        api.getAIProviderSettings(trimmedToken),
        api.getWidgetSettings(trimmedToken),
      ])
      setFaqs(faqResult.items)
      setConversations(conversationResult.items)
      setLogs(logResult.items)
      setProvider(providerResult)
      setWidgetSettings(widgetResult)
    } catch (err) {
      setError(err instanceof Error ? err.message : t("errors.loadFailed"))
    } finally {
      setLoading(false)
    }
  }

  async function createFAQ() {
    const question = newQuestion.trim()
    const answer = newAnswer.trim()
    if (!question || !answer) {
      setError(t("errors.faqRequired"))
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
      setError(err instanceof Error ? err.message : t("errors.saveFailed"))
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void refreshAll()
  }, [])

  return (
    <div className="space-y-5">
      <section className="rounded-xl border border-slate-200 bg-white shadow-sm">
        <div className="flex flex-col gap-4 px-5 py-4 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex items-center gap-3">
            <div className="flex h-9 w-9 items-center justify-center rounded-lg border border-slate-200 bg-slate-50 text-slate-500">
              <KeyRound className="h-4 w-4" />
            </div>
            <div>
              <h3 className="text-sm font-semibold text-slate-950">{t("admin.accessTitle")}</h3>
              <p className="text-xs text-slate-500">{t("admin.accessSubtitle")}</p>
            </div>
          </div>
          <div className="flex flex-col gap-2 sm:flex-row lg:w-[520px]">
            <Input value={token} onChange={(e) => setToken(e.target.value)} placeholder={t("admin.tokenPlaceholder")} className="h-9 bg-slate-50" />
            <Button onClick={() => void refreshAll(token)} disabled={loading} className="h-9 sm:w-28">
              <RefreshCw className="h-4 w-4" />
              {loading ? t("common.loading") : t("common.refresh")}
            </Button>
          </div>
        </div>
        {error && <div className="border-t border-red-100 bg-red-50 px-5 py-3 text-sm text-red-700">{error}</div>}
      </section>

      <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_420px]">
        <section className="rounded-xl border border-slate-200 bg-white shadow-sm">
          <PanelHeader icon={<FileText className="h-4 w-4" />} title={t("admin.faqTitle")} meta={`${faqs.length} ${t("admin.faqEntries")}`} />

          <div>
            <div className="border-b border-slate-200 bg-slate-50 p-4">
              <div className="grid gap-3 lg:grid-cols-2">
                <Input placeholder={t("admin.questionPlaceholder")} value={newQuestion} onChange={(e) => setNewQuestion(e.target.value)} className="bg-white" />
                <Input
                  placeholder={t("admin.keywordsPlaceholder")}
                  value={newKeywords}
                  onChange={(e) => setNewKeywords(e.target.value)}
                  className="bg-white"
                />
                <textarea
                  className="min-h-24 w-full rounded-md border border-input bg-white px-3 py-2 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring lg:col-span-2"
                  placeholder={t("admin.answerPlaceholder")}
                  value={newAnswer}
                  onChange={(e) => setNewAnswer(e.target.value)}
                />
              </div>
              <div className="mt-3 flex justify-end">
                <Button onClick={createFAQ} disabled={loading}>
                  <Save className="h-4 w-4" />
                  {t("common.save")} FAQ
                </Button>
              </div>
            </div>

            <div className="max-h-[380px] overflow-auto">
              {faqs.length === 0 ? (
                <EmptyState text={t("admin.noFaq")} />
              ) : (
                faqs.map((faq) => (
                  <article key={faq.id} className="border-b border-slate-100 px-5 py-4 last:border-b-0">
                    <div className="flex items-start justify-between gap-3">
                      <div>
                        <h4 className="text-sm font-medium text-slate-950">{faq.question}</h4>
                        <p className="mt-1 text-sm leading-6 text-slate-600">{faq.answer}</p>
                        <p className="mt-2 text-xs text-slate-400">{faq.keywords.join(", ") || t("common.noKeywords")}</p>
                      </div>
                      <Badge variant={faq.enabled ? "default" : "secondary"} className="shrink-0">
                        {faq.enabled ? t("common.enabled") : t("common.off")}
                      </Badge>
                    </div>
                  </article>
                ))
              )}
            </div>
          </div>
        </section>

        <div className="space-y-5">
          <WidgetSettingsPanel settings={widgetSettings} token={token} onUpdate={() => void refreshAll()} loading={loading} />
          <AIProviderPanel provider={provider} token={token} onUpdate={() => void refreshAll()} loading={loading} />

          <section className="rounded-xl border border-slate-200 bg-white shadow-sm">
            <PanelHeader icon={<ListChecks className="h-4 w-4" />} title={t("admin.conversationsTitle")} meta={`${conversations.length}`} />
            <div className="max-h-[420px] overflow-auto">
              {conversations.length === 0 ? (
                <EmptyState text={t("admin.noConversations")} />
              ) : (
                conversations.map((conv) => (
                  <article key={conv.id} className="border-b border-slate-100 px-5 py-4 last:border-b-0">
                    <div className="mb-2 flex items-center justify-between gap-3">
                      <span className="text-xs font-medium text-slate-950">{conv.id.slice(0, 12)}</span>
                      <Badge variant="secondary" className="text-xs">
                        {conv.status}
                      </Badge>
                    </div>
                    <p className="text-sm text-slate-600">{conv.last_message || t("admin.noMessages")}</p>
                  </article>
                ))
              )}
            </div>
          </section>

          <section className="rounded-xl border border-slate-200 bg-white shadow-sm">
            <PanelHeader icon={<Activity className="h-4 w-4" />} title={t("admin.logsTitle")} meta={`${logs.length}`} />
            <div className="max-h-[320px] overflow-auto">
              {logs.length === 0 ? (
                <EmptyState text={t("admin.noLogs")} />
              ) : (
                logs.map((log) => (
                  <article key={log.id} className="border-b border-slate-100 px-5 py-4 last:border-b-0">
                    <div className="mb-2 flex items-center justify-between gap-3">
                      <span className="text-xs font-medium text-slate-700">
                        {log.provider} / {log.model}
                      </span>
                      <Badge variant={log.status === "success" ? "default" : "destructive"} className="text-xs">
                        {log.status}
                      </Badge>
                    </div>
                    <p className="text-xs text-slate-500">
                      {log.latency_ms}ms · in {log.input_tokens} / out {log.output_tokens}
                    </p>
                    {log.error_message && <p className="mt-1 text-xs text-red-600">{log.error_message}</p>}
                  </article>
                ))
              )}
            </div>
          </section>
        </div>
      </div>
    </div>
  )
}

function PanelHeader({ icon, title, meta }: { icon: ReactNode; title: string; meta: string }) {
  return (
    <div className="flex items-center justify-between border-b border-slate-200 px-5 py-4">
      <div className="flex items-center gap-3">
        <div className="flex h-8 w-8 items-center justify-center rounded-lg border border-slate-200 bg-slate-50 text-slate-500">
          {icon}
        </div>
        <h3 className="text-sm font-semibold text-slate-950">{title}</h3>
      </div>
      <span className="text-xs text-slate-500">{meta}</span>
    </div>
  )
}

function EmptyState({ text }: { text: string }) {
  return (
    <div className="px-5 py-8 text-center text-sm text-slate-500">
      {text}
    </div>
  )
}

function WidgetSettingsPanel({ settings, token, onUpdate, loading }: { settings: WidgetSettings | null; token: string; onUpdate: () => void; loading: boolean }) {
  const { t } = useTranslation()
  const [formData, setFormData] = useState({ site_name: "", welcome_message: "", primary_color: "#18181b", position: "bottom-right", launcher_style: "pill", rotating_text: "", language: "zh-CN" })
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (settings) {
      setFormData({ site_name: settings.site_name, welcome_message: settings.welcome_message, primary_color: settings.primary_color, position: settings.position, launcher_style: settings.launcher_style, rotating_text: settings.rotating_text || "", language: settings.language })
    }
  }, [settings])

  async function saveSettings() {
    setSaving(true)
    try {
      await api.updateWidgetSettings(token, { ...formData, allowed_origins: settings?.allowed_origins || [] })
      onUpdate()
    } catch (err) {
      alert(err instanceof Error ? err.message : "Failed to save")
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="rounded-xl border border-slate-200 bg-white shadow-sm">
      <PanelHeader icon={<Settings className="h-4 w-4" />} title="Widget Settings" meta={formData.launcher_style} />
      <div className="p-4 space-y-3">
        <Input placeholder="Site Name" value={formData.site_name} onChange={(e) => setFormData({ ...formData, site_name: e.target.value })} />
        <Input placeholder="Welcome Message" value={formData.welcome_message} onChange={(e) => setFormData({ ...formData, welcome_message: e.target.value })} />
        <div className="flex gap-2 items-center">
          <Input type="color" value={formData.primary_color} onChange={(e) => setFormData({ ...formData, primary_color: e.target.value })} className="w-20 h-10" />
          <Input placeholder="#18181b" value={formData.primary_color} onChange={(e) => setFormData({ ...formData, primary_color: e.target.value })} />
        </div>
        <select value={formData.position} onChange={(e) => setFormData({ ...formData, position: e.target.value })} className="w-full rounded-md border border-slate-200 px-3 py-2 text-sm">
          <option value="bottom-right">Bottom Right</option>
          <option value="bottom-left">Bottom Left</option>
        </select>
        <select value={formData.launcher_style} onChange={(e) => setFormData({ ...formData, launcher_style: e.target.value })} className="w-full rounded-md border border-slate-200 px-3 py-2 text-sm">
          <option value="pill">Pill Button (胶囊按钮)</option>
          <option value="circle-with-text">Wordmark Ring (圆形文字标识)</option>
        </select>
        {formData.launcher_style === "circle-with-text" && (
          <Input placeholder="Ring Text, e.g. CHATIOHUB AI SUPPORT" value={formData.rotating_text} onChange={(e) => setFormData({ ...formData, rotating_text: e.target.value })} />
        )}
        <Button onClick={saveSettings} disabled={saving || loading} className="w-full">
          <Save className="h-4 w-4" />
          Save Widget Settings
        </Button>
      </div>
    </section>
  )
}

function AIProviderPanel({ provider, token, onUpdate, loading }: { provider: AIProviderSettings | null; token: string; onUpdate: () => void; loading: boolean }) {
  const { t } = useTranslation()
  const [formData, setFormData] = useState({ name: "", provider_type: "openai_compatible", base_url: "", api_key: "", model: "", timeout_seconds: 30, enabled: true })
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (provider) {
      setFormData({ name: provider.name, provider_type: provider.provider_type, base_url: provider.base_url, api_key: "", model: provider.model, timeout_seconds: provider.timeout_seconds, enabled: provider.enabled })
    }
  }, [provider])

  async function saveProvider() {
    setSaving(true)
    try {
      await api.updateAIProviderSettings(token, formData.api_key ? formData : { ...formData, api_key: undefined })
      setFormData({ ...formData, api_key: "" })
      onUpdate()
    } catch (err) {
      alert(err instanceof Error ? err.message : "Failed to save")
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="rounded-xl border border-slate-200 bg-white shadow-sm">
      <PanelHeader icon={<Bot className="h-4 w-4" />} title={t("admin.aiProviderTitle")} meta={provider?.enabled ? t("common.enabled") : t("common.off")} />
      <div className="p-4 space-y-3">
        <Input placeholder={t("admin.providerName")} value={formData.name} onChange={(e) => setFormData({ ...formData, name: e.target.value })} />
        <select value={formData.provider_type} onChange={(e) => setFormData({ ...formData, provider_type: e.target.value })} className="w-full rounded-md border border-slate-200 px-3 py-2 text-sm">
          <option value="mock">{t("admin.providerMock")}</option>
          <option value="openai_compatible">{t("admin.providerOpenAI")}</option>
          <option value="anthropic">{t("admin.providerAnthropic")}</option>
          <option value="gemini">{t("admin.providerGemini")}</option>
        </select>
        <Input placeholder={t("admin.baseURL")} value={formData.base_url} onChange={(e) => setFormData({ ...formData, base_url: e.target.value })} />
        <div>
          <Input type="password" placeholder={t("admin.apiKeyPlaceholder")} value={formData.api_key} onChange={(e) => setFormData({ ...formData, api_key: e.target.value })} />
          {provider?.has_api_key && !formData.api_key && (
            <p className="mt-1 text-xs text-green-600">✓ {t("admin.apiKeyConfigured")}</p>
          )}
        </div>
        <Input placeholder={t("admin.model")} value={formData.model} onChange={(e) => setFormData({ ...formData, model: e.target.value })} />
        <Input type="number" placeholder={t("admin.timeoutSeconds")} value={formData.timeout_seconds} onChange={(e) => setFormData({ ...formData, timeout_seconds: Number(e.target.value) })} />
        <label className="flex items-center gap-2 text-sm">
          <input type="checkbox" checked={formData.enabled} onChange={(e) => setFormData({ ...formData, enabled: e.target.checked })} />
          {t("admin.providerEnabled")}
        </label>
        <Button onClick={saveProvider} disabled={saving || loading} className="w-full">
          <Save className="h-4 w-4" />
          {t("admin.saveProvider")}
        </Button>
      </div>
    </section>
  )
}

function parseKeywords(input: string): string[] {
  return input.split(",").map((k) => k.trim()).filter(Boolean)
}
