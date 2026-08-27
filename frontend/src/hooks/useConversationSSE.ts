import { useEffect, useRef, useState } from "react"

// SSE 连接状态
export type SSEStatus = "idle" | "connecting" | "open" | "closed"

// SSE 连接鉴权信息
export type SSEAuth =
  | { kind: "visitor"; visitorId: string; siteKey: string }
  | { kind: "admin"; token: string }

interface UseConversationSSEOptions {
  // 未选择会话时保持空闲状态
  conversationId?: string
  // 用于构建 SSE 地址的接口根路径
  apiBase: string
  // 连接凭据
  auth: SSEAuth
  // 服务端推送会话事件时调用
  onEvent: (event: ConversationSSEEvent) => void
}

// 后端推送的消息事件结构
export interface ConversationSSEEvent {
  type: "message" | "message.started" | "message.delta" | "message.reset" | "message.completed" | "message.failed"
  conversation_id: string
  stream_id?: string
  sequence?: number
  delta?: string
  error_code?: string
  message_id?: string
  message?: {
    id: string
    content: string
    sender_type: string
    created_at: string
  }
  reasoning_trace?: any
  processing_trace?: any
}

// 根据鉴权类型构建 SSE 地址
function buildSSEUrl(apiBase: string, conversationId: string, auth: SSEAuth): string {
  if (auth.kind === "visitor") {
    return `${apiBase}/api/widget/conversations/${conversationId}/events`
  }
  return `${apiBase}/api/admin/conversations/${conversationId}/events`
}

// 建立 SSE 连接并接收实时消息
export function useConversationSSE({
  conversationId,
  apiBase,
  auth,
  onEvent,
}: UseConversationSSEOptions): SSEStatus {
  const [status, setStatus] = useState<SSEStatus>("idle")

  // 保存最新回调，同时避免回调变化导致连接重建
  const onEventRef = useRef(onEvent)
  onEventRef.current = onEvent

  useEffect(() => {
    if (!conversationId) {
      setStatus("idle")
      return
    }

    const sseUrl = buildSSEUrl(apiBase, conversationId, auth)

    let reconnectTimer: number | null = null
    let backoff = 1000
    let disposed = false
    let lastEventId: string | null = null
    let abortController: AbortController | null = null

    const connect = () => {
      if (disposed) return
      setStatus("connecting")

      // 为本次连接创建中止控制器
      abortController = new AbortController()

      // 使用 fetch 建立 SSE，以便携带自定义鉴权请求头
      const headers: Record<string, string> = {}
      if (auth.kind === "visitor") {
        headers["X-Chatio-Visitor-ID"] = auth.visitorId
        headers["X-Chatio-Site-Key"] = auth.siteKey
      } else {
        headers["X-Admin-Token"] = auth.token
      }

      if (lastEventId) {
        headers["Last-Event-ID"] = lastEventId
      }

      // Use fetch + ReadableStream for SSE with custom headers
      fetch(sseUrl, {
        method: "GET",
        headers,
        signal: abortController.signal,
      })
        .then(async (response) => {
          if (!response.ok) {
            throw new Error(`SSE 连接失败（状态码 ${response.status}）`)
          }
          if (!response.body) {
            throw new Error("SSE 响应内容为空")
          }

          setStatus("open")
          backoff = 1000

          const reader = response.body.getReader()
          const decoder = new TextDecoder()
          let buffer = ""
          let currentEvent: Partial<{ id: string; event: string; data: string }> = {}

          while (true) {
            const { done, value } = await reader.read()
            if (done || disposed) break

            buffer += decoder.decode(value, { stream: true })
            const lines = buffer.split("\n")
            buffer = lines.pop() || ""
            for (const line of lines) {
              if (line.startsWith(":")) {
                // 忽略保活注释行
                continue
              }

              if (line === "") {
                // 空行表示一个事件结束
                if (currentEvent.data) {
                  if (currentEvent.event?.startsWith("message")) {
                    try {
                      const parsed = JSON.parse(currentEvent.data) as Omit<ConversationSSEEvent, "type">
                      if (currentEvent.id) {
                        lastEventId = currentEvent.id
                      }
                      onEventRef.current({
                        ...parsed,
                        type: currentEvent.event as ConversationSSEEvent["type"],
                      })
                    } catch (err) {
                      console.error("解析 SSE 消息失败：", err)
                    }
                  }
                }
                currentEvent = {}
                continue
              }

              const colonIndex = line.indexOf(":")
              if (colonIndex === -1) continue

              const field = line.substring(0, colonIndex)
              const value = line.substring(colonIndex + 1).trim()

              if (field === "id") {
                currentEvent.id = value
              } else if (field === "event") {
                currentEvent.event = value
              } else if (field === "data") {
                currentEvent.data = (currentEvent.data ? `${currentEvent.data}\n` : "") + value
              }
            }
          }

          // 流结束后按退避时间重新连接
          if (!disposed) {
            setStatus("closed")
            scheduleReconnect()
          }
        })
        .catch((err) => {
          if (disposed) return
          console.error("SSE 连接错误：", err)
          setStatus("closed")
          scheduleReconnect()
        })
    }

    const scheduleReconnect = () => {
      if (disposed) return
      reconnectTimer = window.setTimeout(() => {
        backoff = Math.min(backoff * 2, 10000)
        connect()
      }, backoff)
    }

    connect()

    return () => {
      disposed = true
      if (reconnectTimer) window.clearTimeout(reconnectTimer)
      if (abortController) abortController.abort()
    }
  }, [conversationId, apiBase, auth.kind, auth.kind === "visitor" ? `${auth.visitorId}:${auth.siteKey}` : auth.token])

  return status
}
