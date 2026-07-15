import { Link } from "react-router-dom";

export function Footer() {
  return (
    <footer className="border-t border-slate-200 bg-white">
      <div className="mx-auto max-w-7xl px-4 py-10 sm:px-6">
        <div className="flex flex-col items-center justify-between gap-6 md:flex-row">
          <div className="flex items-center gap-3">
            <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-slate-950 text-sm font-bold text-white">C</span>
            <div><p className="font-semibold text-slate-900">ChatioHub</p><p className="text-sm text-slate-500">AI Support Hub</p></div>
          </div>

          <nav className="flex flex-wrap items-center justify-center gap-6 text-sm text-slate-600" aria-label="页脚导航">
            <a href="#features" className="hover:text-slate-900">功能</a>
            <a href="#demo" className="hover:text-slate-900">演示</a>
            <Link to="/lab/widget" className="hover:text-slate-900">Widget Lab</Link>
            <a href="https://github.com/suuuuuu-1/chatio-hub" target="_blank" rel="noreferrer" className="hover:text-slate-900">GitHub</a>
          </nav>
        </div>
        <p className="mt-8 border-t border-slate-200 pt-8 text-center text-sm text-slate-500">© {new Date().getFullYear()} ChatioHub</p>
      </div>
    </footer>
  );
}
