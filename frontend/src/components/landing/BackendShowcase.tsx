import { Activity, BookOpen, MessagesSquare } from "lucide-react";
import { ReasoningTrace } from "../ReasoningTrace";
import type { ReasoningTrace as ReasoningTraceType } from "../../types/reasoning";

const sampleTrace: ReasoningTraceType = {
  total_time_ms: 684,
  steps: [
    { type: "intent", timestamp: "", title: "识别问题", content: "访客正在询问知识库接入能力", duration_ms: 36 },
    { type: "memory", timestamp: "", title: "检索产品资料", content: "命中知识库配置与混合检索文档", duration_ms: 214 },
    { type: "tool", timestamp: "", title: "检查站点配置", content: "确认该站点已启用知识库问答", duration_ms: 118, data: { status: "success" } },
    { type: "generate", timestamp: "", title: "生成回复", content: "整理答案并保留可追溯来源", duration_ms: 316 },
  ],
};

const adminCapabilities = [
  { icon: MessagesSquare, title: "会话管理", text: "查看消息、访客状态与人工接管记录。" },
  { icon: Activity, title: "推理追踪", text: "定位检索、工具调用与生成阶段。" },
  { icon: BookOpen, title: "知识库", text: "维护用于客服回答的产品资料。" },
];

export function BackendShowcase() {
  return (
    <section className="border-b border-[var(--landing-line)] bg-[var(--landing-surface)] px-4 py-20 sm:px-6 lg:px-8 lg:py-24">
      <div className="mx-auto grid max-w-7xl gap-10 lg:grid-cols-12 lg:items-center">
        <div className="lg:col-span-5">
          <h2 className="text-3xl font-bold tracking-[-0.045em] text-[var(--landing-text)] sm:text-4xl">回答背后的过程，也能被检查</h2>
          <p className="mt-4 max-w-[54ch] leading-7 text-[var(--landing-muted)]">后台保留真实会话和推理链路，出现错误时可以定位到检索、工具或模型阶段。</p>
          <div className="mt-9 space-y-6">
            {adminCapabilities.map(({ icon: Icon, title, text }) => (
              <div key={title} className="grid grid-cols-[28px_1fr] gap-4">
                <Icon className="mt-0.5 h-5 w-5 text-[var(--landing-accent)]" strokeWidth={1.7} />
                <div><h3 className="font-bold text-[var(--landing-text)]">{title}</h3><p className="mt-1 text-sm leading-6 text-[var(--landing-muted)]">{text}</p></div>
              </div>
            ))}
          </div>
        </div>

        <div className="rounded-[16px] border border-[var(--landing-line)] bg-[#f8fafc] p-4 shadow-[0_24px_60px_rgba(16,35,64,0.10)] sm:p-6 lg:col-span-7">
          <div className="mb-4 flex items-center justify-between text-xs text-slate-500"><span className="font-semibold text-slate-800">实际推理追踪组件</span><span>示例会话</span></div>
          <ReasoningTrace trace={sampleTrace} defaultExpanded />
        </div>
      </div>
    </section>
  );
}
