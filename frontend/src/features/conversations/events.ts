import { type Message, type Trace } from '@/lib/api'

export type StreamStep = {
  step_id: string
  tool_name?: string
  title: string
  status: 'running' | 'success' | 'failed' | 'skipped' | string
  summary?: string
  duration_ms?: number
}

export type ConversationEvent = {
  type: string
  conversation_id: string
  stream_id?: string
  sequence?: number
  delta?: string
  step?: StreamStep
  message?: Message
  reasoning_trace?: Trace
  error_code?: string
}
export type Draft = {
  content: string
  sequence: number
  failed?: boolean
  steps?: StreamStep[]
}
export function updateDrafts(
  previous: Record<string, Draft>,
  event: ConversationEvent
): Record<string, Draft> {
  if (!event.stream_id) return previous
  const id = event.stream_id
  const next = { ...previous }
  if (event.type === 'message.completed') {
    delete next[id]
    return next
  }
  const current = previous[id] ?? { content: '', sequence: -1 }
  // 只有 delta 带有有效序号；后端的 reset / failed / step 序号固定为 0。
  if (
    event.type === 'message.delta' &&
    event.sequence !== undefined &&
    event.sequence <= current.sequence
  )
    return previous
  if (event.type === 'message.reset') {
    delete next[id]
    return next
  }
  if (event.type === 'message.started')
    return {
      ...next,
      [id]: {
        ...current,
        content: current.content || '',
        sequence: Math.max(current.sequence, event.sequence ?? 0),
      },
    }
  if (event.type === 'message.step' && event.step) {
    const existing = current.steps ?? []
    const index = existing.findIndex(
      (item) => item.step_id === event.step?.step_id
    )
    const steps =
      index >= 0
        ? existing.map((item, i) => (i === index ? event.step! : item))
        : [...existing, event.step]
    return {
      ...next,
      [id]: {
        ...current,
        steps,
      },
    }
  }
  if (event.type === 'message.delta')
    return {
      ...next,
      [id]: {
        ...current,
        content: current.content + (event.delta ?? ''),
        sequence: event.sequence ?? current.sequence + 1,
      },
    }
  if (event.type === 'message.failed')
    return {
      ...next,
      [id]: {
        ...current,
        failed: true,
        sequence: event.sequence ?? current.sequence + 1,
      },
    }
  return previous
}

export function mergeMessages(
  pages: (Message[] | null)[],
  live: Message[]
): Message[] {
  const messages = new Map<string, Message>()
  for (const message of [...pages.flatMap((page) => page ?? []), ...live])
    messages.set(message.id, message)
  return [...messages.values()].sort(
    (a, b) =>
      Date.parse(a.created_at) - Date.parse(b.created_at) ||
      a.id.localeCompare(b.id)
  )
}
