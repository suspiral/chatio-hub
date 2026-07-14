import { GitFork, MessageSquareText } from "lucide-react";
import { Link } from "react-router-dom";

const repositoryUrl = "https://github.com/suuuuuu-1/chatio-hub";

export function Header() {
  return (
    <header className="sticky top-0 z-40 border-b border-[var(--landing-line)] bg-[color:color-mix(in_srgb,var(--landing-bg)_88%,transparent)] backdrop-blur-xl">
      <div className="mx-auto flex h-[68px] max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
        <Link to="/" className="flex items-center gap-3 text-[var(--landing-text)]" aria-label="ChatioHub 首页">
          <span className="flex h-9 w-9 items-center justify-center rounded-[10px] bg-[var(--landing-accent)] text-white">
            <MessageSquareText className="h-5 w-5" strokeWidth={2} />
          </span>
          <span className="text-[17px] font-bold tracking-[-0.03em]">ChatioHub</span>
        </Link>

        <nav className="hidden items-center gap-7 text-sm font-medium text-[var(--landing-muted)] md:flex" aria-label="首页导航">
          <a className="transition-colors hover:text-[var(--landing-text)]" href="#capabilities">产品能力</a>
          <a className="transition-colors hover:text-[var(--landing-text)]" href="#workflow">工作流程</a>
          <a className="transition-colors hover:text-[var(--landing-text)]" href="#demo">在线体验</a>
          <Link className="transition-colors hover:text-[var(--landing-text)]" to="/lab/widget">Widget Lab</Link>
        </nav>

        <a
          href={repositoryUrl}
          target="_blank"
          rel="noreferrer"
          className="inline-flex h-9 items-center gap-2 rounded-[10px] border border-[var(--landing-line)] bg-[var(--landing-surface)] px-3 text-sm font-semibold text-[var(--landing-text)] transition hover:-translate-y-px hover:border-[var(--landing-accent)] active:translate-y-0"
        >
          <GitFork className="h-4 w-4" strokeWidth={2} />
          <span className="hidden sm:inline">GitHub</span>
        </a>
      </div>
    </header>
  );
}
