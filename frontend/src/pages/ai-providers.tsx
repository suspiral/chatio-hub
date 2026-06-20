import { useEffect, useState } from "react"
import { Save, Zap } from "lucide-react"
import { api, AIProviderSettings } from "@/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

const PROVIDER_TYPES = [
  { value: "mock", label: "Mock Provider", description: "测试用，无需 API Key", defaultBaseURL: "" },
  { value: "openai_compatible", label: "OpenAI Compatible", description: "OpenAI, DeepSeek 等 (DeepSeek 需改 URL 为 https://api.deepseek.com)", defaultBaseURL: "https://api.openai.com/v1" },
  { value: "anthropic", label: "Claude (Anthropic)", description: "Claude API", defaultBaseURL: "https://api.anthropic.com" },
  { value: "gemini", label: "Google Gemini", description: "Gemini API", defaultBaseURL: "https://generativelanguage.googleapis.com/v1" },
]

export function AIProviders() {
  const { t } = useTranslation()
  const [provider, setProvider] = useState<AIProviderSettings | null>(null)
  const [form, setForm] = useState<Partial<AIProviderSettings>>({})
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string>("")
  const [testing, setTesting] = useState(false)
  const [testResult, setTestResult] = useState<string>("")

  useEffect(() => {
    loadProvider()
  }, [])

  async function loadProvider() {
    try {
      const result = await api.getAIProviderSettings(ADMIN_TOKEN())
      if (!result || !Array.isArray(result)) {
        setForm({ enabled: true, timeout_seconds: 30 })
        return
      }
      const defaultProvider = result.find((p: any) => p.is_default) || result[0]
      if (defaultProvider) {
        setProvider(defaultProvider)
        setForm(defaultProvider)
      } else {
        setForm({ enabled: true, timeout_seconds: 30 })
      }
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
      setForm({ enabled: true, timeout_seconds: 30 })
    }
  }

  async function saveProvider() {
    setError("")
    if (!form.name?.trim()) {
      setError(t("admin.providerName") + " 必填")
      return
    }
    if (!form.provider_type) {
      setError(t("admin.providerType") + " 必填")
      return
    }
    if (!form.model?.trim()) {
      setError(t("admin.model") + " 必填")
      return
    }
    // 非 mock 且没有旧 key 时，必须提供新 key
    if (form.provider_type !== "mock" && !(provider as any)?.has_api_key && !(form as any).api_key) {
      setError("API Key 必填")
      return
    }
    // 不能禁用唯一的 provider
    if (form.enabled === false && provider) {
      setError("不能禁用唯一的 AI 供应商，至少保持一个启用状态")
      return
    }

    setLoading(true)
    try {
      await api.updateAIProviderSettings(ADMIN_TOKEN(), { ...form, is_default: true })
      setError("")
      setTestResult("")
      await loadProvider()
    } catch (error: any) {
      setError(error?.message || t("errors.saveFailed"))
      console.error(t("errors.saveFailed"), error)
    } finally {
      setLoading(false)
    }
  }

  async function testProvider() {
    setError("")
    setTestResult("")
    if (!form.provider_type || !form.model) {
      setError("请先填写供应商类型和模型")
      return
    }
    // 如果需要 API Key 但没有（无旧 key 且未输入新 key）
    if (form.provider_type !== "mock" && !(provider as any)?.has_api_key && !(form as any).api_key) {
      setError("请先填写 API Key")
      return
    }

    setTesting(true)
    try {
      const result = await api.testAIProvider(ADMIN_TOKEN(), {
        id: provider?.id || "",
        provider_type: form.provider_type,
        base_url: form.base_url || "",
        model: form.model || "",
        api_key: (form as any).api_key || "",
      })
      setTestResult(`✓ 测试成功 (${result.latency_ms}ms)\n回复: ${result.response}`)
    } catch (error: any) {
      setError("测试失败：" + (error?.message || "未知错误"))
    } finally {
      setTesting(false)
    }
  }

  const selectedType = PROVIDER_TYPES.find((t) => t.value === form.provider_type)

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">{t("admin.aiProviderTitle")}</h2>
        <p className="mt-1 text-sm text-slate-600">配置客服机器人使用的 AI 模型</p>
      </div>

      <div className="rounded-lg border border-slate-200 bg-white p-5">
        {error && (
          <div className="mb-4 rounded-md bg-red-50 border border-red-200 p-3 text-sm text-red-600">
            {error}
          </div>
        )}

        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">{t("admin.providerName")}</label>
            <Input
              placeholder="例如：主客服 AI"
              value={form.name || ""}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">{t("admin.providerType")}</label>
            <select
              value={form.provider_type || ""}
              onChange={(e) => {
                const newType = e.target.value
                const typeInfo = PROVIDER_TYPES.find((t) => t.value === newType)
                setForm({ ...form, provider_type: newType, base_url: typeInfo?.defaultBaseURL || "" })
              }}
              className="w-full rounded-md border border-slate-200 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-slate-950"
            >
              <option value="">-- 选择供应商 --</option>
              {PROVIDER_TYPES.map((type) => (
                <option key={type.value} value={type.value}>
                  {type.label}
                </option>
              ))}
            </select>
            {selectedType && (
              <p className="mt-1 text-xs text-slate-500">{selectedType.description}</p>
            )}
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">{t("admin.model")}</label>
            <Input
              placeholder="例如：gpt-4.1, claude-sonnet-4-6, gemini-2.5-flash"
              value={form.model || ""}
              onChange={(e) => setForm({ ...form, model: e.target.value })}
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Base URL</label>
            <Input
              placeholder={selectedType?.defaultBaseURL || "留空使用默认地址"}
              value={form.base_url || ""}
              onChange={(e) => setForm({ ...form, base_url: e.target.value })}
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">
              API Key
              {(provider as any)?.has_api_key && (
                <span className="ml-2 text-xs text-green-600">● 已配置</span>
              )}
            </label>
            <Input
              type="password"
              placeholder={(provider as any)?.has_api_key ? "留空保持不变" : "输入 API Key"}
              onChange={(e) => setForm({ ...form, api_key: e.target.value } as any)}
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">{t("admin.timeoutSeconds")}</label>
              <Input
                type="number"
                value={form.timeout_seconds || 30}
                onChange={(e) => setForm({ ...form, timeout_seconds: Number(e.target.value) })}
              />
            </div>
            <div className="flex items-end">
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={form.enabled ?? true}
                  onChange={(e) => setForm({ ...form, enabled: e.target.checked })}
                  className="h-4 w-4 rounded border-slate-300"
                />
                <span className="text-sm text-slate-700">{t("admin.providerEnabled")}</span>
              </label>
            </div>
          </div>
        </div>

        {testResult && (
          <div className="mt-4 rounded-md bg-green-50 border border-green-200 p-3 text-sm text-green-800 whitespace-pre-wrap">
            {testResult}
          </div>
        )}

        <div className="mt-6 flex gap-4">
          <Button onClick={saveProvider} disabled={loading}>
            <Save className="h-4 w-4" />
            {t("common.save")}
          </Button>
          <Button variant="outline" onClick={testProvider} disabled={testing || loading}>
            <Zap className="h-4 w-4" />
            {testing ? "测试中..." : "测试连接"}
          </Button>
          {provider && (
            <div className="flex items-center gap-2 text-sm text-slate-600">
              <Badge variant={provider.enabled ? "default" : "secondary"}>
                {provider.enabled ? "已启用" : "已禁用"}
              </Badge>
              <span className="text-xs">
                最后更新: {new Date(provider.updated_at).toLocaleString("zh-CN")}
              </span>
            </div>
          )}
        </div>
      </div>

      {!provider && (
        <div className="flex items-start gap-4 rounded-lg border border-slate-200 bg-slate-50 p-6">
          <div className="rounded-lg bg-white p-3 shadow-sm">
            <Zap className="h-6 w-6 text-slate-400" />
          </div>
          <div>
            <p className="text-sm font-medium text-slate-900">尚未配置 AI 供应商</p>
            <p className="mt-1 text-sm text-slate-600">请先在上方表单中配置至少一个 AI 供应商</p>
          </div>
        </div>
      )}
    </div>
  )
}
