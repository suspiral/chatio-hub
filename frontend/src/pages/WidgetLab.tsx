import { useEffect, useMemo, useRef, useState } from "react";
import { Check, Clipboard, ExternalLink, Monitor, RefreshCw, Smartphone, Tablet, Trash2 } from "lucide-react";
import { API_BASE } from "../api";
import { Header } from "../components/landing/Header";

type Viewport = "desktop" | "tablet" | "mobile";

type LabConfig = {
  theme: "light" | "dark";
  language: "zh" | "en";
  launcherStyle: "pill" | "circle" | "bubble" | "circle-with-text";
  position: "bottom-right" | "bottom-left";
  primaryColor: string;
  mockScenario: "default" | "long" | "generating" | "offline" | "handoff" | "live";
};

type SandboxEvent = { id: number; time: string; status: string };

const viewportWidths: Record<Viewport, string> = {
  desktop: "100%",
  tablet: "768px",
  mobile: "390px",
};

const initialConfig: LabConfig = {
  theme: "light",
  language: "zh",
  launcherStyle: "pill",
  position: "bottom-right",
  primaryColor: "#0066ff",
  mockScenario: "default",
};

const viewportOptions: Array<{ value: Viewport; label: string; icon: typeof Monitor }> = [
  { value: "desktop", label: "桌面", icon: Monitor },
  { value: "tablet", label: "平板", icon: Tablet },
  { value: "mobile", label: "手机", icon: Smartphone },
];

