import { GitFork, MessageSquareText } from "lucide-react";
import { Link } from "react-router-dom";

export function Footer() {
  return (
    <footer className="bg-[var(--landing-bg)] px-4 py-10 sm:px-6 lg:px-8">
      <div className="mx-auto flex max-w-7xl flex-col gap-8 md:flex-row md:items-center md:justify-between">
        <div className="flex items-center gap-3">
          <span className="flex h-9 w-9 items-center justify-center rounded-[10px] bg-[var(--landing-accent)] text-white"><MessageSquareText className="h-5 w-5" /></span>
          <div><p className="font-bold text-[var(--landing-text)]">ChatioHub</p><p className="text-xs text-[var(--landing-muted)]">开源 AI 客服平台</p></div>
        </div>
        <nav className="flex flex-wrap items-center gap-x-6 gap-y-3 text-sm font-medium text-[var(--landing-muted)]" aria-label="页脚导航">
          <Link className="hover:text-[var(--landing-text)]" to="/lab/widget">Widget Lab</Link>
          <Link className="hover:text-[var(--landing-text)]" to="/admin">管理后台</Link>
          <a className="inline-flex items-center gap-2 hover:text-[var(--landing-text)]" href="https://github.com/suuuuuu-1/chatio-hub" target="_blank" rel="noreferrer"><GitFork className="h-4 w-4" />GitHub</a>
        </nav>
        <p className="text-xs text-[var(--landing-muted)]">© {new Date().getFullYear()} ChatioHub</p>
      </div>
    </footer>
  );
}
