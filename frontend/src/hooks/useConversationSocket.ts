import { useEffect, useRef, useState } from "react"

// Connection state of the widget WebSocket. Used by the UI to show a live status
// badge and to decide whether to fall back to HTTP polling.
export type SocketStatus = "idle" | "connecting" | "open" | "closed"

interface UseConversationSocketOptions {
  // undefined when no conversation is open yet → socket stays idle.
  conversationId?: string
  // The HTTP API base; the WS URL is derived by swapping the scheme.
  apiBase: string
  // Called whenever the server pushes a message event. We treat the WS event
  // as a "something changed" signal and refetch via HTTP so the message data
  // (id, status, ...) is always complete and authoritative.
  onMessage: () => void
}

// useConversationSocket opens a WebSocket to the backend's per-conversation
// push endpoint and auto-reconnects with exponential backoff. It returns the
// current connection status so the caller can show it and fall back to polling
// while disconnected.
export function useConversationSocket({
  conversationId,
  apiBase,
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

    // http(s)://host → ws(s)://host
    const wsUrl = `${apiBase.replace(/^http/, "ws")}/api/widget/ws/${conversationId}`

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

      ws.onmessage = () => {
        // The backend pushes a JSON event per new message. We don't parse it
        // here — just signal the caller to refetch so we get full message rows.
        onMessageRef.current()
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
  }, [conversationId, apiBase])

  return status
}