export default function WidgetLab() {
  const iframeRef = useRef<HTMLIFrameElement>(null);
  const eventId = useRef(0);
  const [config, setConfig] = useState<LabConfig>(initialConfig);
  const [viewport, setViewport] = useState<Viewport>("desktop");
  const [events, setEvents] = useState<SandboxEvent[]>([]);
  const [copied, setCopied] = useState(false);
  const widgetScriptUrl = `${window.location.origin}/widget.js?v=0.1.1`;

  const embedCode = useMemo(() => `<script>
  window.ChatioHub = {
    siteKey: "site_demo",
    apiBase: "${API_BASE}",
    language: "${config.language}",
    launcherStyle: "${config.launcherStyle}",
    primaryColor: "${config.primaryColor}",
    position: "${config.position}"
  };
</script>
<script async src="${widgetScriptUrl}"></script>`, [config, widgetScriptUrl]);

  useEffect(() => {
    const onMessage = (event: MessageEvent) => {
      if (event.origin !== window.location.origin || event.data?.type !== "chatio:sandbox-event") return;
      eventId.current += 1;
      setEvents((items) => [{ id: eventId.current, time: new Date().toLocaleTimeString(), status: event.data.status }, ...items].slice(0, 30));
    };
    window.addEventListener("message", onMessage);
    return () => window.removeEventListener("message", onMessage);
  }, []);

  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), 1600);
    return () => window.clearTimeout(timer);
  }, [copied]);

  const applyConfig = () => {
    iframeRef.current?.contentWindow?.postMessage({ type: "chatio:sandbox-configure", config }, window.location.origin);
  };

  const copyCode = async () => {
    await navigator.clipboard.writeText(embedCode);
    setCopied(true);
  };

  return (
    <div className="min-h-[100dvh] bg-gradient-to-br from-slate-50 via-slate-100 to-slate-50 text-slate-950">
      <Header variant="lab" />

      <main className="mx-auto max-w-7xl px-4 pb-10 pt-8 sm:px-6 sm:pb-14 sm:pt-10">
        <header className="max-w-2xl">
          <h1 className="text-3xl font-semibold tracking-tight text-slate-950 sm:text-4xl">Widget 组件测试</h1>
          <p className="mt-3 text-sm leading-6 text-slate-600 sm:text-base">在隔离页面中验证主题、启动器、断线和人工接管状态。</p>
        </header>

        <div className="mt-8 grid min-w-0 items-start gap-4 xl:grid-cols-[260px_minmax(0,1fr)_300px]">
          <aside className="min-w-0 rounded-lg border border-slate-200 bg-white p-5 xl:sticky xl:top-[92px]">
            <div className="border-b border-slate-100 pb-4">
              <h2 className="text-sm font-semibold text-slate-950">组件配置</h2>
              <p className="mt-1 text-xs leading-5 text-slate-500">选择测试状态，然后应用到预览。</p>
            </div>
            <div className="mt-5 space-y-5">
              <Field label="测试场景">
                <select value={config.mockScenario} onChange={(e) => setConfig({ ...config, mockScenario: e.target.value as LabConfig["mockScenario"] })} className="lab-input">
                  <option value="default">默认对话</option>
                  <option value="long">长消息</option>
                  <option value="generating">AI 生成中</option>
                  <option value="offline">后端断线</option>
                  <option value="handoff">人工接管</option>
                  <option value="live">真实后端</option>
                </select>
              </Field>
              <Field label="启动器样式">
                <select value={config.launcherStyle} onChange={(e) => setConfig({ ...config, launcherStyle: e.target.value as LabConfig["launcherStyle"] })} className="lab-input">
                  <option value="pill">胶囊</option>
                  <option value="circle">圆形</option>
                  <option value="bubble">气泡</option>
                  <option value="circle-with-text">环形文字</option>
                </select>
              </Field>
              <div className="grid min-w-0 grid-cols-2 gap-3">
                <Field label="主题"><select value={config.theme} onChange={(e) => setConfig({ ...config, theme: e.target.value as LabConfig["theme"] })} className="lab-input"><option value="light">浅色</option><option value="dark">深色</option></select></Field>
                <Field label="语言"><select value={config.language} onChange={(e) => setConfig({ ...config, language: e.target.value as LabConfig["language"] })} className="lab-input"><option value="zh">中文</option><option value="en">English</option></select></Field>
              </div>
              <Field label="位置"><select value={config.position} onChange={(e) => setConfig({ ...config, position: e.target.value as LabConfig["position"] })} className="lab-input"><option value="bottom-right">右下角</option><option value="bottom-left">左下角</option></select></Field>
              <Field label="主色">
                <div className="flex gap-2">
                  <input type="color" value={config.primaryColor} onChange={(e) => setConfig({ ...config, primaryColor: e.target.value })} className="h-10 w-12 rounded-lg border border-slate-200 bg-white p-1" />
                  <input value={config.primaryColor} onChange={(e) => setConfig({ ...config, primaryColor: e.target.value })} className="lab-input min-w-0 flex-1 font-mono" />
                </div>
              </Field>
              <button type="button" onClick={applyConfig} className="inline-flex h-10 w-full items-center justify-center gap-2 whitespace-nowrap rounded-lg bg-slate-950 px-4 text-sm font-medium text-white transition-colors hover:bg-slate-800 active:translate-y-px"><RefreshCw className="h-4 w-4" />应用配置</button>
            </div>
          </aside>

          <section className="min-w-0 overflow-hidden rounded-lg border border-slate-200 bg-white">
            <div className="flex flex-col gap-3 border-b border-slate-200 px-4 py-4 sm:flex-row sm:items-center sm:justify-between">
              <div>
                <h2 className="text-sm font-semibold text-slate-950">预览环境</h2>
                <p className="mt-1 text-xs text-slate-500">真实 iframe 加载生产版 widget.js</p>
              </div>
              <div className="flex w-fit rounded-lg border border-slate-200 bg-slate-50 p-1" aria-label="预览宽度">
                {viewportOptions.map(({ value, label, icon: Icon }) => (
                  <button
                    key={value}
                    type="button"
                    onClick={() => setViewport(value)}
                    aria-pressed={viewport === value}
                    className={`inline-flex h-8 items-center gap-1.5 whitespace-nowrap rounded-md px-2.5 text-xs font-medium transition-colors ${viewport === value ? "bg-slate-950 text-white" : "text-slate-500 hover:bg-white hover:text-slate-800"}`}
                  >
                    <Icon className="h-3.5 w-3.5" />{label}
                  </button>
                ))}
              </div>
            </div>
            <div className="flex min-h-[680px] justify-center overflow-auto bg-slate-100 p-3 sm:p-4">
              <iframe ref={iframeRef} src="/examples/widget-sandbox.html?scenario=default&autoOpen=1" title="Widget Lab Sandbox" style={{ width: viewportWidths[viewport] }} className="h-[650px] max-w-full shrink-0 rounded-lg border border-slate-300 bg-white transition-[width] duration-200 motion-reduce:transition-none" />
            </div>
          </section>

          <aside className="min-w-0 space-y-4 xl:sticky xl:top-[92px]">
            <section className="rounded-lg border border-slate-200 bg-white p-5">
              <div className="flex items-center justify-between gap-3">
                <div>
                  <h2 className="text-sm font-semibold text-slate-950">嵌入代码</h2>
                  <p className="mt-1 text-xs text-slate-500">与当前外观配置同步</p>
                </div>
                <button type="button" onClick={copyCode} className="inline-flex h-8 items-center gap-1.5 whitespace-nowrap rounded-md border border-slate-200 bg-white px-2.5 text-xs font-medium text-slate-600 transition-colors hover:bg-slate-50 active:translate-y-px" aria-live="polite">{copied ? <Check className="h-3.5 w-3.5" /> : <Clipboard className="h-3.5 w-3.5" />}{copied ? "已复制" : "复制"}</button>
              </div>
              <pre className="mt-4 max-h-72 overflow-auto rounded-lg bg-slate-950 p-4 text-[11px] leading-5 text-blue-200"><code>{embedCode}</code></pre>
              <a href="/examples/widget-sandbox.html" target="_blank" rel="noreferrer" className="mt-3 inline-flex items-center gap-1.5 text-xs font-medium text-blue-600 transition-colors hover:text-blue-700">独立打开 Sandbox<ExternalLink className="h-3.5 w-3.5" /></a>
            </section>

            <section className="rounded-lg border border-slate-200 bg-white p-5">
              <div className="flex items-center justify-between gap-3">
                <div>
                  <h2 className="text-sm font-semibold text-slate-950">事件记录</h2>
                  <p className="mt-1 text-xs text-slate-500">最近 {events.length} 条生命周期事件</p>
                </div>
                <button type="button" onClick={() => setEvents([])} className="flex h-8 w-8 items-center justify-center rounded-md text-slate-400 transition-colors hover:bg-slate-50 hover:text-slate-700" aria-label="清空事件"><Trash2 className="h-4 w-4" /></button>
              </div>
              <div className="mt-4 max-h-64 overflow-auto font-mono text-[11px]">
                {events.length === 0 ? (
                  <p className="rounded-lg bg-slate-50 p-3 font-sans text-xs leading-5 text-slate-500">加载或应用配置后，这里会显示 mounted、opened、socket 等事件。</p>
                ) : (
                  <div className="space-y-2">
                    {events.map((event) => (
                      <div key={event.id} className="grid grid-cols-[64px_1fr] gap-2 border-b border-slate-100 pb-2 last:border-b-0 last:pb-0">
                        <span className="text-slate-400">{event.time}</span>
                        <span className="break-all text-slate-700">{event.status}</span>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </section>
          </aside>
        </div>
      </main>
    </div>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return <label className="block min-w-0"><span className="mb-2 block text-xs font-semibold text-slate-600">{label}</span>{children}</label>;
}
