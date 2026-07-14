import { Bot, ChevronRight, Database, MessageCircle, UserRoundCheck, Wrench } from "lucide-react";

const steps = [
  { icon: MessageCircle, title: "接收咨询", text: "Widget 建立访客会话" },
  { icon: Bot, title: "识别意图", text: "Agent 判断任务与上下文" },
  { icon: Database, title: "检索知识", text: "RAG 找到可信内容" },
  { icon: Wrench, title: "调用工具", text: "需要时执行业务函数" },
  { icon: UserRoundCheck, title: "回复或接管", text: "AI 回答，人工可继续" },
];

export function Workflow() {
  return (
    <section id="workflow" className="border-b border-[var(--landing-line)] bg-[var(--landing-surface)] px-4 py-20 sm:px-6 lg:px-8 lg:py-24">
      <div className="mx-auto max-w-7xl">
        <h2 className="max-w-2xl text-3xl font-bold tracking-[-0.045em] text-[var(--landing-text)] sm:text-4xl">一条清晰的客服工作流</h2>
        <div className="mt-12 grid gap-0 md:grid-cols-5">
          {steps.map(({ icon: Icon, title, text }, index) => (
            <div key={title} className="relative border-t border-[var(--landing-line)] py-6 md:min-h-[220px] md:border-l md:border-t-0 md:px-5 md:py-3 first:md:border-l-0 first:md:pl-0">
              <Icon className="h-6 w-6 text-[var(--landing-accent)]" strokeWidth={1.7} />
              <h3 className="mt-10 text-base font-bold text-[var(--landing-text)]">{title}</h3>
              <p className="mt-2 text-sm leading-6 text-[var(--landing-muted)]">{text}</p>
              {index < steps.length - 1 && <ChevronRight className="absolute -right-3 top-2 hidden h-5 w-5 bg-[var(--landing-surface)] text-[var(--landing-line)] md:block" strokeWidth={1.5} />}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
