import { useEffect, useState } from "react"
import { Plus, Save, Trash2, Zap } from "lucide-react"
import { api, AIProviderSettings } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

const PROVIDER_TYPES = [
  { value: "mock", label: "Mock Provider", description: "Local test provider" },
  { value: "openai_compatible", label: "OpenAI Compatible", description: "OpenAI, DeepSeek, Ollama, etc." },
  { value: "anthropic", label: "Claude (Anthropic)", description: "Anthropic Claude API" },
  { value: "gemini", label: "Google Gemini", description: "Google Gemini API" },
]

export function AIProviders() {
  const { t } = useTranslation()
  const [providers, setProviders] = useState<AIProviderSettings[]>([])
  const [editing, setEditing] = useState<string | null>(null)
  const [form, setForm] = useState<Partial<AIProviderSettings>>({})
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string>("")

  useEffect(() => {
    loadProviders()
  }, [])

  async function loadProviders() {
    try {
      const result = await api.getAIProviderSettings(ADMIN_TOKEN())
      setProviders(result)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    }
  }

  async function saveProvider() {
    setError("")
    if (!form.name?.trim()) {
      setError(t("admin.providerName") + " is required")
      return
    }
    if (!form.provider_type) {
      setError(t("admin.providerType") + " is required")
      return
    }
    if (!form.model?.trim()) {
      setError(t("admin.model") + " is required")
      return
    }

    setLoading(true)
    try {
      await api.updateAIProviderSettings(ADMIN_TOKEN(), form)
      setEditing(null)
      setForm({})
      setError("")
      await loadProviders()
    } catch (error: any) {
      setError(error?.message || t("errors.saveFailed"))
      console.error(t("errors.saveFailed"), error)
    } finally {
      setLoading(false)
    }
  }

  async function deleteProvider(id: string) {
    if (!confirm(t("admin.cancel") + "?")) return
    setLoading(true)
    try {
      await api.deleteAIProviderSettings(ADMIN_TOKEN(), id)
      await loadProviders()
    } catch (error) {
      console.error(t("errors.saveFailed"), error)
    } finally {
      setLoading(false)
    }
  }

  async function setDefault(id: string) {
    setLoading(true)
    try {
      await api.updateAIProviderSettings(ADMIN_TOKEN(), { id, is_default: true })
      await loadProviders()
    } catch (error) {
      console.error(t("errors.saveFailed"), error)
    } finally {
      setLoading(false)
    }
  }

  function startEdit(provider?: AIProviderSettings) {
    setError("")
    if (provider) {
      setForm(provider)
      setEditing(provider.id)
    } else {
      setForm({ enabled: false, timeout_seconds: 30 })
      setEditing("new")
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-xl font-semibold text-slate-950">{t("admin.aiProviderTitle")}</h2>
          <p className="mt-1 text-sm text-slate-600">{t("admin.aiProviderSubtitle")}</p>
        </div>
        <Button onClick={() => startEdit()}>
          <Plus className="h-4 w-4" />
          {t("admin.addProvider")}
        </Button>
      </div>

      {editing && (
        <div className="rounded-lg border border-slate-200 bg-white p-5">
          <h3 className="font-semibold text-slate-950 mb-4">{editing === "new" ? t("admin.addProvider") : t("admin.aiProviderTitle")}</h3>

          {error && (
            <div className="mb-4 rounded-md bg-red-50 border border-red-200 p-3 text-sm text-red-800">
              {error}
            </div>
          )}

          <div className="grid gap-4 md:grid-cols-2">
            <Input placeholder={t("admin.providerName")} value={form.name || ""} onChange={(e) => setForm({ ...form, name: e.target.value })} />

            <div>
              <select
                value={form.provider_type || ""}
                onChange={(e) => setForm({ ...form, provider_type: e.target.value })}
                className="w-full rounded-md border border-slate-200 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-slate-950"
              >
                <option value="">{t("admin.providerType")}</option>
                {PROVIDER_TYPES.map((type) => (
                  <option key={type.value} value={type.value}>
                    {type.label}
                  </option>
                ))}
              </select>
            </div>

            <Input placeholder={t("admin.baseURL")} value={form.base_url || ""} onChange={(e) => setForm({ ...form, base_url: e.target.value })} className="md:col-span-2" />
            <Input placeholder={t("admin.model")} value={form.model || ""} onChange={(e) => setForm({ ...form, model: e.target.value })} />
            <Input type="number" placeholder={t("admin.timeoutSeconds")} value={form.timeout_seconds || 30} onChange={(e) => setForm({ ...form, timeout_seconds: Number(e.target.value) })} />
            <Input type="password" placeholder={t("admin.apiKeyPlaceholder")} onChange={(e) => setForm({ ...form, api_key: e.target.value } as any)} className="md:col-span-2" />
            <div className="flex items-center gap-2">
              <input type="checkbox" checked={form.enabled || false} onChange={(e) => setForm({ ...form, enabled: e.target.checked })} className="h-4 w-4" />
              <label className="text-sm text-slate-700">{t("admin.providerEnabled")}</label>
            </div>
          </div>
          <div className="mt-4 flex gap-2">
            <Button onClick={saveProvider} disabled={loading}>
              <Save className="h-4 w-4" />
              {t("common.save")}
            </Button>
            <Button variant="outline" onClick={() => { setEditing(null); setForm({}); setError("") }}>{t("admin.cancel")}</Button>
          </div>
        </div>
      )}

      <div className="space-y-3">
        {providers.length === 0 ? (
          <div className="rounded-lg border border-dashed border-slate-200 bg-slate-50 p-8 text-center">
            <Zap className="mx-auto h-12 w-12 text-slate-300" />
            <p className="mt-3 text-sm text-slate-600">{t("admin.noLogs")}</p>
          </div>
        ) : (
          providers.map((provider) => (
            <div key={provider.id} className="rounded-lg border border-slate-200 bg-white p-4">
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <p className="font-medium text-slate-950">{provider.name}</p>
                    <Badge variant={provider.enabled ? "default" : "secondary"}>{provider.enabled ? t("common.enabled") : t("common.off")}</Badge>
                    {provider.is_default && <Badge variant="outline" className="bg-yellow-50 text-yellow-700 border-yellow-200">Default</Badge>}
                    <Badge variant="outline">{provider.provider_type}</Badge>
                  </div>
                  <div className="mt-2 grid grid-cols-2 gap-3 text-sm text-slate-600">
                    <div><span className="text-slate-500">{t("admin.model")}:</span> {provider.model}</div>
                    <div><span className="text-slate-500">{t("admin.timeoutSeconds")}:</span> {provider.timeout_seconds}s</div>
                    <div className="col-span-2"><span className="text-slate-500">URL:</span> {provider.base_url}</div>
                  </div>
                </div>
                <div className="flex gap-2">
                  {!provider.is_default && (
                    <Button variant="outline" size="sm" onClick={() => setDefault(provider.id)}>Set Default</Button>
                  )}
                  <Button variant="outline" size="sm" onClick={() => startEdit(provider)}>Edit</Button>
                  <Button variant="outline" size="sm" onClick={() => deleteProvider(provider.id)}>
                    <Trash2 className="h-4 w-4" />
                  </Button>
                </div>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  )
}
