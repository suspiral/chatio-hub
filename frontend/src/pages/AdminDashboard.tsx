import { BookOpen, Bot, Key, LogOut, MessageCircle, MessageSquare } from "lucide-react"
import { useState, useEffect } from "react"
import { useSearchParams } from "react-router-dom"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Conversations } from "@/pages/conversations"
import { Knowledge } from "@/pages/knowledge"
import { WidgetExperience } from "@/pages/WidgetExperience"
import { useTranslation } from "@/i18n"
import { api } from "@/api"

type AuthStatus = "checking" | "signed-out" | "signed-in"

const DEMO_ADMIN_TOKEN = "2026"

export default function AdminDashboard() {
  const { t } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const [token, setToken] = useState(() => {
    const storedToken = localStorage.getItem("chatio_admin_token") || ""
    return storedToken === "dev-admin-token" ? DEMO_ADMIN_TOKEN : storedToken
  })
  const [tokenInput, setTokenInput] = useState(token || DEMO_ADMIN_TOKEN)
  const [authStatus, setAuthStatus] = useState<AuthStatus>(token ? "checking" : "signed-out")
  const [accessError, setAccessError] = useState("")
  const requestedTab = searchParams.get("tab") || "conversations"
  const activeTab = ["conversations", "knowledge", "widget"].includes(requestedTab)
    ? requestedTab
    : "conversations"

  const pageTitle = activeTab === "knowledge"
    ? t("admin.knowledgeTitle")
    : activeTab === "widget"
      ? t("admin.widgetTitle")
      : t("admin.conversationsTitle")
  const pageSubtitle = activeTab === "knowledge"
    ? t("admin.knowledgeSubtitle")
    : activeTab === "widget"
      ? t("admin.widgetSubtitle")
      : t("admin.conversationsSubtitle")

  useEffect(() => {
    if (!token) {
      setAuthStatus("signed-out")
      return
    }

    let cancelled = false
    setAuthStatus("checking")
    void api.listConversations(token, { page_size: 1 })
      .then(() => {
        if (cancelled) return
        localStorage.setItem("chatio_admin_token", token)
        setAuthStatus("signed-in")
      })
      .catch(() => {
        if (cancelled) return
        localStorage.removeItem("chatio_admin_token")
        setToken("")
        setTokenInput(DEMO_ADMIN_TOKEN)
        setAccessError("管理员令牌无效，或服务暂时不可用")
        setAuthStatus("signed-out")
      })

    return () => {
      cancelled = true
    }
  }, [token])

  function submitToken() {
    const nextToken = tokenInput.trim()
    if (!nextToken) return
    setAccessError("")
    setToken(nextToken)
  }

  if (authStatus === "checking") {
    return (
      <div className="flex min-h-[100dvh] items-center justify-center bg-slate-100 px-4">
        <div className="w-full max-w-md rounded-lg border border-slate-200 bg-white p-6 text-center shadow-sm">
          <Key className="mx-auto h-6 w-6 text-slate-500" />
          <p className="mt-3 text-sm text-slate-600">正在验证管理员令牌...</p>
        </div>
      </div>
    )
  }

  if (authStatus === "signed-out") {
    return (
      <div className="flex min-h-[100dvh] items-center justify-center bg-slate-100 px-4">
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
            type="text"
            inputMode="numeric"
            autoComplete="off"
            placeholder={t("admin.tokenPlaceholder")}
            value={tokenInput}
            onChange={(e) => setTokenInput(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && submitToken()}
            className="mb-3"
            aria-invalid={Boolean(accessError)}
          />
          {accessError && (
            <p className="mb-3 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700" role="alert">
              {accessError}
            </p>
          )}
          <Button onClick={submitToken} className="w-full" disabled={!tokenInput.trim()}>
            {t("common.continue")}
          </Button>
        </div>
      </div>
    )
  }

  return (
    <Tabs
      value={activeTab}
      onValueChange={(tab) => setSearchParams(tab === "conversations" ? {} : { tab })}
      className="min-h-[100dvh] bg-[#f7f8fa] text-slate-950 lg:grid lg:grid-cols-[248px_minmax(0,1fr)]"
    >
      <aside className="border-b border-slate-200 bg-white px-4 py-4 lg:flex lg:min-h-[100dvh] lg:flex-col lg:border-b-0 lg:border-r">
        <div className="flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-950 text-white">
            <Bot className="h-5 w-5" />
          </div>
          <div>
            <h1 className="text-sm font-semibold tracking-tight">{t("app.title")}</h1>
            <p className="text-xs text-slate-500">{t("app.consoleTitle")}</p>
          </div>
        </div>

        <TabsList className="mt-4 h-auto w-full items-stretch gap-1 border-0 bg-transparent p-0 shadow-none lg:mt-6 lg:flex-col">
          <TabsTrigger value="conversations" className="h-9 flex-1 justify-center gap-2 rounded-md px-3 data-[state=active]:bg-slate-100 lg:flex-none lg:justify-start lg:data-[state=active]:border-l-2 lg:data-[state=active]:border-l-slate-950">
            <MessageSquare className="h-4 w-4" />
            {t("nav.conversations")}
          </TabsTrigger>
          <TabsTrigger value="knowledge" className="h-9 flex-1 justify-center gap-2 rounded-md px-3 data-[state=active]:bg-slate-100 lg:flex-none lg:justify-start lg:data-[state=active]:border-l-2 lg:data-[state=active]:border-l-slate-950">
            <BookOpen className="h-4 w-4" />
            {t("nav.knowledge")}
          </TabsTrigger>
          <TabsTrigger value="widget" className="h-9 flex-1 justify-center gap-2 rounded-md px-3 data-[state=active]:bg-slate-100 lg:flex-none lg:justify-start lg:data-[state=active]:border-l-2 lg:data-[state=active]:border-l-slate-950">
            <MessageCircle className="h-4 w-4" />
            {t("nav.widget")}
          </TabsTrigger>
        </TabsList>

        <div className="mt-4 flex items-center justify-end border-t border-slate-200 pt-4 lg:mt-auto lg:justify-start">
          <button
            onClick={() => {
              localStorage.removeItem("chatio_admin_token")
              setToken("")
              setTokenInput("")
              setAccessError("")
              setAuthStatus("signed-out")
            }}
            className="inline-flex items-center gap-2 rounded-md px-2 py-1.5 text-xs text-slate-500 transition-colors hover:bg-slate-100 hover:text-slate-800"
          >
            <LogOut className="h-3.5 w-3.5" />
            {t("common.logout")}
          </button>
        </div>
      </aside>

      <section className="flex min-h-0 min-w-0 flex-col">
        <header className="border-b border-slate-200 bg-white px-5 py-4 lg:px-8">
          <div>
            <h2 className="text-base font-semibold leading-6 text-slate-900">
              {pageTitle}
            </h2>
            <p className="mt-1 max-w-2xl text-sm leading-6 text-slate-600">
              {pageSubtitle}
            </p>
          </div>
        </header>

        <div className="min-w-0 flex-1 px-4 py-5 sm:px-5 lg:px-8 lg:py-6">
          <TabsContent value="conversations" className="mt-0">
            <Conversations token={token} />
          </TabsContent>
          <TabsContent value="knowledge" className="mt-0">
            <Knowledge token={token} />
          </TabsContent>
          <TabsContent value="widget" className="mt-0">
            <WidgetExperience />
          </TabsContent>
        </div>
      </section>
    </Tabs>
  )
}
