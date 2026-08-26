import { useEffect, useState } from "react"
import { CheckCircle2, MessageCircle, Search, Wrench } from "lucide-react"
import { Button } from "@/components/ui/button"

type WidgetStatus = "loading" | "ready" | "error"

interface ChatioHubWidget {
  open?: () => void
  destroy?: () => void
}

declare global {
  interface Window {
    ChatioHub?: ChatioHubWidget & Record<string, unknown>
    __CHATIO_HUB_WIDGET_LOADED__?: boolean
  }
}

const suggestedQuestions = [
  {
    icon: Search,
    title: "测试知识库检索",
    question: "火山方舟知识库问答的核心流程是什么？",
  },
  {
    icon: Wrench,
    title: "测试工具调用",
    question: "请查询 Asia/Shanghai 当前时间。",
  },
  {
    icon: MessageCircle,
    title: "测试上下文理解",
    question: "先介绍 Function Calling，再说明它适合什么场景。",
  },
]

export function WidgetExperience() {
  const [status, setStatus] = useState<WidgetStatus>("loading")

  useEffect(() => {
    let cancelled = false

    window.ChatioHub?.destroy?.()
    window.__CHATIO_HUB_WIDGET_LOADED__ = false
    window.ChatioHub = {
      siteKey: "site_demo",
      title: "ChatioHub 演示",
      launcherLabel: "打开客服",
      launcherStyle: "pill",
      primaryColor: "#2563eb",
      welcomeMessage: "你好，这里连接的是真实 AI 服务。",
    }

    const script = document.createElement("script")
    script.src = `/widget.js?v=${Date.now()}`
    script.async = true
    script.dataset.widgetExperience = "true"
    script.onload = () => {
      if (cancelled) {
        window.ChatioHub?.destroy?.()
        return
      }
      setStatus("ready")
    }
    script.onerror = () => {
      if (!cancelled) setStatus("error")
    }
    document.body.appendChild(script)

    return () => {
      cancelled = true
      script.remove()
      window.ChatioHub?.destroy?.()
      window.__CHATIO_HUB_WIDGET_LOADED__ = false
    }
  }, [])

  function openWidget() {
    window.ChatioHub?.open?.()
  }

  return (
    <div className="mx-auto max-w-5xl">
      <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
        <div className="grid lg:grid-cols-[minmax(0,1.1fr)_minmax(300px,0.9fr)]">
          <div className="px-6 py-8 sm:px-8 sm:py-10">
            <div className="flex h-11 w-11 items-center justify-center rounded-lg bg-blue-50 text-blue-700">
              <MessageCircle className="h-5 w-5" strokeWidth={1.8} />
            </div>

            <h3 className="mt-6 text-2xl font-semibold tracking-tight text-slate-950">
              与真实 Widget 对话
            </h3>
            <p className="mt-3 max-w-xl text-sm leading-6 text-slate-600">
              这里使用与网站接入相同的 Widget、SSE 和 Agent 链路。发送消息后，可以到会话页面查看完整执行轨迹。
            </p>

            <div className="mt-7 flex flex-wrap items-center gap-3">
              <Button
                type="button"
                onClick={openWidget}
                disabled={status !== "ready"}
                className="min-w-32"
              >
                {status === "loading" ? "正在加载" : status === "error" ? "加载失败" : "打开在线客服"}
              </Button>
              <div className="flex items-center gap-2 text-sm text-slate-500" role="status">
                {status === "ready" && <CheckCircle2 className="h-4 w-4 text-emerald-600" strokeWidth={1.8} />}
                <span>
                  {status === "loading" && "正在连接真实组件"}
                  {status === "ready" && "组件已就绪"}
                  {status === "error" && "无法加载 widget.js，请检查前端服务"}
                </span>
              </div>
            </div>
          </div>

          <aside className="border-t border-slate-200 bg-slate-50 px-6 py-8 sm:px-8 lg:border-l lg:border-t-0">
            <h4 className="text-sm font-semibold text-slate-900">建议测试问题</h4>
            <p className="mt-1 text-xs leading-5 text-slate-500">打开客服后，可以直接输入下面的问题。</p>

            <div className="mt-5 space-y-3">
              {suggestedQuestions.map(({ icon: Icon, title, question }) => (
                <div key={title} className="rounded-lg border border-slate-200 bg-white p-3.5">
                  <div className="flex items-center gap-2 text-xs font-semibold text-slate-700">
                    <Icon className="h-3.5 w-3.5 text-blue-600" strokeWidth={1.8} />
                    <span>{title}</span>
                  </div>
                  <p className="mt-2 text-sm leading-5 text-slate-600">{question}</p>
                </div>
              ))}
            </div>
          </aside>
        </div>

        <div className="border-t border-slate-200 bg-slate-50/70 px-6 py-3 text-xs leading-5 text-slate-500 sm:px-8">
          消息会进入 Redis Stream，由 Worker 调用 Agent 生成回复，再通过 SSE 推送回 Widget。
        </div>
      </section>
    </div>
  )
}
