import { MessageSquare } from "lucide-react"
import { useTranslation } from "@/i18n"

export function Overview() {
  const { t } = useTranslation()
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">{t("admin.overviewTitle")}</h2>
        <p className="mt-1 text-sm text-slate-600">{t("admin.overviewSubtitle")}</p>
      </div>

      <div className="flex items-start gap-4 rounded-lg border border-slate-200 bg-slate-50 p-6">
        <div className="rounded-lg bg-white p-3 shadow-sm">
          <MessageSquare className="h-6 w-6 text-slate-400" />
        </div>
        <div>
          <p className="text-sm font-medium text-slate-900">{t("admin.analyticsDashboard")}</p>
          <p className="mt-1 text-sm text-slate-600">{t("admin.metricsPlaceholder")}</p>
        </div>
      </div>
    </div>
  )
}
