import { useEffect, useState } from "react"
import { Save, Trash2, Zap } from "lucide-react"
import { api } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

export function AIProviders() {
  const { t } = useTranslation()
  const [providers, setProviders] = useState<Array<{
    id: string;
    name: string;
    provider_type: string;
    model: string;
    enabled: boolean;
    is_default: boolean;
  }>>([])
  const [name, setName] = useState("OpenAI GPT-4")
  const [providerType, setProviderType] = useState("openai_compatible")
  const [baseURL, setBaseURL] = useState("")
  const [model, setModel] = useState("gpt-4")
  const [apiKey, setApiKey] = useState("")
  const [timeoutSeconds, setTimeoutSeconds] = useState(30)
  const [enabled, setEnabled] = useState(true)
  const [isDefault, setIsDefault] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string>("")
  const [testing, setTesting] = useState(false)
  const [testResult, setTestResult] = useState<string>("")

  useEffect(() => {
    void loadProviders()
  }, [])

  async function loadProviders() {
    try {
      const result = await api.listAIProviderSettings(ADMIN_TOKEN())
      setProviders(result || [])
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    }
  }

  async function saveProvider() {
    if (!name.trim() || !providerType.trim() || !model.trim()) {
      setError(t("admin.providerNameModelRequired") || "Name, provider type and model are required")
      return
    }
    setLoading(true)
    setError("")
    try {
      await api.updateAIProviderSettings(ADMIN_TOKEN(), {
        name: name.trim(),
        provider_type: providerType,
        base_url: baseURL.trim(),
        model: model.trim(),
        api_key: apiKey.trim(),
        timeout_seconds: timeoutSeconds,
        enabled,
        is_default: isDefault,
      })
      setApiKey("")
      await loadProviders()
    } catch (error: any) {
      setError(error.message || t("errors.saveFailed"))
    } finally {
      setLoading(false)
    }
  }

  async function testProvider() {
    if (!providerType.trim() || !model.trim() || !apiKey.trim()) {
      setError(t("admin.providerModelKeyRequired") || "Provider type, model, and API key are required for testing")
      return
    }
    setTesting(true)
    setError("")
    setTestResult("")
    try {
      const result = await api.testAIProvider(ADMIN_TOKEN(), {
        provider_type: providerType,
        base_url: baseURL.trim(),
        model: model.trim(),
        api_key: apiKey.trim(),
      })
      if (result.success) {
        setTestResult(`✓ ${result.message}${result.test_message ? ` | ${result.test_message}` : ""}`)
      } else {
        setError(result.message || "Test failed")
      }
    } catch (error: any) {
      setError(error.message || "Test failed")
    } finally {
      setTesting(false)
    }
  }

  async function deleteProvider(id: string) {
    if (!confirm("Delete this provider?")) return
    try {
      await api.deleteAIProviderSettings(ADMIN_TOKEN(), id)
      await loadProviders()
    } catch (error: any) {
      setError(error.message || t("errors.deleteFailed"))
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">{t("admin.aiProvidersTitle")}</h2>
        <p className="mt-1 text-sm text-slate-600">{t("admin.aiProvidersSubtitle")}</p>
      </div>

      {/* Add/Edit Provider */}
      <div className="rounded-lg border border-slate-200 bg-white p-5">
        <h3 className="mb-4 text-sm font-medium text-slate-950">{t("admin.addProvider")}</h3>
        <div className="grid gap-4">
          <div className="grid gap-2">
            <label className="text-sm font-medium text-slate-700">{t("admin.providerName")}</label>
            <Input
              placeholder="OpenAI GPT-4"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>

          <div className="grid gap-2">
            <label className="text-sm font-medium text-slate-700">{t("admin.providerType")}</label>
            <select
              className="h-9 rounded-md border border-slate-200 px-3 text-sm focus:border-slate-950 focus:outline-none focus:ring-1 focus:ring-slate-950"
              value={providerType}
              onChange={(e) => setProviderType(e.target.value)}
            >
              <option value="openai_compatible">{t("admin.providerOpenAI")}</option>
              <option value="anthropic">{t("admin.providerAnthropic")}</option>
              <option value="gemini">{t("admin.providerGemini")}</option>
              <option value="mock">{t("admin.providerMock")}</option>
            </select>
          </div>

          <div className="grid gap-2">
            <label className="text-sm font-medium text-slate-700">{t("admin.baseURL")}</label>
            <Input
              placeholder="https://api.openai.com/v1 (optional for standard providers)"
              value={baseURL}
              onChange={(e) => setBaseURL(e.target.value)}
            />
          </div>

          <div className="grid gap-2">
            <label className="text-sm font-medium text-slate-700">{t("admin.model")}</label>
            <Input
              placeholder="gpt-4, claude-3-5-sonnet-20241022, gemini-pro, etc."
              value={model}
              onChange={(e) => setModel(e.target.value)}
            />
          </div>

          <div className="grid gap-2">
            <label className="text-sm font-medium text-slate-700">{t("admin.apiKey")}</label>
            <Input
              type="password"
              placeholder="sk-..."
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
            />
          </div>

          <div className="grid gap-2">
            <label className="text-sm font-medium text-slate-700">{t("admin.timeoutSeconds")}</label>
            <Input
              type="number"
              placeholder="30"
              value={timeoutSeconds}
              onChange={(e) => setTimeoutSeconds(parseInt(e.target.value) || 30)}
            />
          </div>

          <div className="flex items-center gap-2">
            <input
              type="checkbox"
              id="enabled"
              checked={enabled}
              onChange={(e) => setEnabled(e.target.checked)}
              className="h-4 w-4 rounded border-slate-300"
            />
            <label htmlFor="enabled" className="text-sm text-slate-700">
              {t("admin.providerEnabled")}
            </label>
          </div>

          <div className="flex items-center gap-2">
            <input
              type="checkbox"
              id="is-default"
              checked={isDefault}
              onChange={(e) => setIsDefault(e.target.checked)}
              className="h-4 w-4 rounded border-slate-300"
            />
            <label htmlFor="is-default" className="text-sm text-slate-700">
              {t("admin.setAsDefault")}
            </label>
          </div>

          {error && <div className="text-sm text-red-600">{error}</div>}
          {testResult && <div className="text-sm text-green-600">{testResult}</div>}

          <div className="flex gap-2">
            <Button onClick={saveProvider} disabled={loading}>
              <Save className="mr-2 h-4 w-4" />
              {loading ? t("common.saving") : t("common.save")}
            </Button>
            <Button variant="outline" onClick={testProvider} disabled={testing || !apiKey.trim()}>
              <Zap className="mr-2 h-4 w-4" />
              {testing ? t("admin.testing") || "Testing..." : t("admin.testConnection") || "Test Connection"}
            </Button>
          </div>
        </div>
      </div>

      {/* Provider List */}
      <div className="space-y-3">
        <h3 className="text-sm font-medium text-slate-950">{t("admin.configuredProviders")}</h3>

        {providers.length === 0 ? (
          <div className="rounded-lg border border-slate-200 bg-slate-50 p-6 text-center">
            <Zap className="mx-auto h-8 w-8 text-slate-400" />
            <p className="mt-2 text-sm text-slate-600">{t("admin.noProviders")}</p>
          </div>
        ) : (
          <div className="space-y-2">
            {providers.map((p) => (
              <div key={p.id} className="flex items-center justify-between rounded-lg border border-slate-200 bg-white p-4">
                <div className="flex items-center gap-3">
                  <Zap className="h-5 w-5 text-slate-400" />
                  <div>
                    <p className="text-sm font-medium text-slate-950">
                      {p.name}
                    </p>
                    <p className="text-xs text-slate-500">
                      {p.provider_type} / {p.model}
                    </p>
                  </div>
                  {p.enabled && <Badge variant="default">{t("common.enabled")}</Badge>}
                  {p.is_default && <Badge variant="default">{t("admin.default")}</Badge>}
                </div>
                <Button variant="ghost" size="sm" onClick={() => void deleteProvider(p.id)}>
                  <Trash2 className="h-4 w-4 text-red-600" />
                </Button>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
