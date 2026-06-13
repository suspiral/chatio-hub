import { useEffect, useState } from "react"
import { Activity } from "lucide-react"
import { api, APILog } from "@/api"
import { Badge } from "@/components/ui/badge"
import { useTranslation } from "@/i18n"

const ADMIN_TOKEN = () => localStorage.getItem("chatio_admin_token") || ""

export function Logs() {
  const { t } = useTranslation()
  const [logs, setLogs] = useState<APILog[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadLogs()
  }, [])

  async function loadLogs() {
    setLoading(true)
    try {
      const result = await api.listAPILogs(ADMIN_TOKEN())
      setLogs(result.items)
    } catch (error) {
      console.error(t("errors.loadFailed"), error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">API Logs</h2>
        <p className="mt-1 text-sm text-slate-600">Monitor AI provider API calls and performance</p>
      </div>

      {loading ? (
        <p className="text-center text-sm text-slate-500">Loading...</p>
      ) : logs.length === 0 ? (
        <div className="rounded-lg border border-dashed border-slate-200 bg-slate-50 p-8 text-center">
          <Activity className="mx-auto h-12 w-12 text-slate-300" />
          <p className="mt-3 text-sm text-slate-600">No API logs yet</p>
        </div>
      ) : (
        <div className="space-y-3">
          {logs.map((log) => (
            <div key={log.id} className="rounded-lg border border-slate-200 bg-white p-4">
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <p className="font-medium text-slate-950">{log.provider}</p>
                    <Badge variant="secondary">{log.model}</Badge>
                    <Badge variant={log.status === "success" ? "default" : "destructive"}>{log.status}</Badge>
                  </div>
                  <div className="mt-2 grid grid-cols-3 gap-3 text-sm text-slate-600">
                    <div>
                      <span className="text-slate-500">Latency:</span> {log.latency_ms}ms
                    </div>
                    <div>
                      <span className="text-slate-500">Input:</span> {log.input_tokens} tokens
                    </div>
                    <div>
                      <span className="text-slate-500">Output:</span> {log.output_tokens} tokens
                    </div>
                  </div>
                  {log.error_message && <p className="mt-2 text-sm text-red-600">{log.error_message}</p>}
                </div>
                <span className="text-xs text-slate-500">{new Date(log.created_at).toLocaleString()}</span>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

