import { BookOpen, Bot, LogOut, MessageCircle, MessageSquare, UserRound } from "lucide-react"
import { Link } from "react-router-dom"
import { cn } from "@/lib/utils"

export type AdminTab = "conversations" | "knowledge" | "widget"
export const adminPages = [
  { id: "conversations", label: "会话", icon: MessageSquare },
  { id: "knowledge", label: "知识库", icon: BookOpen },
  { id: "widget", label: "组件体验", icon: MessageCircle },
] as const

type SidebarProps = {
  activeTab: AdminTab
  collapsed?: boolean
  onNavigate?: () => void
  onLogout: () => void
}

// 尺寸沿用参考项目：展开 16rem、收起 3rem，菜单为单行。
export function Sidebar({ activeTab, collapsed = false, onNavigate, onLogout }: SidebarProps) {
  return (
    <div className="flex h-full min-h-0 flex-col bg-sidebar text-sidebar-foreground">
      <Link to="/admin" onClick={onNavigate} aria-label="ChatioHub 控制台" className="flex h-16 shrink-0 items-center gap-2 overflow-hidden px-2">
        <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground">
          <Bot className="size-4" />
        </span>
        {!collapsed && <span className="min-w-0"><span className="block text-sm font-semibold">ChatioHub</span><span className="block text-xs text-muted-foreground">管理控制台</span></span>}
      </Link>
      <nav aria-label="主导航" className="min-h-0 flex-1 overflow-y-auto px-2 py-2">
        {!collapsed && <p className="flex h-8 items-center px-2 text-xs font-medium text-muted-foreground">工作空间</p>}
        <div className="space-y-1">
          {adminPages.map(({ id, label, icon: Icon }) => (
            <Link
              key={id}
              to={id === "conversations" ? "/admin" : `/admin?tab=${id}`}
              onClick={onNavigate}
              aria-current={activeTab === id ? "page" : undefined}
              title={collapsed ? label : undefined}
              className={cn(
                "flex h-8 items-center gap-2 rounded-md px-2 text-sm outline-none hover:bg-sidebar-accent focus-visible:ring-2 focus-visible:ring-ring",
                activeTab === id && "bg-sidebar-accent font-medium",
              )}
            >
              <Icon className="size-4 shrink-0" />
              <span className={collapsed ? "sr-only" : ""}>{label}</span>
            </Link>
          ))}
        </div>
      </nav>
      <div className="space-y-2 border-t p-2">
        {!collapsed && <div className="flex items-center gap-2 px-2 py-2"><UserRound className="size-4 text-muted-foreground" /><span className="text-sm">管理员</span></div>}
        <button type="button" onClick={onLogout} title={collapsed ? "退出登录" : undefined} className="flex h-8 w-full items-center gap-2 rounded-md px-2 text-sm text-muted-foreground hover:bg-accent hover:text-foreground">
          <LogOut className="size-4 shrink-0" /><span className={collapsed ? "sr-only" : ""}>退出登录</span>
        </button>
      </div>
    </div>
  )
}
