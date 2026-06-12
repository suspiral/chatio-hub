import { Activity, MessageSquare, Zap } from "lucide-react"

export function Overview() {
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold text-slate-950">Overview</h2>
        <p className="mt-1 text-sm text-slate-600">Key metrics and system status</p>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <MetricCard icon={<MessageSquare className="h-5 w-5" />} label="Conversations" value="12" />
        <MetricCard icon={<Activity className="h-5 w-5" />} label="Messages" value="48" />
        <MetricCard icon={<Zap className="h-5 w-5" />} label="Avg Response" value="2.3s" />
      </div>
    </div>
  )
}

function MetricCard({ icon, label, value }: { icon: React.ReactNode; label: string; value: string }) {
  return (
    <div className="rounded-lg border border-slate-200 bg-white p-5">
      <div className="flex items-center gap-3">
        <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-slate-100 text-slate-600">{icon}</div>
        <div>
          <p className="text-sm text-slate-600">{label}</p>
          <p className="text-2xl font-semibold text-slate-950">{value}</p>
        </div>
      </div>
    </div>
  )
}
