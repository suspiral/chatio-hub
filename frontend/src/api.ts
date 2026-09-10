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

const realApi = {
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

// 开发环境的本地数据层只用于页面预览，不会在生产构建中启用。
const mockConversations: Conversation[] = [
  {
    id: "conv_demo_001",
    visitor_id: "visitor_demo_001",
    channel: "web_widget",
    status: "open",
    title: "Function Calling 接入咨询",
    last_message: "Function Calling 应该如何定义参数？",
    last_message_at: "2026-09-10T09:42:00+08:00",
  },
  {
    id: "conv_demo_002",
    visitor_id: "visitor_demo_002",
    channel: "web_widget",
    status: "open",
    title: "知识库检索效果",
    last_message: "如何提高中文问题的召回准确率？",
    last_message_at: "2026-09-10T09:18:00+08:00",
  },
  {
    id: "conv_demo_003",
    visitor_id: "visitor_demo_003",
    channel: "web_widget",
    status: "closed",
    title: "429 限流排查",
    last_message: "已经按照 QPS 限制调整完成。",
    last_message_at: "2026-09-09T16:26:00+08:00",
  },
  {
    id: "conv_demo_004",
    visitor_id: "visitor_demo_004",
    channel: "web_widget",
    status: "open",
    title: "模型调用失败",
    last_message: "请求返回 401，应该从哪里检查？",
    last_message_at: "2026-09-09T11:05:00+08:00",
  },
];

const mockMessages: Record<string, Message[]> = {
  conv_demo_001: [
    {
      id: "msg_demo_001_visitor",
      conversation_id: "conv_demo_001",
      sender_type: "visitor",
      content: "Function Calling 应该如何定义参数？",
      status: "sent",
      created_at: "2026-09-10T09:40:00+08:00",
    },
    {
      id: "msg_demo_001_assistant",
      conversation_id: "conv_demo_001",
      sender_type: "assistant",
      content: "可以通过 JSON Schema 定义函数名称、描述和参数。模型会在需要时生成结构化调用参数。",
      status: "sent",
      created_at: "2026-09-10T09:42:00+08:00",
    },
  ],
  conv_demo_002: [
    {
      id: "msg_demo_002_visitor",
      conversation_id: "conv_demo_002",
      sender_type: "visitor",
      content: "如何提高中文问题的召回准确率？",
      status: "sent",
      created_at: "2026-09-10T09:16:00+08:00",
    },
    {
      id: "msg_demo_002_assistant",
      conversation_id: "conv_demo_002",
      sender_type: "assistant",
      content: "当前系统会同时进行向量召回和中文关键词召回，再通过 RRF 融合结果。",
      status: "sent",
      created_at: "2026-09-10T09:18:00+08:00",
    },
  ],
};

const mockDocuments: Document[] = [
  {
    id: "doc_demo_001",
    title: "Function Calling（函数调用）",
    source_type: "volcengine_ark",
    source_url: "https://www.volcengine.com/docs/82379/1262342?lang=zh",
    status: "indexed",
    chunk_count: 18,
    created_at: "2026-09-01T10:00:00+08:00",
    updated_at: "2026-09-01T10:12:00+08:00",
  },
  {
    id: "doc_demo_002",
    title: "文档知识问答核心流程",
    source_type: "volcengine_ark",
    source_url: "https://www.volcengine.com/docs/82379/1261883?lang=zh",
    status: "indexed",
    chunk_count: 26,
    created_at: "2026-09-01T10:00:00+08:00",
    updated_at: "2026-09-01T10:16:00+08:00",
  },
  {
    id: "doc_demo_003",
    title: "限流与稳定性说明",
    source_type: "volcengine_ark",
    source_url: "https://www.volcengine.com/docs/82379/1510762?lang=zh",
    status: "indexed",
    chunk_count: 11,
    created_at: "2026-09-01T10:00:00+08:00",
    updated_at: "2026-09-01T10:08:00+08:00",
  },
];

const mockChunks: Record<string, KnowledgeChunk[]> = {
  doc_demo_001: [
    { id: "chunk_demo_001_0", document_id: "doc_demo_001", content: "Function Calling 允许模型根据函数描述生成结构化调用参数。", chunk_index: 0, token_count: 34, created_at: "2026-09-01T10:01:00+08:00" },
    { id: "chunk_demo_001_1", document_id: "doc_demo_001", content: "函数参数需要符合 JSON Schema，并在工具执行后将结果回传给模型。", chunk_index: 1, token_count: 38, created_at: "2026-09-01T10:01:00+08:00" },
  ],
  doc_demo_002: [
    { id: "chunk_demo_002_0", document_id: "doc_demo_002", content: "知识库问答通常包括文档解析、切片、向量化、召回和生成几个阶段。", chunk_index: 0, token_count: 39, created_at: "2026-09-01T10:01:00+08:00" },
  ],
  doc_demo_003: [
    { id: "chunk_demo_003_0", document_id: "doc_demo_003", content: "当请求超过 QPS、RPM 或 TPM 限制时，服务可能返回 429。", chunk_index: 0, token_count: 31, created_at: "2026-09-01T10:01:00+08:00" },
  ],
};

function createMockApi() {
  return {
    listConversations: async (_token: string, params?: { status?: string; keyword?: string; page?: number; page_size?: number }) => {
      let items = [...mockConversations];
      if (params?.status) items = items.filter((item) => item.status === params.status);
      if (params?.keyword) {
        const keyword = params.keyword.toLowerCase();
        items = items.filter((item) => `${item.title} ${item.last_message}`.toLowerCase().includes(keyword));
      }
      const total = items.length;
      const pageSize = params?.page_size || 20;
      const start = ((params?.page || 1) - 1) * pageSize;
      return { items: items.slice(start, start + pageSize), total };
    },
    listConversationMessages: async (_token: string, conversationId: string) => ({
      items: [...(mockMessages[conversationId] || [])],
      has_more: false,
      next_cursor: "",
    }),
    updateConversationStatus: async (_token: string, conversationId: string, status: string) => {
      const conversation = mockConversations.find((item) => item.id === conversationId);
      if (!conversation) throw new ApiError("找不到会话", 404);
      conversation.status = status;
      return { ...conversation };
    },
    acceptHandoff: async () => ({ accepted: true }),
    sendMessage: async (_token: string, conversationId: string, content: string) => {
      const message: Message = {
        id: `msg_demo_${Date.now()}`,
        conversation_id: conversationId,
        sender_type: "admin",
        content,
        status: "sent",
        created_at: new Date().toISOString(),
      };
      mockMessages[conversationId] = [...(mockMessages[conversationId] || []), message];
      return message;
    },
    listDocuments: async () => ({ items: [...mockDocuments] }),
    createDocument: async (_token: string, payload: { title: string; content: string; source_type?: string; source_url?: string }) => {
      const document: Document = {
        id: `doc_demo_${Date.now()}`,
        title: payload.title,
        content: payload.content,
        source_type: payload.source_type || "manual",
        source_url: payload.source_url,
        status: "indexed",
        chunk_count: 1,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      };
      mockDocuments.unshift(document);
      mockChunks[document.id] = [{
        id: `chunk_${document.id}`,
        document_id: document.id,
        content: payload.content.slice(0, 120),
        chunk_index: 0,
        token_count: payload.content.length,
        created_at: document.created_at,
      }];
      return { ...document };
    },
    deleteDocument: async (_token: string, documentId: string) => {
      const index = mockDocuments.findIndex((item) => item.id === documentId);
      if (index >= 0) mockDocuments.splice(index, 1);
      delete mockChunks[documentId];
      return { deleted: index >= 0 };
    },
    reindexDocument: async (_token: string, documentId: string) => {
      const document = mockDocuments.find((item) => item.id === documentId);
      if (!document) throw new ApiError("找不到文档", 404);
      document.status = "indexed";
      document.updated_at = new Date().toISOString();
      return { ...document };
    },
    listChunks: async (_token: string, documentId: string) => ({ items: [...(mockChunks[documentId] || [])] }),
  };
}

export const IS_MOCK_API = import.meta.env.DEV && import.meta.env.VITE_MOCK_API === "true";
export const api = IS_MOCK_API
  ? createMockApi()
  : realApi;
