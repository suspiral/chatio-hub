import type { ReasoningTrace } from "./types/reasoning";

const defaultApiBase = import.meta.env.DEV ? "http://localhost:8080" : window.location.origin;

export const API_BASE = (import.meta.env.VITE_API_BASE_URL || defaultApiBase).replace(/\/+$/, "");

type ApiResponse<T> = {
  success: boolean;
  data?: T;
  error?: { code: string; message: string };
  request_id: string;
};

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  // Backend responses use one envelope shape, so callers only deal with typed data.
  const response = await fetch(`${API_BASE}${path}`, {
    mode: 'cors',
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...(options.headers || {}),
    },
  });
  const body = (await response.json()) as ApiResponse<T>;
  if (!response.ok || !body.success) {
    throw new Error(body.error?.message || `Request failed: ${response.status}`);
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

export type AIProviderSettings = {
  id: string;
  name: string;
  provider_type: string;
  base_url: string;
  model: string;
  timeout_seconds: number;
  enabled: boolean;
  is_default: boolean;
  has_api_key: boolean;
  created_at: string;
  updated_at: string;
};

export type WidgetSettings = {
  id: string;
  site_key: string;
  site_name: string;
  welcome_message: string;
  primary_color: string;
  position: string;
  launcher_style: string;
  rotating_text: string;
  language: string;
  allowed_origins: string[];
  appearance?: WidgetAppearance;
  created_at: string;
  updated_at: string;
};

export type WidgetAppearance = {
  theme?: string;
  bg_color?: string;
  text_color?: string;
  border_radius?: string;
  shadow?: string;
};

export function adminHeaders(token: string) {
  return { "X-Admin-Token": token };
}

export const api = {
  health: () => request<{ status: string; service: string }>("/api/system/health"),
  ready: () => request<{ status: string; checks: Record<string, { status: string }> }>("/api/system/ready"),

  // Conversations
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

  // Widget Settings
  getWidgetSettings: (token: string) =>
    request<WidgetSettings>("/api/admin/widget-settings", { headers: adminHeaders(token) }),
  updateWidgetSettings: (token: string, payload: Partial<WidgetSettings>) =>
    request<WidgetSettings>("/api/admin/widget-settings", {
      method: "PUT",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),

  // AI Provider Settings
  listAIProviderSettings: (token: string) =>
    request<AIProviderSettings[]>(
      "/api/admin/ai-provider-settings",
      { headers: adminHeaders(token) }
    ),
  updateAIProviderSettings: (token: string, payload: {
    id?: string;
    name: string;
    provider_type: string;
    base_url?: string;
    model: string;
    api_key?: string;
    timeout_seconds?: number;
    enabled: boolean;
    is_default?: boolean;
  }) =>
    request<AIProviderSettings>("/api/admin/ai-provider-settings", {
      method: "PUT",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),
  deleteAIProviderSettings: (token: string, id: string) =>
    request<{ deleted: boolean }>(`/api/admin/ai-provider-settings/${id}`, {
      method: "DELETE",
      headers: adminHeaders(token),
    }),
  testAIProvider: (token: string, payload: {
    id?: string;
    provider_type: string;
    base_url?: string;
    model: string;
    api_key?: string;
  }) =>
    request<{ success: boolean; message: string; test_message?: string }>("/api/admin/ai-provider-settings/test", {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),

  // Knowledge Base
  listDocuments: (token: string) =>
    request<{ items: Document[] }>("/api/admin/knowledge/documents", { headers: adminHeaders(token) }),
  createDocument: (token: string, payload: { title: string; content: string; source_type?: string; source_url?: string }) =>
    request<Document>("/api/admin/knowledge/documents", {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),
  getDocument: (token: string, documentId: string) =>
    request<Document>(`/api/admin/knowledge/documents/${documentId}`, { headers: adminHeaders(token) }),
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
  searchKnowledge: (token: string, query: string, topK: number = 5) =>
    request<{
      query: string;
      top_k: number;
      results: Array<{
        document_id: string;
        document_title: string;
        chunk_index: number;
        heading_path: string;
        chunk_text: string;
        score: number;
        match_type: string;
      }>;
      duration_ms: number;
    }>(`/api/admin/knowledge/search?query=${encodeURIComponent(query)}&top_k=${topK}`, {
      headers: adminHeaders(token),
    }),
};
