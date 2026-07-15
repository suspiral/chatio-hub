import { Link } from "react-router-dom";

export function Header() {
  return (
    <header className="sticky top-0 z-50 border-b border-slate-200 bg-white/80 backdrop-blur-sm">
      <div className="mx-auto flex h-[68px] max-w-7xl items-center justify-between px-4 sm:px-6">
        <Link to="/" className="flex items-center gap-3" aria-label="ChatioHub 首页">
          <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-950 text-lg font-bold text-white">C</span>
          <span className="text-xl font-semibold text-slate-900">ChatioHub</span>
        </Link>

        <nav className="flex items-center gap-5 text-sm sm:gap-8" aria-label="首页导航">
          <a href="#features" className="hidden text-slate-600 transition-colors hover:text-slate-900 sm:inline">功能</a>
          <a href="#demo" className="hidden text-slate-600 transition-colors hover:text-slate-900 sm:inline">演示</a>
          <Link to="/lab/widget" className="text-slate-600 transition-colors hover:text-slate-900">Widget Lab</Link>
          <a href="https://github.com/suuuuuu-1/chatio-hub" target="_blank" rel="noreferrer" className="text-slate-600 transition-colors hover:text-slate-900">GitHub</a>
        </nav>
      </div>
    </header>
  );
}
