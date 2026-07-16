import { Link } from "react-router-dom";

type HeaderProps = {
  variant?: "landing" | "lab";
};

export function Header({ variant = "landing" }: HeaderProps) {
  return (
    <header className="sticky top-0 z-50 border-b border-slate-200 bg-white/80 backdrop-blur-sm">
      <div className="mx-auto flex h-[68px] max-w-7xl items-center justify-between px-4 sm:px-6">
        <div className="flex min-w-0 items-center gap-3">
          <Link to="/" className="flex shrink-0 items-center gap-3" aria-label="ChatioHub 首页">
            <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-950 text-lg font-bold text-white">C</span>
            <span className="text-xl font-semibold text-slate-900">ChatioHub</span>
          </Link>
          {variant === "lab" && (
            <>
              <span className="hidden h-5 w-px bg-slate-200 sm:block" aria-hidden="true" />
              <span className="hidden truncate text-sm font-medium text-slate-500 sm:block">组件测试</span>
            </>
          )}
        </div>

        <nav className="flex items-center gap-5 text-sm sm:gap-8" aria-label={variant === "landing" ? "首页导航" : "Lab 导航"}>
          {variant === "landing" ? (
            <>
              <a href="#features" className="hidden text-slate-600 transition-colors hover:text-slate-900 sm:inline">功能</a>
              <a href="#demo" className="hidden text-slate-600 transition-colors hover:text-slate-900 sm:inline">演示</a>
              <Link to="/lab/widget" className="text-slate-600 transition-colors hover:text-slate-900">Widget Lab</Link>
            </>
          ) : (
            <>
              <Link to="/" className="text-slate-600 transition-colors hover:text-slate-900">首页</Link>
              <span className="hidden font-medium text-slate-950 sm:inline" aria-current="page">Widget Lab</span>
            </>
          )}
          <a href="https://github.com/suuuuuu-1/chatio-hub" target="_blank" rel="noreferrer" className="text-slate-600 transition-colors hover:text-slate-900">GitHub</a>
        </nav>
      </div>
    </header>
  );
}
