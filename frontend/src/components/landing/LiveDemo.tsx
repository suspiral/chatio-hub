export function LiveDemo() {
  return (
    <section id="demo" className="py-20 px-6 bg-gradient-to-br from-slate-50 via-slate-100 to-slate-50">
      <div className="mx-auto max-w-4xl text-center">
        {/* 标题 */}
        <h2 className="text-3xl font-bold text-slate-900 mb-4">
          体验实时效果
        </h2>
        <p className="text-lg text-slate-600 mb-12">
          点击右下角的聊天图标，试试和 AI 客服对话
        </p>

        {/* Demo 区域 */}
        <div className="relative h-96 rounded-xl border-2 border-dashed border-slate-300 bg-white/50 backdrop-blur-sm flex items-center justify-center overflow-hidden">
          {/* 占位内容 */}
          <div className="text-center">
            <div className="inline-flex items-center justify-center h-16 w-16 rounded-full bg-slate-100 mb-4">
              <svg
                className="h-8 w-8 text-slate-400"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z"
                />
              </svg>
            </div>
            <p className="text-slate-500">Widget 演示即将上线</p>
            <p className="text-sm text-slate-400 mt-2">
              你的聊天组件将显示在这里
            </p>
          </div>

          {/* 装饰性元素 */}
          <div className="absolute top-4 right-4 h-3 w-3 rounded-full bg-green-500 animate-pulse" />
          <div className="absolute bottom-4 left-4 text-xs text-slate-400">
            Live Preview
          </div>
        </div>

        {/* 代码示例 */}
        <div className="mt-12 text-left">
          <div className="rounded-lg bg-slate-900 p-6 text-sm">
            <div className="flex items-center gap-2 mb-4">
              <div className="h-3 w-3 rounded-full bg-red-500" />
              <div className="h-3 w-3 rounded-full bg-yellow-500" />
              <div className="h-3 w-3 rounded-full bg-green-500" />
              <span className="ml-2 text-slate-400 text-xs">index.html</span>
            </div>
            <pre className="text-green-400 overflow-x-auto">
              <code>{`<!-- 在你的网站中添加这行代码 -->
<script src="https://your-domain.com/widget.js"></script>
<script>
  ChatioHub.init({
    token: "your-token-here"
  });
</script>`}</code>
            </pre>
          </div>
        </div>
      </div>
    </section>
  );
}
