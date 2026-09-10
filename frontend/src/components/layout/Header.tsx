import { PanelLeft } from "lucide-react"
import { Button } from "@/components/ui/button"
import { useTheme } from "@/context/theme-provider"
import { IS_MOCK_API } from "@/api"
import { adminPages, type AdminTab } from "./Sidebar"

export function Header({ activeTab, collapsed, onToggleSidebar }: { activeTab: AdminTab; collapsed: boolean; onToggleSidebar: () => void }) {
  const { theme, setTheme } = useTheme()
  return (
    <header className="flex h-16 shrink-0 items-center gap-3 bg-background px-4">
      <Button id="admin-sidebar-toggle" variant="outline" size="icon" className="size-8" onClick={onToggleSidebar} aria-label="切换侧边栏" aria-expanded={!collapsed}>
        <PanelLeft />
      </Button>
      <span className="h-6 w-px bg-border" aria-hidden="true" />
      <span className="min-w-0 truncate text-sm text-muted-foreground">{adminPages.find(page => page.id === activeTab)?.label}</span>
      <div className="ml-auto flex items-center gap-3">
        {IS_MOCK_API && <span className="hidden whitespace-nowrap rounded-md border px-2 py-1 text-xs text-muted-foreground min-[375px]:inline">演示数据</span>}
        <label className="sr-only" htmlFor="theme-select">主题</label>
        <select id="theme-select" aria-label="主题" value={theme} onChange={event => setTheme(event.target.value as typeof theme)} className="h-8 rounded-md border bg-background px-2 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring">
          <option value="light">浅色</option>
          <option value="dark">深色</option>
          <option value="system">跟随系统</option>
        </select>
      </div>
    </header>
  )
}
