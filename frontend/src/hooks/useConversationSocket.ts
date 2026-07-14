import { useEffect, useRef, useState } from "react"

// Connection state of the widget WebSocket. Used by the UI to show a live status
// badge and to decide whether to fall back to HTTP polling.
export type SocketStatus = "idle" | "connecting" | "open" | "closed"

// Authorization for the WS handshake. Browsers cannot set custom headers on the
// WebSocket handshake, so credentials go as query params and the backend
// validates them before upgrading.
export type SocketAuth =
  | { kind: "visitor"; visitorId: string }
  | { kind: "admin"; token: string }

interface UseConversationSocketOptions {
  // undefined when no conversation is open yet → socket stays idle.
  conversationId?: string
  // The HTTP API base; the WS URL is derived by swapping the scheme.
  apiBase: string
  // Credentials for the handshake. visitor → /api/widget/ws, admin → /api/admin/ws.
  auth: SocketAuth
  // Called whenever the server pushes a message event. We pass the parsed event
  // so the caller can cache reasoning_trace or other real-time data before refetch.
  onMessage: (event?: MessagePushEvent) => void
}

// WebSocket message push event structure from backend
interface MessagePushEvent {
  conversation_id: string
  message_id: string
  content: string
  sender_type: string
  created_at: string
  reasoning_trace?: any
}

// buildWSUrl turns the HTTP API base into the per-conversation WS URL with the
// right path and auth query param for the given auth kind.
function buildWSUrl(apiBase: string, conversationId: string, auth: SocketAuth): string {
  const wsBase = apiBase.replace(/^http/, "ws")
  if (auth.kind === "visitor") {
    return `${wsBase}/api/widget/ws/${conversationId}?visitor_id=${encodeURIComponent(auth.visitorId)}`
  }
  return `${wsBase}/api/admin/ws/${conversationId}?token=${encodeURIComponent(auth.token)}`
}

// useConversationSocket opens a WebSocket to the backend's per-conversation
// push endpoint and auto-reconnects with exponential backoff. It returns the
// current connection status so the caller can show it and fall back to polling
// while disconnected.
export function useConversationSocket({
  conversationId,
  apiBase,
  auth,
  onMessage,
}: UseConversationSocketOptions): SocketStatus {
  const [status, setStatus] = useState<SocketStatus>("idle")

  // Keep the latest onMessage without retriggering the socket effect on every
  // render (onMessage closes over fresh state each render).
  const onMessageRef = useRef(onMessage)
  onMessageRef.current = onMessage

  useEffect(() => {
    if (!conversationId) {
      setStatus("idle")
      return
    }

    const wsUrl = buildWSUrl(apiBase, conversationId, auth)

    let ws: WebSocket | null = null
    let reconnectTimer: number | null = null
    let backoff = 1000
    let disposed = false

    const connect = () => {
      if (disposed) return
      setStatus("connecting")
      ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        backoff = 1000
        setStatus("open")
      }

      ws.onmessage = (event) => {
        // Parse the backend's JSON event and pass it to the caller so they can
        // cache reasoning_trace or other real-time fields before refetching.
        try {
          const data = JSON.parse(event.data) as MessagePushEvent
          onMessageRef.current(data)
        } catch (err) {
          // If parsing fails, still trigger a refetch (backward compat)
          onMessageRef.current()
        }
      }

      ws.onclose = () => {
        if (disposed) return
        setStatus("closed")
        // Exponential backoff capped at 10s. The caller falls back to polling
        // while status !== "open", so messages are never missed.
        reconnectTimer = window.setTimeout(() => {
          backoff = Math.min(backoff * 2, 10000)
          connect()
        }, backoff)
      }

      // onerror fires before onclose; nothing extra to do, the close handler
      // schedules the reconnect.
    }

    connect()

    return () => {
      disposed = true
      if (reconnectTimer) window.clearTimeout(reconnectTimer)
      ws?.close()
    }
    // auth is stable per-page (visitorId from localStorage, token from localStorage),
    // so we key on its serialized form to avoid reconnects on unrelated renders.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [conversationId, apiBase, auth.kind, auth.kind === "visitor" ? auth.visitorId : auth.token])

  return status
}

