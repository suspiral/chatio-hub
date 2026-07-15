import { Check, Clipboard, MessageCircle } from "lucide-react";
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
    <section id="demo" className="bg-gradient-to-br from-slate-50 via-slate-100 to-slate-50 px-4 py-20 sm:px-6">
      <div className="mx-auto max-w-4xl text-center">
        <h2 className="mb-4 text-3xl font-bold text-slate-900">体验实时效果</h2>
        <p className="mb-10 text-lg text-slate-600">页面右下角运行的就是实际嵌入组件。</p>

        <div className="flex min-h-72 items-center justify-center rounded-lg border-2 border-dashed border-slate-300 bg-white/60 px-6">
          <div>
            <span className="mx-auto mb-5 flex h-14 w-14 items-center justify-center rounded-lg bg-slate-100 text-slate-600"><MessageCircle className="h-7 w-7" strokeWidth={1.8} /></span>
            <p className="font-medium text-slate-700">Widget 已加载</p>
            <p className="mt-2 text-sm text-slate-500">点击按钮开始一段真实对话</p>
            <button type="button" onClick={requestLandingWidgetOpen} className="mt-6 rounded-lg bg-slate-950 px-5 py-2.5 text-sm font-medium text-white transition-colors hover:bg-slate-800">打开在线客服</button>
          </div>
        </div>

        <div className="mt-10 overflow-hidden rounded-lg bg-slate-900 text-left">
          <div className="flex items-center justify-between border-b border-white/10 px-5 py-3">
            <span className="text-xs text-slate-400">index.html</span>
            <button type="button" onClick={copyCode} className="inline-flex items-center gap-1.5 rounded-md px-2 py-1 text-xs text-slate-300 hover:bg-white/10" aria-live="polite">
              {copied ? <Check className="h-3.5 w-3.5" /> : <Clipboard className="h-3.5 w-3.5" />}
              {copied ? "已复制" : "复制"}
            </button>
          </div>
          <pre className="overflow-x-auto p-5 text-sm leading-7 text-slate-200"><code>{embedCode}</code></pre>
        </div>
      </div>
    </section>
  );
}
