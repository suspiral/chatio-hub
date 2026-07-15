import { Bot, MessageSquare, PackageCheck } from "lucide-react";

const features = [
  { icon: PackageCheck, title: "即插即用", description: "复制嵌入代码，即可把客服入口添加到网站。" },
  { icon: MessageSquare, title: "统一会话", description: "在后台查看访客消息、AI 回复和人工接管记录。" },
  { icon: Bot, title: "AI 回复", description: "连接知识库与模型，为常见问题自动生成回答。" },
];

export function Features() {
  return (
    <section id="features" className="bg-white px-4 py-20 sm:px-6">
      <div className="mx-auto max-w-6xl">
        <div className="mb-14 text-center">
          <h2 className="mb-4 text-3xl font-bold text-slate-900">核心功能</h2>
          <p className="text-lg text-slate-600">网站客服需要的基础能力</p>
        </div>

        <div className="grid gap-6 md:grid-cols-3">
          {features.map(({ icon: Icon, title, description }) => (
            <article key={title} className="rounded-lg border border-slate-200 bg-white p-7 transition-colors hover:border-slate-300">
              <span className="mb-5 flex h-11 w-11 items-center justify-center rounded-lg bg-slate-100 text-slate-700"><Icon className="h-5 w-5" strokeWidth={1.8} /></span>
              <h3 className="mb-2 text-xl font-semibold text-slate-900">{title}</h3>
              <p className="leading-7 text-slate-600">{description}</p>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
