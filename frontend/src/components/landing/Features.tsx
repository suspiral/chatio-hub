export function Features() {
  const features = [
    {
      icon: "📦",
      title: "即插即用",
      description: "一行代码嵌入你的网站，无需复杂配置",
      color: "blue",
    },
    {
      icon: "💬",
      title: "多渠道支持",
      description: "统一管理 Web、微信等多个渠道的客服消息",
      color: "purple",
    },
    {
      icon: "🤖",
      title: "AI 驱动",
      description: "集成大语言模型，提供智能问答和自动回复",
      color: "green",
    },
  ];

  const colorClasses = {
    blue: "bg-blue-50",
    purple: "bg-purple-50",
    green: "bg-green-50",
  };

  return (
    <section id="features" className="py-20 px-6 bg-white">
      <div className="mx-auto max-w-6xl">
        {/* 标题 */}
        <div className="text-center mb-16">
          <h2 className="text-3xl font-bold text-slate-900 mb-4">核心功能</h2>
          <p className="text-lg text-slate-600">
            现代化的 AI 客服解决方案
          </p>
        </div>

        {/* 功能卡片 */}
        <div className="grid md:grid-cols-3 gap-8">
          {features.map((feature, index) => (
            <div
              key={index}
              className="p-8 rounded-xl border border-slate-200 bg-white hover:shadow-lg hover:-translate-y-1 transition-all duration-200 cursor-default"
            >
              <div
                className={`h-12 w-12 rounded-lg ${
                  colorClasses[feature.color as keyof typeof colorClasses]
                } flex items-center justify-center text-2xl mb-4`}
              >
                {feature.icon}
              </div>
              <h3 className="text-xl font-semibold text-slate-900 mb-2">
                {feature.title}
              </h3>
              <p className="text-slate-600">{feature.description}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
