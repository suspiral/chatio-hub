import { useState, type ReactNode } from "react"
import { Activity, Bot, Database, MessageSquare, Settings2 } from "lucide-react"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { AdminPanel } from "@/pages/admin-panel"
import { WidgetDemo } from "@/pages/widget-demo"

export default function App() {
  const [activeTab, setActiveTab] = useState("widget")
  const pageHeader =
    activeTab === "widget"
      ? {
          title: "Web Widget Channel",
          description:
            "Operate the first customer-facing channel while the hub stays open for future email and messaging integrations.",
        }
      : {
          title: "Control Plane",
          description: "Manage FAQ knowledge, inspect conversations, and review provider-agnostic AI routing logs.",
        }

  return (
    <Tabs
      value={activeTab}
      onValueChange={setActiveTab}
      className="min-h-screen bg-[#f6f6f7] text-zinc-950 lg:grid lg:grid-cols-[256px_minmax(0,1fr)]"
    >
      <aside className="border-b border-slate-200 bg-white/80 px-4 py-4 backdrop-blur lg:min-h-screen lg:border-b-0 lg:border-r">
        <div className="flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-zinc-950 text-white">
            <Bot className="h-5 w-5" />
          </div>
          <div>
            <h1 className="text-sm font-semibold tracking-tight text-zinc-950">ChatioHub</h1>
            <p className="text-xs text-zinc-500">AI-first support hub</p>
          </div>
        </div>

        <TabsList className="mt-6 h-auto w-full flex-col items-stretch gap-1 border-0 bg-transparent p-0 shadow-none">
          <TabsTrigger
            value="widget"
            className="h-9 justify-start gap-2 rounded-md px-3 text-zinc-600 focus-visible:ring-1 focus-visible:ring-zinc-300 focus-visible:ring-offset-0 data-[state=active]:bg-zinc-100 data-[state=active]:text-zinc-950 data-[state=active]:shadow-none"
          >
            <MessageSquare className="h-4 w-4" />
            Web Widget
          </TabsTrigger>
          <TabsTrigger
            value="admin"
            className="h-9 justify-start gap-2 rounded-md px-3 text-zinc-600 focus-visible:ring-1 focus-visible:ring-zinc-300 focus-visible:ring-offset-0 data-[state=active]:bg-zinc-100 data-[state=active]:text-zinc-950 data-[state=active]:shadow-none"
          >
            <Settings2 className="h-4 w-4" />
            Control Plane
          </TabsTrigger>
        </TabsList>

        <div className="mt-6 hidden rounded-lg border border-zinc-200 bg-zinc-50 p-3 lg:block">
          <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">Current build</p>
          <div className="mt-3 space-y-2 text-sm">
            <MetaRow icon={<MessageSquare className="h-4 w-4" />} label="Channel" value="Web widget" />
            <MetaRow icon={<Activity className="h-4 w-4" />} label="Reply flow" value="Async AI" />
            <MetaRow icon={<Database className="h-4 w-4" />} label="Knowledge" value="FAQ first" />
            <MetaRow icon={<Bot className="h-4 w-4" />} label="Provider" value="Configurable" />
          </div>
        </div>
      </aside>

      <section className="min-w-0">
        <header className="border-b border-zinc-200 bg-white/80 px-5 py-5 backdrop-blur lg:px-8">
          <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
            <div>
              <p className="text-xs font-medium uppercase tracking-[0.14em] text-zinc-500">Support console</p>
              <h2 className="mt-1 text-2xl font-semibold tracking-tight text-zinc-950">{pageHeader.title}</h2>
              <p className="mt-1 max-w-2xl text-sm leading-6 text-zinc-600">{pageHeader.description}</p>
            </div>
            {activeTab === "widget" && (
              <a
                className="inline-flex h-9 items-center justify-center rounded-md border border-zinc-200 bg-white px-3 text-sm font-medium text-zinc-700 shadow-sm transition-colors hover:bg-zinc-50"
                href="/examples/widget-test.html"
                target="_blank"
                rel="noreferrer"
              >
                Open embed page
              </a>
            )}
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
      <span className="flex items-center gap-2 text-zinc-500">
        {icon}
        {label}
      </span>
      <span className="font-medium text-zinc-800">{value}</span>
    </div>
  )
}
