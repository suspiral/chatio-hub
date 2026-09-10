import { Key } from "lucide-react"
import { lazy, Suspense, useEffect, useState } from "react"
import { useSearchParams } from "react-router-dom"
import { useQueryClient } from "@tanstack/react-query"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { AdminLayout, type AdminTab } from "@/components/layout"
import { api } from "@/api"

// 各管理页面按需加载，避免首次进入下载全部页面与 Markdown 依赖。
const Conversations = lazy(() => import("@/pages/conversations").then(module => ({ default: module.Conversations })))
const Knowledge = lazy(() => import("@/pages/knowledge").then(module => ({ default: module.Knowledge })))
const WidgetExperience = lazy(() => import("@/pages/WidgetExperience").then(module => ({ default: module.WidgetExperience })))

type AuthStatus = "checking" | "signed-out" | "signed-in"

const DEMO_ADMIN_TOKEN = "2026"

function AccessCard({
  tokenInput,
  accessError,
  onTokenChange,
  onSubmit,
}: {
  tokenInput: string
  accessError: string
  onTokenChange: (value: string) => void
  onSubmit: () => void
}) {
  return (
    <div className="flex min-h-dvh items-center justify-center bg-muted/40 px-4">
      <div className="w-full max-w-sm rounded-xl border bg-card p-6 shadow-sm sm:p-7">
        <div className="mb-7 flex items-start gap-3">
          <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground shadow-sm">
            <Key className="size-5" aria-hidden="true" />
          </div>
          <div>
            <h1 className="text-lg font-semibold tracking-tight">管理员访问</h1>
            <p className="mt-1 text-sm text-muted-foreground">输入演示管理员令牌</p>
          </div>
        </div>

        <label htmlFor="admin-token" className="mb-2 block text-sm font-medium text-foreground">
          管理员令牌
        </label>
        <Input
          id="admin-token"
          type="text"
          inputMode="numeric"
          autoComplete="off"
          placeholder={DEMO_ADMIN_TOKEN}
          value={tokenInput}
          onChange={(event) => onTokenChange(event.target.value)}
          onKeyDown={(event) => event.key === "Enter" && onSubmit()}
          className="mb-3"
          aria-invalid={Boolean(accessError)}
        />
        {accessError && (
          <p className="mb-3 rounded-md border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive" role="alert">
            {accessError}
          </p>
        )}
        <Button onClick={onSubmit} className="w-full" disabled={!tokenInput.trim()}>
          继续
        </Button>
        <p className="mt-4 text-center text-xs text-muted-foreground">演示环境令牌：2026</p>
      </div>
    </div>
  )
}

export default function AdminDashboard() {
  const queryClient = useQueryClient()
  const [searchParams] = useSearchParams()
  const [token, setToken] = useState(() => {
    const storedToken = localStorage.getItem("chatio_admin_token") || ""
    return storedToken === "dev-admin-token" ? DEMO_ADMIN_TOKEN : storedToken
  })
  const [tokenInput, setTokenInput] = useState(token || DEMO_ADMIN_TOKEN)
  const [authStatus, setAuthStatus] = useState<AuthStatus>(token ? "checking" : "signed-out")
  const [accessError, setAccessError] = useState("")
  const requestedTab = searchParams.get("tab") || "conversations"
  const activeTab: AdminTab = ["conversations", "knowledge", "widget"].includes(requestedTab)
    ? requestedTab as AdminTab
    : "conversations"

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

  function logout() {
    // 退出时清空管理数据，避免后续登录复用上一会话的缓存。
    queryClient.clear()
    localStorage.removeItem("chatio_admin_token")
    setToken("")
    setTokenInput("")
    setAccessError("")
    setAuthStatus("signed-out")
  }

  if (authStatus === "checking") {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-muted/40 px-4">
        <div className="w-full max-w-sm rounded-xl border bg-card p-7 text-center shadow-sm">
          <Key className="mx-auto size-6 text-muted-foreground" aria-hidden="true" />
          <p className="mt-3 text-sm text-muted-foreground">正在验证管理员令牌...</p>
        </div>
      </div>
    )
  }

  if (authStatus === "signed-out") {
    return (
      <AccessCard
        tokenInput={tokenInput}
        accessError={accessError}
        onTokenChange={setTokenInput}
        onSubmit={submitToken}
      />
    )
  }

  return (
    <AdminLayout activeTab={activeTab} onLogout={logout}>
      <Suspense fallback={<p role="status" className="p-4 text-sm text-muted-foreground">正在加载页面...</p>}>
        {activeTab === "conversations" && <Conversations token={token} />}
        {activeTab === "knowledge" && <Knowledge token={token} />}
        {activeTab === "widget" && <WidgetExperience />}
      </Suspense>
    </AdminLayout>
  )
}
