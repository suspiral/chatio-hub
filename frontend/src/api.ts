import type { ReasoningTrace } from "./types/reasoning";

const defaultApiBase = import.meta.env.DEV ? "http://localhost:8080" : window.location.origin;

export const API_BASE = (import.meta.env.VITE_API_BASE_URL || defaultApiBase).replace(/\/+$/, "");

type ApiResponse<T> = {
  success: boolean;
  data?: T;
  error?: { code: string; message: string };
  request_id: string;
};

export class ApiError extends Error {
  constructor(
    message: string,
    public readonly status: number,
    public readonly code = "",
    public readonly requestId = "",
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`${API_BASE}${path}`, {
      mode: "cors",
      ...options,
      headers: {
        "Content-Type": "application/json",
        ...(options.headers || {}),
      },
    });
  } catch {
    throw new ApiError("无法连接到 ChatioHub 服务", 0);
  }

  const rawBody = await response.text();
  let body: ApiResponse<T>;
  try {
    body = JSON.parse(rawBody) as ApiResponse<T>;
  } catch {
    throw new ApiError("服务响应格式错误", response.status);
  }

  if (!response.ok || !body.success) {
    const message = response.status === 401 || response.status === 403
      ? "管理员令牌无效或已失效"
      : body.error?.message || `请求失败（状态码 ${response.status}）`;
    throw new ApiError(message, response.status, body.error?.code, body.request_id);
  }
  return body.data as T;
}

export type Document = {
  id: string;
  title: string;
  source_type: string;
  source_url?: string;
  content?: string;
  status: string; // indexing | indexed | failed
  chunk_count: number;
  error?: string;
  created_at: string;
  updated_at: string;
};

export type KnowledgeChunk = {
  id: string;
  document_id: string;
  content: string;
  chunk_index: number;
  token_count: number;
  created_at: string;
};

export type Conversation = {
  id: string;
  visitor_id: string;
  channel: string;
  status: string;
  title: string;
  last_message?: string;
  last_message_at?: string;
};

export type Message = {
  id: string;
  conversation_id: string;
  sender_type: "visitor" | "assistant" | "admin" | "system";
  content: string;
  status: string;
  created_at: string;
  reasoning_trace?: ReasoningTrace;
};

export function adminHeaders(token: string) {
  return { "X-Admin-Token": token };
}

export const api = {
  // 会话
  listConversations: (token: string, params?: { status?: string; keyword?: string; page?: number; page_size?: number }) => {
    const query = new URLSearchParams();
    if (params?.status) query.append("status", params.status);
    if (params?.keyword) query.append("keyword", params.keyword);
    if (params?.page) query.append("page", params.page.toString());
    if (params?.page_size) query.append("page_size", params.page_size.toString());
    return request<{ items: Conversation[]; total: number }>(`/api/admin/conversations?${query}`, {
      headers: adminHeaders(token),
    });
  },
  listConversationMessages: (token: string, conversationId: string, params?: { before_id?: string; limit?: number }) => {
    const query = new URLSearchParams();
    if (params?.before_id) query.append("before_id", params.before_id);
    if (params?.limit) query.append("limit", params.limit.toString());
    const suffix = query.toString() ? `?${query}` : "";
    return request<{ items: Message[]; has_more: boolean; next_cursor: string }>(`/api/admin/conversations/${conversationId}/messages${suffix}`, {
      headers: adminHeaders(token),
    });
  },
  updateConversationStatus: (token: string, conversationId: string, status: string) =>
    request<Conversation>(`/api/admin/conversations/${conversationId}`, {
      method: "PATCH",
      headers: adminHeaders(token),
      body: JSON.stringify({ status }),
    }),
  acceptHandoff: (token: string, conversationId: string, agentId: string = "admin") =>
    request<{ accepted: boolean }>(`/api/admin/conversations/${conversationId}/accept-handoff`, {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify({ agent_id: agentId }),
    }),
  sendMessage: (token: string, conversationId: string, content: string) =>
    request<Message>(`/api/admin/conversations/${conversationId}/messages`, {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify({ content }),
    }),

  // 知识库
  listDocuments: (token: string) =>
    request<{ items: Document[] }>("/api/admin/knowledge/documents", { headers: adminHeaders(token) }),
  createDocument: (token: string, payload: { title: string; content: string; source_type?: string; source_url?: string }) =>
    request<Document>("/api/admin/knowledge/documents", {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),
  deleteDocument: (token: string, documentId: string) =>
    request<{ deleted: boolean }>(`/api/admin/knowledge/documents/${documentId}`, {
      method: "DELETE",
      headers: adminHeaders(token),
    }),
  reindexDocument: (token: string, documentId: string) =>
    request<Document>(`/api/admin/knowledge/documents/${documentId}/reindex`, {
      method: "POST",
      headers: adminHeaders(token),
    }),
  listChunks: (token: string, documentId: string) =>
    request<{ items: KnowledgeChunk[] }>(`/api/admin/knowledge/documents/${documentId}/chunks`, {
      headers: adminHeaders(token),
    }),
};
