import { useEffect, useRef, useState } from 'react'
import { endSession, getToken } from '@/lib/session'
import { createSSEParser } from '@/lib/sse'
import { type ConversationEvent } from './events'

export function useEvents(
  id: string,
  onEvent: (event: ConversationEvent) => void,
  onConnect: () => void
) {
  const [status, setStatus] = useState('连接中')
  const callback = useRef({ onEvent, onConnect })
  useEffect(() => {
    callback.current = { onEvent, onConnect }
  }, [onEvent, onConnect])
  useEffect(() => {
    const controller = new AbortController()
    let timer: ReturnType<typeof setTimeout>
    let lastId = ''
    let delay = 1000
    let terminal = false
    async function connect() {
      setStatus('连接中')
      try {
        const response = await fetch(
          `/api/admin/conversations/${encodeURIComponent(id)}/events`,
          {
            signal: controller.signal,
            headers: {
              'X-Admin-Token': getToken(),
              Accept: 'text/event-stream',
              ...(lastId ? { 'Last-Event-ID': lastId } : {}),
            },
          }
        )
        if ([401, 403].includes(response.status)) {
          terminal = true
          endSession()
          return
        }
        if (response.status === 404) {
          terminal = true
          setStatus('会话不存在')
          return
        }
        if (
          !response.ok ||
          !response.body ||
          !response.headers.get('content-type')?.includes('text/event-stream')
        )
          throw new Error('连接失败')
        setStatus('实时连接')
        delay = 1000
        callback.current.onConnect()
        const reader = response.body.getReader()
        const decoder = new TextDecoder()
        const parse = createSSEParser((frame) => {
          if (!frame.event.startsWith('message')) return
          let data: ConversationEvent
          try {
            data = JSON.parse(frame.data) as ConversationEvent
          } catch {
            return
          }
          if (data.conversation_id !== id) return
          if (frame.id) lastId = frame.id
          callback.current.onEvent({ ...data, type: frame.event })
        })
        try {
          while (!controller.signal.aborted) {
            const { value, done } = await reader.read()
            if (done) break
            parse(decoder.decode(value, { stream: true }))
          }
        } finally {
          await reader.cancel().catch(() => {})
          reader.releaseLock()
        }
      } catch {
        /* 网络中断时退避重连；鉴权错误不重试。 */
      }
      if (!controller.signal.aborted && !terminal) {
        setStatus('连接中断，正在重连')
        timer = setTimeout(() => {
          void connect()
        }, delay)
        delay = Math.min(delay * 2, 15000)
      }
    }
    void connect()
    return () => {
      controller.abort()
      clearTimeout(timer)
    }
  }, [id])
  return status
}
