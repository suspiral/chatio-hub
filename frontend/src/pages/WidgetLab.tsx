import { useEffect, useMemo, useRef, useState } from "react";
import { Check, Clipboard, ExternalLink, GitFork, Home, Monitor, PanelLeft, RefreshCw, Smartphone, Tablet, Trash2 } from "lucide-react";
import { API_BASE } from "../api";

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
  const widgetScriptUrl = `${window.location.origin}/widget.js?v=0.1.0`;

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
    <div className="min-h-[100dvh] bg-[#eef2f7] text-slate-950">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex min-h-16 max-w-[1600px] items-center justify-between gap-4 px-4 sm:px-6">
          <div className="flex min-w-0 items-center gap-3">
            <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-[10px] bg-blue-600 text-white"><PanelLeft className="h-5 w-5" /></span>
            <div className="min-w-0"><h1 className="truncate text-sm font-bold">Widget Lab</h1><p className="truncate text-xs text-slate-500">生产脚本的独立验证环境</p></div>
          </div>
          <nav className="flex items-center gap-2" aria-label="Lab 导航">
            <a href="/" className="inline-flex h-9 items-center gap-2 rounded-[9px] border border-slate-200 bg-white px-3 text-sm font-semibold text-slate-700 hover:bg-slate-50"><Home className="h-4 w-4" /><span className="hidden sm:inline">首页</span></a>
            <a href="https://github.com/suuuuuu-1/chatio-hub" target="_blank" rel="noreferrer" className="inline-flex h-9 items-center gap-2 rounded-[9px] border border-slate-200 bg-white px-3 text-sm font-semibold text-slate-700 hover:bg-slate-50"><GitFork className="h-4 w-4" /><span className="hidden sm:inline">GitHub</span></a>
          </nav>
        </div>
      </header>

      <main className="mx-auto grid max-w-[1600px] gap-4 p-4 sm:p-6 xl:grid-cols-[280px_minmax(520px,1fr)_320px]">
        <aside className="rounded-[14px] border border-slate-200 bg-white p-5 shadow-sm">
          <div className="flex items-center justify-between"><h2 className="text-sm font-bold">控制面板</h2><RefreshCw className="h-4 w-4 text-slate-400" /></div>
          <div className="mt-6 space-y-5">
            <Field label="测试场景">
              <select value={config.mockScenario} onChange={(e) => setConfig({ ...config, mockScenario: e.target.value as LabConfig["mockScenario"] })} className="lab-input">
                <option value="default">默认对话</option><option value="long">长消息</option><option value="generating">AI 生成中</option><option value="offline">后端断线</option><option value="handoff">人工接管</option><option value="live">真实后端</option>
              </select>
            </Field>
            <Field label="启动器样式">
              <select value={config.launcherStyle} onChange={(e) => setConfig({ ...config, launcherStyle: e.target.value as LabConfig["launcherStyle"] })} className="lab-input">
                <option value="pill">胶囊</option><option value="circle">圆形</option><option value="bubble">气泡</option><option value="circle-with-text">环形文字</option>
              </select>
            </Field>
            <div className="grid grid-cols-2 gap-3">
              <Field label="主题"><select value={config.theme} onChange={(e) => setConfig({ ...config, theme: e.target.value as LabConfig["theme"] })} className="lab-input"><option value="light">浅色</option><option value="dark">深色</option></select></Field>
              <Field label="语言"><select value={config.language} onChange={(e) => setConfig({ ...config, language: e.target.value as LabConfig["language"] })} className="lab-input"><option value="zh">中文</option><option value="en">English</option></select></Field>
            </div>
            <Field label="位置"><select value={config.position} onChange={(e) => setConfig({ ...config, position: e.target.value as LabConfig["position"] })} className="lab-input"><option value="bottom-right">右下角</option><option value="bottom-left">左下角</option></select></Field>
            <Field label="主色"><div className="flex gap-2"><input type="color" value={config.primaryColor} onChange={(e) => setConfig({ ...config, primaryColor: e.target.value })} className="h-10 w-12 rounded-[8px] border border-slate-200 bg-white p-1" /><input value={config.primaryColor} onChange={(e) => setConfig({ ...config, primaryColor: e.target.value })} className="lab-input min-w-0 flex-1 font-mono" /></div></Field>
            <button type="button" onClick={applyConfig} className="inline-flex h-10 w-full items-center justify-center gap-2 rounded-[9px] bg-blue-600 px-4 text-sm font-bold text-white hover:bg-blue-700 active:translate-y-px"><RefreshCw className="h-4 w-4" />应用配置</button>
          </div>
        </aside>

        <section className="min-w-0 rounded-[14px] border border-slate-200 bg-white p-3 shadow-sm sm:p-4">
          <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div><h2 className="text-sm font-bold">真实 iframe 预览</h2><p className="mt-1 text-xs text-slate-500">加载 frontend/public/widget.js</p></div>
            <div className="flex rounded-[9px] bg-slate-100 p-1">
              {viewportOptions.map(({ value, label, icon: Icon }) => <button key={value} type="button" onClick={() => setViewport(value)} aria-pressed={viewport === value} className={`inline-flex h-8 items-center gap-1.5 rounded-[7px] px-2.5 text-xs font-semibold ${viewport === value ? "bg-white text-slate-900 shadow-sm" : "text-slate-500"}`}><Icon className="h-3.5 w-3.5" />{label}</button>)}
            </div>
          </div>
          <div className="flex min-h-[680px] justify-center overflow-auto rounded-[10px] bg-slate-200 p-3">
            <iframe ref={iframeRef} src="/examples/widget-sandbox.html?scenario=default&autoOpen=1" title="Widget Lab Sandbox" style={{ width: viewportWidths[viewport] }} className="h-[650px] max-w-full shrink-0 rounded-[8px] border border-slate-300 bg-white transition-[width] duration-200" />
          </div>
        </section>

        <aside className="space-y-4">
          <section className="rounded-[14px] border border-slate-200 bg-white p-5 shadow-sm">
            <div className="flex items-center justify-between"><h2 className="text-sm font-bold">嵌入配置</h2><button type="button" onClick={copyCode} className="inline-flex h-8 items-center gap-1.5 rounded-[8px] border border-slate-200 px-2.5 text-xs font-semibold text-slate-600 hover:bg-slate-50">{copied ? <Check className="h-3.5 w-3.5" /> : <Clipboard className="h-3.5 w-3.5" />}{copied ? "已复制" : "复制"}</button></div>
            <pre className="mt-4 max-h-72 overflow-auto rounded-[9px] bg-slate-950 p-4 text-[11px] leading-5 text-blue-200"><code>{embedCode}</code></pre>
            <a href="/examples/widget-sandbox.html" target="_blank" rel="noreferrer" className="mt-3 inline-flex items-center gap-1.5 text-xs font-semibold text-blue-600 hover:text-blue-700">独立打开 Sandbox<ExternalLink className="h-3.5 w-3.5" /></a>
          </section>
          <section className="rounded-[14px] border border-slate-200 bg-white p-5 shadow-sm">
            <div className="flex items-center justify-between"><h2 className="text-sm font-bold">生命周期事件</h2><button type="button" onClick={() => setEvents([])} className="text-slate-400 hover:text-slate-700" aria-label="清空事件"><Trash2 className="h-4 w-4" /></button></div>
            <div className="mt-4 max-h-64 space-y-2 overflow-auto font-mono text-[11px]">
              {events.length === 0 ? <p className="rounded-[8px] bg-slate-50 p-3 font-sans text-xs leading-5 text-slate-500">加载或应用配置后，这里会显示 mounted、opened、socket 等事件。</p> : events.map((event) => <div key={event.id} className="grid grid-cols-[64px_1fr] gap-2 border-b border-slate-100 pb-2"><span className="text-slate-400">{event.time}</span><span className="break-all text-slate-700">{event.status}</span></div>)}
            </div>
          </section>
        </aside>
      </main>
    </div>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return <label className="block"><span className="mb-2 block text-xs font-semibold text-slate-600">{label}</span>{children}</label>;
}
