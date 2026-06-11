import type { ReactNode } from "react"
import { Activity, Bot, Database, MessageSquare, Settings2 } from "lucide-react"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { AdminPanel } from "@/pages/admin-panel"
import { WidgetDemo } from "@/pages/widget-demo"

export default function App() {
  return (
    <Tabs defaultValue="widget" className="min-h-screen bg-[#f7f8fa] text-slate-950 lg:grid lg:grid-cols-[264px_minmax(0,1fr)]">
      <aside className="border-b border-slate-200 bg-white/80 px-4 py-4 backdrop-blur lg:min-h-screen lg:border-b-0 lg:border-r">
        <div className="flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-950 text-white">
            <Bot className="h-5 w-5" />
          </div>
          <div>
            <h1 className="text-sm font-semibold tracking-tight">ChatioHub</h1>
            <p className="text-xs text-slate-500">AI support workspace</p>
          </div>
        </div>

        <TabsList className="mt-6 h-auto w-full flex-col items-stretch gap-1 border-0 bg-transparent p-0 shadow-none">
          <TabsTrigger value="widget" className="h-9 justify-start gap-2 rounded-md px-3 data-[state=active]:bg-slate-100">
            <MessageSquare className="h-4 w-4" />
            Widget
          </TabsTrigger>
          <TabsTrigger value="admin" className="h-9 justify-start gap-2 rounded-md px-3 data-[state=active]:bg-slate-100">
            <Settings2 className="h-4 w-4" />
            Admin
          </TabsTrigger>
        </TabsList>

        <div className="mt-6 rounded-lg border border-slate-200 bg-slate-50 p-3">
          <p className="text-xs font-medium uppercase tracking-wide text-slate-500">MVP scope</p>
          <div className="mt-3 space-y-2 text-sm">
            <MetaRow icon={<Activity className="h-4 w-4" />} label="Reply flow" value="Async AI" />
            <MetaRow icon={<Database className="h-4 w-4" />} label="Knowledge" value="FAQ first" />
            <MetaRow icon={<Bot className="h-4 w-4" />} label="Provider" value="Configurable" />
          </div>
        </div>
      </aside>

      <section className="min-w-0">
        <header className="border-b border-slate-200 bg-white/70 px-5 py-5 backdrop-blur lg:px-8">
          <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
            <div>
              <p className="text-xs font-medium uppercase tracking-[0.14em] text-slate-500">Product console</p>
              <h2 className="mt-1 text-2xl font-semibold tracking-tight text-slate-950">Web widget operations</h2>
              <p className="mt-1 max-w-2xl text-sm leading-6 text-slate-600">
                Test the embeddable widget, manage FAQ knowledge, and inspect the AI reply pipeline from one workspace.
              </p>
            </div>
            <a
              className="inline-flex h-9 items-center justify-center rounded-md border border-slate-200 bg-white px-3 text-sm font-medium text-slate-700 shadow-sm transition-colors hover:bg-slate-50"
              href="/examples/widget-test.html"
              target="_blank"
              rel="noreferrer"
            >
              Open widget test page
            </a>
          </div>
        </header>

        <div className="px-5 py-6 lg:px-8">
          <TabsContent value="widget" className="mt-0">
            <WidgetDemo />
          </TabsContent>
          <TabsContent value="admin" className="mt-0">
            <AdminPanel />
          </TabsContent>
        </div>
      </section>
    </Tabs>
  )
}

function MetaRow({ icon, label, value }: { icon: ReactNode; label: string; value: string }) {
  return (
    <div className="flex items-center justify-between gap-3">
      <span className="flex items-center gap-2 text-slate-500">
        {icon}
        {label}
      </span>
      <span className="font-medium text-slate-800">{value}</span>
    </div>
  )
}
