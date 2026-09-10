import { useEffect, useState, type ReactNode } from "react"
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog"
import { cn } from "@/lib/utils"
import { Header } from "./Header"
import { Sidebar, type AdminTab } from "./Sidebar"

type AdminLayoutProps = {
  activeTab: AdminTab
  onLogout: () => void
  children: ReactNode
}

export function AdminLayout({ activeTab, onLogout, children }: AdminLayoutProps) {
  const [collapsed, setCollapsed] = useState(() => localStorage.getItem("chatio_sidebar_collapsed") === "true")
  const [mobileOpen, setMobileOpen] = useState(false)
  const [isMobile, setIsMobile] = useState(() => window.matchMedia("(max-width: 767px)").matches)
  const fixed = activeTab === "conversations"

  useEffect(() => {
    localStorage.setItem("chatio_sidebar_collapsed", String(collapsed))
  }, [collapsed])

  useEffect(() => {
    const media = window.matchMedia("(min-width: 768px)")
    const closeMobile = () => {
      setIsMobile(!media.matches)
      if (media.matches) setMobileOpen(false)
    }
    media.addEventListener("change", closeMobile)
    return () => media.removeEventListener("change", closeMobile)
  }, [])

  function toggleSidebar() {
    if (window.matchMedia("(min-width: 768px)").matches) setCollapsed(value => !value)
    else setMobileOpen(value => !value)
  }

  return (
    <div className={cn("flex min-h-dvh w-full bg-background text-foreground", fixed && "h-dvh overflow-hidden")}>
      <a href="#main-content" className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-md focus:bg-background focus:p-3 focus:shadow-lg">跳转到主要内容</a>
      <aside aria-label="桌面侧边栏" className={cn("sticky top-0 hidden h-dvh shrink-0 border-r md:block", collapsed ? "w-12" : "w-64")}>
        <Sidebar activeTab={activeTab} collapsed={collapsed} onLogout={onLogout} />
      </aside>
      <Dialog open={mobileOpen} onOpenChange={setMobileOpen}>
        <DialogContent variant="drawer"
          onOpenAutoFocus={event => { event.preventDefault(); document.querySelector<HTMLElement>('[role="dialog"] nav a')?.focus() }}
          onCloseAutoFocus={event => { event.preventDefault(); document.getElementById("admin-sidebar-toggle")?.focus() }}>
          <DialogTitle className="sr-only">主导航</DialogTitle>
          <DialogDescription className="sr-only">选择要访问的管理页面</DialogDescription>
          <Sidebar activeTab={activeTab} onNavigate={() => setMobileOpen(false)} onLogout={onLogout} />
        </DialogContent>
      </Dialog>
      <div className={cn("flex min-w-0 flex-1 flex-col", fixed && "min-h-0")}>
        <Header activeTab={activeTab} collapsed={isMobile ? !mobileOpen : collapsed} onToggleSidebar={toggleSidebar} />
        <main id="main-content" tabIndex={-1} className={cn(
          "min-w-0 px-4 py-6 outline-none",
          fixed ? "flex min-h-0 flex-1 flex-col overflow-hidden" : "mx-auto w-full max-w-7xl flex-1",
        )}>
          {activeTab === "widget" && <div className="mb-6 space-y-1"><h1 className="text-2xl font-bold tracking-tight">组件体验</h1><p className="text-sm text-muted-foreground">验证访客对话和工具调用。</p></div>}
          {children}
        </main>
      </div>
    </div>
  )
}
