import { BrainCircuit, Database, MessageSquareMore, PlugZap, SearchCheck, Wrench } from "lucide-react";

const majorCapabilities = [
  {
    icon: SearchCheck,
    title: "Hybrid RAG",
    description: "向量检索与 BM25 同时召回，经过重排后生成带来源的回答。",
    facts: ["Vector + BM25", "Rerank", "引用溯源"],
    className: "lg:col-span-7 bg-[var(--landing-surface-strong)]",
  },
  {
    icon: MessageSquareMore,
    title: "实时对话与人工接管",
    description: "WebSocket 推送新消息，AI 先响应，必要时让人工客服继续会话。",
    facts: ["实时消息", "会话历史", "人工接管"],
    className: "lg:col-span-5 bg-[var(--landing-surface)]",
  },
];

const supportingCapabilities = [
  { icon: PlugZap, title: "多 Provider", description: "OpenAI、DeepSeek 与兼容接口统一配置。" },
  { icon: BrainCircuit, title: "推理追踪", description: "检查意图、检索、工具与生成链路。" },
  { icon: Database, title: "长期记忆", description: "把知识与会话上下文持续用于回答。" },
  { icon: Wrench, title: "工具调用", description: "让 Agent 调用业务函数完成实际操作。" },
];

export function Capabilities() {
  return (
    <section id="capabilities" className="border-b border-[var(--landing-line)] px-4 py-20 sm:px-6 lg:px-8 lg:py-24">
      <div className="mx-auto max-w-7xl">
        <div className="max-w-2xl">
          <h2 className="text-3xl font-bold tracking-[-0.045em] text-[var(--landing-text)] sm:text-4xl">不是聊天气泡，是完整的支持链路</h2>
          <p className="mt-4 max-w-[60ch] leading-7 text-[var(--landing-muted)]">从检索、生成到接管，每一步都能在同一个后台配置和检查。</p>
        </div>

        <div className="mt-12 grid gap-4 lg:grid-cols-12">
          {majorCapabilities.map(({ icon: Icon, title, description, facts, className }) => (
            <article key={title} className={`min-h-[310px] rounded-[16px] border border-[var(--landing-line)] p-7 sm:p-8 ${className}`}>
              <Icon className="h-8 w-8 text-[var(--landing-accent)]" strokeWidth={1.7} />
              <h3 className="mt-16 text-2xl font-bold tracking-[-0.035em] text-[var(--landing-text)]">{title}</h3>
              <p className="mt-3 max-w-[52ch] leading-7 text-[var(--landing-muted)]">{description}</p>
              <div className="mt-7 flex flex-wrap gap-x-5 gap-y-2 border-t border-[var(--landing-line)] pt-5 font-mono text-xs font-semibold text-[var(--landing-text)]">
                {facts.map((fact) => <span key={fact}>{fact}</span>)}
              </div>
            </article>
          ))}
        </div>

        <div className="mt-5 grid gap-5 border-t border-[var(--landing-line)] pt-8 sm:grid-cols-2 lg:grid-cols-4">
          {supportingCapabilities.map(({ icon: Icon, title, description }) => (
            <article key={title} className="min-h-[180px] py-2 pr-5">
              <Icon className="h-6 w-6 text-[var(--landing-accent)]" strokeWidth={1.7} />
              <h3 className="mt-8 text-base font-bold text-[var(--landing-text)]">{title}</h3>
              <p className="mt-2 text-sm leading-6 text-[var(--landing-muted)]">{description}</p>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
