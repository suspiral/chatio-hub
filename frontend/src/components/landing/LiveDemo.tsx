import { Check, Clipboard, MessageCircle, TerminalSquare } from "lucide-react";
import { useEffect, useState } from "react";
import { requestLandingWidgetOpen } from "./LandingWidget";

const embedCode = `<script>
  window.ChatioHub = {
    siteKey: "your-site-key",
    apiBase: "https://api.your-domain.com"
  };
</script>
<script async src="https://cdn.your-domain.com/widget.js"></script>`;

export function LiveDemo() {
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), 1800);
    return () => window.clearTimeout(timer);
  }, [copied]);

  const copyCode = async () => {
    await navigator.clipboard.writeText(embedCode);
    setCopied(true);
  };

  return (
    <section id="demo" className="border-b border-[var(--landing-line)] px-4 py-20 sm:px-6 lg:px-8 lg:py-24">
      <div className="mx-auto grid max-w-7xl gap-10 lg:grid-cols-12 lg:items-center">
        <div className="lg:col-span-5">
          <MessageCircle className="h-8 w-8 text-[var(--landing-accent)]" strokeWidth={1.7} />
          <h2 className="mt-8 text-3xl font-bold tracking-[-0.045em] text-[var(--landing-text)] sm:text-4xl">现在就能打开，不是占位演示</h2>
          <p className="mt-4 max-w-[52ch] leading-7 text-[var(--landing-muted)]">页面右下角运行的就是客户实际嵌入的脚本。发送消息、断线提示和实时回复使用同一套代码。</p>
          <button
            type="button"
            onClick={requestLandingWidgetOpen}
            className="mt-8 inline-flex h-11 items-center gap-2 whitespace-nowrap rounded-[10px] bg-[var(--landing-accent)] px-5 text-sm font-bold text-white transition hover:-translate-y-px hover:bg-[var(--landing-accent-hover)] active:translate-y-0"
          >
            打开在线客服
            <MessageCircle className="h-4 w-4" strokeWidth={2} />
          </button>
        </div>

        <div className="overflow-hidden rounded-[16px] border border-[var(--landing-line)] bg-[#0d1524] lg:col-span-7">
          <div className="flex min-h-12 items-center justify-between border-b border-white/10 px-5">
            <span className="flex items-center gap-2 text-xs font-semibold text-slate-300"><TerminalSquare className="h-4 w-4" />Embed</span>
            <button
              type="button"
              onClick={copyCode}
              className="inline-flex h-8 items-center gap-2 rounded-[8px] border border-white/15 px-3 text-xs font-semibold text-white transition hover:bg-white/10"
              aria-live="polite"
            >
              {copied ? <Check className="h-3.5 w-3.5" /> : <Clipboard className="h-3.5 w-3.5" />}
              {copied ? "已复制" : "复制代码"}
            </button>
          </div>
          <pre className="overflow-x-auto p-5 text-[13px] leading-7 text-[#b9d3ff] sm:p-7"><code>{embedCode}</code></pre>
        </div>
      </div>
    </section>
  );
}
