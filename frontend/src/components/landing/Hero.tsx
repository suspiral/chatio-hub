import { Link } from "react-router-dom";
import { requestLandingWidgetOpen } from "./LandingWidget";

export function Hero() {
  return (
    <section className="bg-grid-slate-100 px-4 py-20 sm:px-6 sm:py-24">
      <div className="mx-auto max-w-4xl text-center">
        <div className="animate-fade-in mb-8 inline-flex items-center rounded-full border border-slate-200 bg-slate-100 px-4 py-1.5 text-sm text-slate-700">
          Open Source AI Support Hub
        </div>

        <h1 className="animate-fade-in-up mb-6 text-5xl font-bold tracking-tight text-slate-900 sm:text-6xl">ChatioHub</h1>
        <p className="animate-fade-in-up animation-delay-100 mb-4 text-xl text-slate-600 sm:text-2xl">Web Widget first, multi-channel ready</p>
        <p className="animate-fade-in-up animation-delay-200 mx-auto mb-10 max-w-2xl text-lg leading-8 text-slate-500 sm:text-xl">为网站提供智能客服支持，一段脚本即可接入。</p>

        <div className="animate-fade-in-up animation-delay-300 flex flex-col items-center justify-center gap-3 sm:flex-row">
          <Link to="/admin" className="inline-flex h-12 items-center justify-center whitespace-nowrap rounded-lg bg-slate-950 px-6 text-sm font-medium text-white shadow-sm transition-colors hover:bg-slate-800 active:translate-y-px">体验管理后台</Link>
          <button type="button" onClick={requestLandingWidgetOpen} className="inline-flex h-12 items-center justify-center whitespace-nowrap rounded-lg border border-slate-300 bg-white px-6 text-sm font-medium text-slate-700 transition-colors hover:bg-slate-50 active:translate-y-px">打开在线客服</button>
        </div>
      </div>
    </section>
  );
}
