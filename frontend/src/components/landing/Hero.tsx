import { ArrowRight, MessageCircle } from "lucide-react";
import { Link } from "react-router-dom";
import { requestLandingWidgetOpen } from "./LandingWidget";

export function Hero() {
  return (
    <section className="relative min-h-[calc(100dvh-68px)] border-b border-[var(--landing-line)]">
      <div className="landing-grid pointer-events-none absolute inset-0" aria-hidden="true" />
      <div className="relative mx-auto grid min-h-[calc(100dvh-68px)] max-w-7xl items-center gap-10 px-4 py-12 sm:px-6 lg:grid-cols-12 lg:px-8 lg:py-16">
        <div className="landing-reveal lg:col-span-5">
          <p className="mb-5 font-mono text-xs font-semibold tracking-[0.16em] text-[var(--landing-accent)]">
            OPEN SOURCE AI SUPPORT
          </p>
          <h1 className="max-w-[720px] text-4xl font-bold leading-[1.04] tracking-[-0.055em] text-[var(--landing-text)] sm:text-5xl lg:text-[58px]">
            让网站先由 AI 接住每一次咨询
          </h1>
          <p className="mt-6 max-w-[54ch] text-base leading-7 text-[var(--landing-muted)] sm:text-lg">
            一行接入 Widget，把知识库、工具调用和人工接管带进网站。
          </p>
          <div className="mt-8 flex flex-col gap-3 sm:flex-row">
            <button
              type="button"
              onClick={requestLandingWidgetOpen}
              className="inline-flex h-12 items-center justify-center gap-2 whitespace-nowrap rounded-[10px] bg-[var(--landing-accent)] px-5 text-sm font-bold text-white shadow-[0_14px_30px_color-mix(in_srgb,var(--landing-accent)_24%,transparent)] transition hover:-translate-y-px hover:bg-[var(--landing-accent-hover)] active:translate-y-0"
            >
              <MessageCircle className="h-4 w-4" strokeWidth={2} />
              打开在线客服
            </button>
            <Link
              to="/admin"
              className="inline-flex h-12 items-center justify-center gap-2 whitespace-nowrap rounded-[10px] border border-[var(--landing-line)] bg-[var(--landing-surface)] px-5 text-sm font-bold text-[var(--landing-text)] transition hover:-translate-y-px hover:border-[var(--landing-accent)] active:translate-y-0"
            >
              体验管理后台
              <ArrowRight className="h-4 w-4" strokeWidth={2} />
            </Link>
          </div>
        </div>

        <div className="landing-reveal min-w-0 lg:col-span-7" style={{ animationDelay: "120ms" }}>
          <div className="overflow-hidden rounded-[16px] border border-[var(--landing-line)] bg-[var(--landing-surface)] p-2 shadow-[0_28px_80px_color-mix(in_srgb,var(--landing-text)_12%,transparent)] sm:p-3">
            <div className="mb-2 flex items-center justify-between px-2 py-1 text-xs text-[var(--landing-muted)]">
              <span className="font-semibold text-[var(--landing-text)]">真实 Widget 预览</span>
              <span>独立客户网站环境</span>
            </div>
            <iframe
              src="/examples/widget-sandbox.html?scenario=default&launcherStyle=pill&autoOpen=1&primaryColor=%230066ff"
              title="ChatioHub 真实 Widget 预览"
              className="h-[500px] w-full rounded-[12px] border border-[var(--landing-line)] bg-white sm:h-[530px]"
            />
          </div>
        </div>
      </div>
    </section>
  );
}
