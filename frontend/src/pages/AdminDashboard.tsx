import { Bot, LayoutDashboard, MessageSquare, BookOpen, Palette, Zap, Activity, Key } from "lucide-react"
import { useState, useEffect } from "react"
import { useSearchParams } from "react-router-dom"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Overview } from "@/pages/overview"
import { Conversations } from "@/pages/conversations"
import { Knowledge } from "@/pages/knowledge"
import { WidgetSettings } from "@/pages/widget-settings"
import { AIProviders } from "@/pages/ai-providers"
import { Logs } from "@/pages/logs"
import { useTranslation } from "@/i18n"

export default function AdminDashboard() {
  const { locale, setLocale, t } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const [token, setToken] = useState(() => localStorage.getItem("chatio_admin_token") || "")
  const [tokenInput, setTokenInput] = useState(token)
  const [showTokenInput, setShowTokenInput] = useState(!token)
  const requestedTab = searchParams.get("tab") || "overview"
  const activeTab = ["overview", "conversations", "knowledge", "widget", "ai-providers", "logs"].includes(requestedTab)
    ? requestedTab
    : "overview"

  useEffect(() => {
    if (token) {
      localStorage.setItem("chatio_admin_token", token)
      setShowTokenInput(false)
    }
  }, [token])

  if (showTokenInput) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-gradient-to-br from-slate-50 via-slate-100 to-slate-50">
        <div className="w-full max-w-md rounded-lg border border-slate-200 bg-white p-6 shadow-sm">
          <div className="flex items-center gap-3 mb-6">
            <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-slate-950 text-white">
              <Key className="h-5 w-5" />
            </div>
            <div>
              <h1 className="text-lg font-semibold">{t("admin.accessTitle")}</h1>
              <p className="text-sm text-slate-500">{t("admin.accessSubtitle")}</p>
            </div>
          </div>
          <Input
            type="password"
            placeholder={t("admin.tokenPlaceholder")}
            value={tokenInput}
            onChange={(e) => setTokenInput(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && tokenInput && setToken(tokenInput)}
            className="mb-3"
          />
          <Button onClick={() => tokenInput && setToken(tokenInput)} className="w-full" disabled={!tokenInput}>
            {t("common.continue")}
          </Button>
        </div>
      </div>
    )
  }

  return (
    <Tabs
      value={activeTab}
      onValueChange={(tab) => setSearchParams(tab === "overview" ? {} : { tab })}
      className="min-h-screen bg-[#f7f8fa] text-slate-950 lg:grid lg:grid-cols-[264px_minmax(0,1fr)]"
    >
      <aside className="border-b border-slate-200 bg-white/80 px-4 py-4 backdrop-blur lg:min-h-screen lg:border-b-0 lg:border-r">
        <div className="flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-950 text-white">
            <Bot className="h-5 w-5" />
          </div>
          <div>
            <h1 className="text-sm font-semibold tracking-tight">{t("app.title")}</h1>
            <p className="text-xs text-slate-500">{t("app.consoleTitle")}</p>
          </div>
        </div>

        <TabsList className="mt-6 h-auto w-full flex-col items-stretch gap-1 border-0 bg-transparent p-0 shadow-none">
          <TabsTrigger value="overview" className="h-9 justify-start gap-2 rounded-md px-3 data-[state=active]:border-l-2 data-[state=active]:border-l-slate-950 data-[state=active]:bg-slate-50">
            <LayoutDashboard className="h-4 w-4" />
            {t("nav.overview")}
          </TabsTrigger>
          <TabsTrigger value="conversations" className="h-9 justify-start gap-2 rounded-md px-3 data-[state=active]:border-l-2 data-[state=active]:border-l-slate-950 data-[state=active]:bg-slate-50">
            <MessageSquare className="h-4 w-4" />
            {t("nav.conversations")}
          </TabsTrigger>
          <TabsTrigger value="knowledge" className="h-9 justify-start gap-2 rounded-md px-3 data-[state=active]:border-l-2 data-[state=active]:border-l-slate-950 data-[state=active]:bg-slate-50">
            <BookOpen className="h-4 w-4" />
            {t("nav.knowledge")}
          </TabsTrigger>
          <TabsTrigger value="widget" className="h-9 justify-start gap-2 rounded-md px-3 data-[state=active]:border-l-2 data-[state=active]:border-l-slate-950 data-[state=active]:bg-slate-50">
            <Palette className="h-4 w-4" />
            {t("nav.widget")}
          </TabsTrigger>
          <TabsTrigger value="ai-providers" className="h-9 justify-start gap-2 rounded-md px-3 data-[state=active]:border-l-2 data-[state=active]:border-l-slate-950 data-[state=active]:bg-slate-50">
            <Zap className="h-4 w-4" />
            {t("nav.aiProviders")}
          </TabsTrigger>
          <TabsTrigger value="logs" className="h-9 justify-start gap-2 rounded-md px-3 data-[state=active]:border-l-2 data-[state=active]:border-l-slate-950 data-[state=active]:bg-slate-50">
            <Activity className="h-4 w-4" />
            {t("nav.logs")}
          </TabsTrigger>
        </TabsList>

        <div className="mt-auto flex items-center justify-between border-t border-slate-200 pt-4 mt-6">
          <select
            value={locale}
            onChange={(e) => setLocale(e.target.value as "en" | "zh-CN")}
            className="h-8 rounded-md border border-slate-200 bg-white px-2 text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-slate-300"
          >
            <option value="zh-CN">🇨🇳 中文</option>
            <option value="en">🇬🇧 English</option>
          </select>
          <button
            onClick={() => {
              localStorage.removeItem("chatio_admin_token")
              setToken("")
              setShowTokenInput(true)
            }}
            className="text-xs text-slate-500 hover:text-slate-700"
          >
            {t("common.logout")}
          </button>
        </div>
      </aside>

      <section className="flex min-h-screen flex-col">
        <header className="flex items-center justify-between border-b border-slate-200 bg-white/80 px-5 py-4 backdrop-blur lg:px-8">
          <div>
            <h2 className="text-base font-semibold leading-6 text-slate-900">
              {t("app.consoleTitle")}
            </h2>
            <p className="mt-1 max-w-2xl text-sm leading-6 text-slate-600">
              {t("app.consoleDesc")}
            </p>
          </div>
          <a
            className="inline-flex h-9 items-center justify-center rounded-md border border-slate-200 bg-white px-3 text-sm font-medium text-slate-700 shadow-sm transition-colors hover:bg-slate-50"
            href="/lab/widget"
          >
            {t("app.openTestPage")}
          </a>
        </header>

        <div className="px-5 py-6 lg:px-8">
          <TabsContent value="overview" className="mt-0">
            <Overview />
          </TabsContent>
          <TabsContent value="conversations" className="mt-0">
            <Conversations />
          </TabsContent>
          <TabsContent value="knowledge" className="mt-0">
            <Knowledge />
          </TabsContent>
          <TabsContent value="widget" className="mt-0">
            <WidgetSettings />
          </TabsContent>
          <TabsContent value="ai-providers" className="mt-0">
            <AIProviders />
          </TabsContent>
          <TabsContent value="logs" className="mt-0">
            <Logs />
          </TabsContent>
        </div>
      </section>
    </Tabs>
  )
}
