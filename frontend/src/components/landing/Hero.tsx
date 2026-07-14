export function Hero() {
  return (
    <section className="py-32 px-6 relative bg-grid-slate-100">
      <div className="mx-auto max-w-4xl text-center">
        {/* Badge */}
        <div className="inline-flex items-center gap-2 rounded-full bg-slate-100 border border-slate-200 px-4 py-1.5 text-sm text-slate-700 mb-8 animate-fade-in">
          <span className="h-2 w-2 rounded-full bg-slate-950" />
          Open Source AI Support Hub
        </div>

        {/* 主标题 */}
        <h1 className="text-6xl font-bold text-slate-900 mb-6 animate-fade-in-up">
          ChatioHub
        </h1>

        {/* 副标题 */}
        <p className="text-2xl text-slate-600 mb-4 animate-fade-in-up animation-delay-100">
          Web Widget first, multi-channel ready
        </p>

        <p className="text-xl text-slate-500 mb-12 animate-fade-in-up animation-delay-200">
          为您的网站提供智能客服支持，一行代码即可嵌入
        </p>

        {/* CTA 按钮 */}
        <div className="flex items-center justify-center gap-4 animate-fade-in-up animation-delay-300">
          <button
            onClick={() => {
              localStorage.setItem('chatio_admin_token', 'dev-admin-token');
              window.location.href = '/admin';
            }}
            className="px-6 py-3 bg-slate-950 text-white rounded-lg hover:bg-slate-800 transition-colors shadow-sm font-medium"
          >
            体验管理后台 →
          </button>

          <a
            href="#demo"
            className="px-6 py-3 border border-slate-300 text-slate-700 rounded-lg hover:bg-slate-50 transition-colors font-medium"
          >
            查看演示
          </a>

          <a
            href="https://github.com"
            target="_blank"
            rel="noopener noreferrer"
            className="px-6 py-3 border border-slate-300 text-slate-700 rounded-lg hover:bg-slate-50 transition-colors flex items-center gap-2"
          >
            <svg className="h-5 w-5" fill="currentColor" viewBox="0 0 24 24">
              <path
                fillRule="evenodd"
                d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z"
                clipRule="evenodd"
              />
            </svg>
            GitHub
          </a>
        </div>
      </div>
    </section>
  );
}
