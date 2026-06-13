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

      <div className="rounded-lg border border-dashed border-slate-200 bg-slate-50 p-12 text-center">
        <MessageSquare className="mx-auto h-16 w-16 text-slate-300" />
        <p className="mt-4 text-lg font-medium text-slate-700">{t("admin.analyticsDashboard")}</p>
        <p className="mt-1 text-sm text-slate-600">{t("admin.metricsPlaceholder")}</p>
      </div>
    </div>
  )
}
