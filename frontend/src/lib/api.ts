import { endSession, getToken } from './session'

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public requestId?: string
  ) {
    super(message)
  }
}

// 令牌仅放在请求头中，不写入 URL、Query Key 或日志。
export async function api<T>(
  path: string,
  init: RequestInit = {},
  token = getToken()
): Promise<T> {
  let response: Response
  try {
    response = await fetch(`/api/admin${path}`, {
      ...init,
      headers: {
        'Content-Type': 'application/json',
        'X-Admin-Token': token,
        ...init.headers,
      },
    })
  } catch (error) {
    if (init.signal?.aborted) throw error
    throw new ApiError('无法连接服务，请检查后端是否启动。', 0)
  }
  if ([401, 403].includes(response.status)) {
    if (token === getToken()) endSession()
    throw new ApiError('管理员令牌无效，请重新登录。', response.status)
  }
  const body = await response.json().catch(() => null)
  if (!body || typeof body.success !== 'boolean')
    throw new ApiError('服务响应格式错误，请检查接口代理。', response.status)
  if (!response.ok || !body.success)
    throw new ApiError(
      body.error?.message || '操作失败，请稍后重试。',
      response.status,
      body.request_id
    )
  return body.data as T
}

export type Page<T> = {
  items: T[] | null
  total: number
  page: number
  page_size: number
}
export type Trace = {
  total_time_ms: number
  token_usage?: {
    prompt_tokens: number
    completion_tokens: number
    total_tokens: number
  }
  steps: {
    type: string
    title: string
    content: string
    duration_ms: number
    data?: Record<string, unknown>
  }[]
}
export type Conversation = {
  id: string
  title: string
  visitor_id: string
  status: string
  last_message?: string
  last_message_at?: string
  created_at: string
  handoff_reason?: string
}
export type Message = {
  id: string
  conversation_id: string
  content: string
  sender_type: string
  created_at: string
  reasoning_trace?: Trace
}
export type MessagePage = {
  items: Message[] | null
  has_more: boolean
  next_cursor: string
}
export type KnowledgeDocument = {
  id: string
  title: string
  source_type: string
  source_url?: string
  content?: string
  status: string
  chunk_count: number
  error?: string
  updated_at: string
}
export type Chunk = {
  id: string
  content: string
  chunk_index: number
  token_count: number
  heading_path?: string[]
}
