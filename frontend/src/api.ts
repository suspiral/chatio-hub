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

export type FAQ = {
  id: string;
  question: string;
  answer: string;
  keywords: string[];
  enabled: boolean;
  priority: number;
};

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

export type APILog = {
  id: string;
  provider: string;
  model: string;
  status: string;
  latency_ms: number;
  input_tokens: number;
  output_tokens: number;
  error_message?: string;
  created_at: string;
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

export type WidgetAppearance = {
  launcher_type: string;
  panel_layout?: string; // popup | sidebar | fullscreen
  size: number;
  position: string;
  background_style: string;
  enable_rotation: boolean;
  rotation_speed: number;
  rotation_text: string;
  icon_type: string; // "text" | "preset"
  icon_content: string; // text mark or preset icon key
  primary_color: string;
};

export type Ticket = {
  id: string;
  ticket_number: string;
  conversation_id?: string;
  title: string;
  description: string;
  category: string;
  priority: string;
  status: string;
  created_by: string;
  assigned_to?: string;
  assigned_at?: string;
  resolved_at?: string;
  resolved_by?: string;
  resolution?: string;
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

export function adminHeaders(token: string) {
  return { "X-Admin-Token": token };
}

export const api = {
  health: () => request<{ status: string; service: string }>("/api/system/health"),
  ready: () => request<{ status: string; checks: Record<string, { status: string }> }>("/api/system/ready"),
  listFAQs: (token: string) =>
    request<{ items: FAQ[]; total: number }>("/api/admin/faqs", { headers: adminHeaders(token) }),
  createFAQ: (token: string, payload: Partial<FAQ>) =>
    request<FAQ>("/api/admin/faqs", {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),
  // Knowledge base (document + chunk RAG)
  listDocuments: (token: string, status?: string) =>
    request<{ items: Document[]; total: number }>(
      `/api/admin/knowledge/documents${status ? `?status=${encodeURIComponent(status)}` : ""}`,
      { headers: adminHeaders(token) },
    ),
  createDocument: (token: string, payload: { title: string; content: string; source_type?: string; source_url?: string }) =>
    request<Document>("/api/admin/knowledge/documents", {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),
  getDocument: (token: string, id: string) =>
    request<Document>(`/api/admin/knowledge/documents/${id}`, { headers: adminHeaders(token) }),
  deleteDocument: (token: string, id: string) =>
    request<{ deleted: boolean }>(`/api/admin/knowledge/documents/${id}`, {
      method: "DELETE",
      headers: adminHeaders(token),
    }),
  reindexDocument: (token: string, id: string) =>
    request<Document>(`/api/admin/knowledge/documents/${id}/reindex`, {
      method: "POST",
      headers: adminHeaders(token),
    }),
  listChunks: (token: string, id: string) =>
    request<{ items: KnowledgeChunk[] }>(`/api/admin/knowledge/documents/${id}/chunks`, {
      headers: adminHeaders(token),
    }),
  listConversations: (token: string, params?: { keyword?: string; status?: string }) => {
    const query = new URLSearchParams()
    if (params?.keyword) query.set("keyword", params.keyword)
    if (params?.status) query.set("status", params.status)
    return request<{ items: Conversation[]; total: number }>(
      `/api/admin/conversations${query.toString() ? "?" + query.toString() : ""}`,
      { headers: adminHeaders(token) }
    )
  },
  listAPILogs: (token: string) =>
    request<{ items: APILog[]; total: number }>("/api/admin/api-logs", { headers: adminHeaders(token) }),
  getAIProviderSettings: (token: string) =>
    request<AIProviderSettings[]>("/api/admin/ai-provider-settings", { headers: adminHeaders(token) }),
  updateAIProviderSettings: (token: string, payload: Partial<AIProviderSettings> & { api_key?: string }) =>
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
  testAIProvider: (token: string, payload: { id?: string; provider_type: string; base_url: string; model: string; api_key: string }) =>
    request<{ success: boolean; response: string; latency_ms: number; provider_type: string; model: string }>("/api/admin/ai-provider-settings/test", {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),
  getWidgetSettings: (token: string) =>
    request<WidgetSettings>("/api/admin/widget-settings", { headers: adminHeaders(token) }),
  updateWidgetSettings: (token: string, payload: Partial<WidgetSettings>) =>
    request<WidgetSettings>("/api/admin/widget-settings", {
      method: "PUT",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),
  createConversation: (visitorId: string) =>
    request<Conversation>("/api/widget/conversations", {
      method: "POST",
      body: JSON.stringify({ site_key: "site_demo", visitor_id: visitorId }),
    }),
  sendWidgetMessage: (conversationId: string, visitorId: string, content: string) =>
    request<{ message_id: string; conversation_id: string; status: string }>("/api/widget/messages", {
      method: "POST",
      body: JSON.stringify({
        site_key: "site_demo",
        conversation_id: conversationId,
        visitor_id: visitorId,
        client_message_id: crypto.randomUUID(),
        content,
      }),
    }),
  listConversationMessages: (token: string, conversationId: string) =>
    request<{ items: Message[] }>(`/api/admin/conversations/${conversationId}/messages`, {
      headers: { Authorization: `Bearer ${token}` },
    }),
  sendAdminMessage: (token: string, conversationId: string, content: string) =>
    request<Message>(`/api/admin/conversations/${conversationId}/messages`, {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
      body: JSON.stringify({ content }),
    }),
  updateConversation: (token: string, conversationId: string, data: { status: string }) =>
    request<Conversation>(`/api/admin/conversations/${conversationId}`, {
      method: "PATCH",
      headers: { Authorization: `Bearer ${token}` },
      body: JSON.stringify(data),
    }),
  acceptHandoff: (token: string, conversationId: string) =>
    request<{ accepted: boolean }>(`/api/admin/conversations/${conversationId}/accept-handoff`, {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
      body: JSON.stringify({ agent_id: "admin" }),
    }),
  listTickets: (token: string, params?: { status?: string; assigned_to?: string }) => {
    const query = new URLSearchParams();
    if (params?.status) query.set("status", params.status);
    if (params?.assigned_to) query.set("assigned_to", params.assigned_to);
    return request<{ items: Ticket[]; total: number; page: number; page_size: number }>(
      `/api/admin/tickets${query.toString() ? "?" + query.toString() : ""}`,
      { headers: adminHeaders(token) }
    );
  },
  getTicket: (token: string, ticketId: string) =>
    request<Ticket>(`/api/admin/tickets/${ticketId}`, { headers: adminHeaders(token) }),
  createTicket: (token: string, payload: { conversation_id?: string; title: string; description: string; category: string; priority: string }) =>
    request<Ticket>("/api/admin/tickets", {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),
  updateTicket: (token: string, ticketId: string, payload: { status?: string; assigned_to?: string }) =>
    request<Ticket>(`/api/admin/tickets/${ticketId}`, {
      method: "PATCH",
      headers: adminHeaders(token),
      body: JSON.stringify(payload),
    }),
  resolveTicket: (token: string, ticketId: string, resolution: string) =>
    request<Ticket>(`/api/admin/tickets/${ticketId}/resolve`, {
      method: "POST",
      headers: adminHeaders(token),
      body: JSON.stringify({ resolution }),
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
