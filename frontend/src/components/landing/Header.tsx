export function Header() {
  return (
    <header className="border-b border-slate-200 bg-white/80 backdrop-blur-sm sticky top-0 z-50">
      <div className="mx-auto max-w-7xl px-6 py-4 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="h-9 w-9 rounded-lg bg-gradient-to-br from-blue-500 to-blue-600 flex items-center justify-center">
            <span className="text-white text-lg font-bold">C</span>
          </div>
          <span className="text-xl font-semibold text-slate-900">ChatioHub</span>
        </div>

        <nav className="flex items-center gap-8">
          <a
            href="#features"
            className="text-slate-600 hover:text-slate-900 transition-colors"
          >
            功能
          </a>
          <a
            href="#demo"
            className="text-slate-600 hover:text-slate-900 transition-colors"
          >
            演示
          </a>
          <a
            href="https://github.com"
            target="_blank"
            rel="noopener noreferrer"
            className="text-slate-600 hover:text-slate-900 transition-colors"
          >
            GitHub
          </a>
        </nav>
      </div>
    </header>
  );
}
