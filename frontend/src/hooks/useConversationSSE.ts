import { useEffect, useRef, useState } from "react"

// Connection state of the SSE connection
export type SSEStatus = "idle" | "connecting" | "open" | "closed"

// Authorization for SSE connections
export type SSEAuth =
  | { kind: "visitor"; visitorId: string; siteKey: string }
  | { kind: "admin"; token: string }

interface UseConversationSSEOptions {
  // undefined when no conversation is open yet → stays idle
  conversationId?: string
  // The HTTP API base for building SSE URL
  apiBase: string
  // Credentials for the connection
  auth: SSEAuth
  // Called whenever the server pushes a message event
  onMessage: (event?: MessageEvent) => void
}

// Server-Sent Event message structure from backend
interface MessageEvent {
  conversation_id: string
  message_id: string
  message: {
    id: string
    content: string
    sender_type: string
    created_at: string
  }
  reasoning_trace?: any
  processing_trace?: any
}

// buildSSEUrl constructs the SSE endpoint URL based on auth type
function buildSSEUrl(apiBase: string, conversationId: string, auth: SSEAuth): string {
  if (auth.kind === "visitor") {
    return `${apiBase}/api/widget/conversations/${conversationId}/events`
  }
  return `${apiBase}/api/admin/conversations/${conversationId}/events`
}

// useConversationSSE opens an SSE connection to receive real-time message updates
export function useConversationSSE({
  conversationId,
  apiBase,
  auth,
  onMessage,
}: UseConversationSSEOptions): SSEStatus {
  const [status, setStatus] = useState<SSEStatus>("idle")

  // Keep the latest onMessage without retriggering the effect
  const onMessageRef = useRef(onMessage)
  onMessageRef.current = onMessage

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

      // Create abort controller for this connection
      abortController = new AbortController()

      // Build headers for fetch-based SSE (we need custom headers)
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
            throw new Error(`SSE connection failed: ${response.status}`)
          }
          if (!response.body) {
            throw new Error("No response body")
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
                // Comment line (keep-alive ping)
                continue
              }

              if (line === "") {
                // Empty line = end of event
                if (currentEvent.data) {
                  if (currentEvent.event === "message") {
                    try {
                      const parsed = JSON.parse(currentEvent.data) as MessageEvent
                      if (currentEvent.id) {
                        lastEventId = currentEvent.id
                      }
                      onMessageRef.current(parsed)
                    } catch (err) {
                      console.error("Failed to parse SSE message:", err)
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

          // Stream ended
          if (!disposed) {
            setStatus("closed")
            scheduleReconnect()
          }
        })
        .catch((err) => {
          if (disposed) return
          console.error("SSE connection error:", err)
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
