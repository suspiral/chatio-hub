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
        <h2 className="text-xl font-semibold text-slate-950">{t("admin.logsTitle")}</h2>
        <p className="mt-1 text-sm text-slate-600">{t("admin.logsSubtitle")}</p>
      </div>

      <div className="rounded-lg border border-slate-200 bg-white overflow-hidden">
        {loading ? (
          <div className="p-4 space-y-3">
            {[1,2,3,4,5].map(i => (
              <div key={i} className="h-12 animate-pulse rounded bg-slate-100" />
            ))}
          </div>
        ) : logs.length === 0 ? (
          <div className="flex items-start gap-4 p-6">
            <div className="rounded-lg bg-slate-50 p-3 shadow-sm">
              <Activity className="h-6 w-6 text-slate-400" />
            </div>
            <div>
              <p className="text-sm font-medium text-slate-900">{t("admin.noLogs")}</p>
              <p className="mt-1 text-sm text-slate-600">API 调用日志将显示在这里</p>
            </div>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="border-b border-slate-200 bg-slate-50">
                <tr>
                  <th className="px-4 py-3 text-left font-medium text-slate-700">{t("admin.logProvider")}</th>
                  <th className="px-4 py-3 text-left font-medium text-slate-700">{t("admin.logModel")}</th>
                  <th className="px-4 py-3 text-left font-medium text-slate-700">{t("admin.logStatus")}</th>
                  <th className="px-4 py-3 text-left font-medium text-slate-700">{t("admin.logLatency")}</th>
                  <th className="px-4 py-3 text-left font-medium text-slate-700">{t("admin.logInput")}</th>
                  <th className="px-4 py-3 text-left font-medium text-slate-700">{t("admin.logOutput")}</th>
                  <th className="px-4 py-3 text-left font-medium text-slate-700">{t("admin.logError")}</th>
                </tr>
              </thead>
              <tbody>
                {logs.map((log) => (
                  <tr key={log.id} className="border-b border-slate-100 last:border-b-0">
                    <td className="px-4 py-3 text-slate-950">{log.provider}</td>
                    <td className="px-4 py-3 text-slate-600">{log.model}</td>
                    <td className="px-4 py-3">
                      <Badge variant={log.status === "success" ? "default" : "destructive"}>{log.status}</Badge>
                    </td>
                    <td className="px-4 py-3 text-slate-600">{log.latency_ms}ms</td>
                    <td className="px-4 py-3 text-slate-600">{log.input_tokens}</td>
                    <td className="px-4 py-3 text-slate-600">{log.output_tokens}</td>
                    <td className="px-4 py-3 text-slate-600">{log.error_message || "-"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}
