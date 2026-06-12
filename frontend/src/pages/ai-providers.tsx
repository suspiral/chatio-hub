import { useEffect, useState } from "react"
import { Eye, EyeOff, Save, Shield } from "lucide-react"
import { api, AIProviderSettings } from "@/api"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"

const ADMIN_TOKEN = localStorage.getItem("chatio_admin_token") || "dev-admin-token"

export function AIProviders() {
  const [provider, setProvider] = useState<AIProviderSettings | null>(null)
  const [showKey, setShowKey] = useState(false)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    loadProvider()
  }, [])

  async function loadProvider() {
    try {
      const result = await api.getAIProviderSettings(ADMIN_TOKEN)
      setProvider(result)
    } catch (error) {
      console.error("Failed to load AI provider", error)
    }
  }

  async function saveProvider() {
    if (!provider) return
    setLoading(true)
    try {
      await api.updateAIProviderSettings(ADMIN_TOKEN, provider)
      await loadProvider()
    } catch (error) {
      console.error("Failed to save provider", error)
    } finally {
      setLoading(false)
    }
  }

  if (!provider) return <p className="text-center text-sm text-slate-500">Loading...</p>

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">AI Providers</h2>
        <p className="mt-1 text-sm text-slate-600">Configure AI model providers and API keys</p>
      </div>

      <div className="rounded-lg border border-slate-200 bg-white p-6">
        <div className="flex items-center gap-3 pb-4 border-b border-slate-200">
          <Shield className="h-5 w-5 text-slate-500" />
          <div>
            <h3 className="font-semibold text-slate-950">Provider Configuration</h3>
            <p className="text-xs text-slate-600">API keys are encrypted and never displayed</p>
          </div>
        </div>

        <div className="mt-6 grid gap-4">
          <div>
            <label className="text-sm font-medium text-slate-700">Name</label>
            <Input value={provider.name} onChange={(e) => setProvider({ ...provider, name: e.target.value })} className="mt-1" />
          </div>
          <div>
            <label className="text-sm font-medium text-slate-700">Provider Type</label>
            <Input value={provider.provider_type} onChange={(e) => setProvider({ ...provider, provider_type: e.target.value })} className="mt-1" />
          </div>
          <div>
            <label className="text-sm font-medium text-slate-700">Base URL</label>
            <Input value={provider.base_url} onChange={(e) => setProvider({ ...provider, base_url: e.target.value })} className="mt-1" />
          </div>
          <div>
            <label className="text-sm font-medium text-slate-700">Model</label>
            <Input value={provider.model} onChange={(e) => setProvider({ ...provider, model: e.target.value })} className="mt-1" />
          </div>
          <div>
            <label className="text-sm font-medium text-slate-700">API Key</label>
            <div className="mt-1 flex gap-2">
              <Input type={showKey ? "text" : "password"} placeholder="Enter new key to update" />
              <Button variant="outline" size="icon" onClick={() => setShowKey(!showKey)}>
                {showKey ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </Button>
            </div>
            <p className="mt-1 text-xs text-slate-500">API keys are encrypted and never displayed after saving</p>
          </div>
          <div>
            <label className="text-sm font-medium text-slate-700">Timeout (seconds)</label>
            <Input type="number" value={provider.timeout_seconds} onChange={(e) => setProvider({ ...provider, timeout_seconds: Number(e.target.value) })} className="mt-1" />
          </div>
        </div>

        <div className="mt-6 flex justify-end">
          <Button onClick={saveProvider} disabled={loading}>
            <Save className="h-4 w-4" />
            Save Configuration
          </Button>
        </div>
      </div>
    </div>
  )
}
