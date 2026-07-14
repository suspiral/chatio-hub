import { useTranslation } from "@/i18n"

// WidgetDemo shows the production embed (frontend/public/widget.js) inside an
// iframe instead of re-implementing the chat UI in React. This keeps a single
// source of truth for the widget: the same script customers embed on their
// sites is what this page renders, so demo and production cannot drift apart
// (previously the React demo and widget.js had divergent WS/retry logic).
export function WidgetDemo() {
  const { t } = useTranslation()
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">{t("widget.title")}</h2>
        <p className="mt-1 text-sm text-slate-600">{t("widget.demoSubtitle")}</p>
      </div>
      <div className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
        <iframe
          src="/examples/widget-sandbox.html?scenario=default&autoOpen=1"
          title="ChatioHub Widget Preview"
          className="h-[640px] w-full border-0"
        />
      </div>
      <p className="text-xs text-slate-500">{t("widget.demoNote")}</p>
    </div>
  )
}
