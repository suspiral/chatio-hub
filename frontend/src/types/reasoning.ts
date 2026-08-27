// Admin-only: Full execution trace with internal details
export interface ReasoningTrace {
  steps: ReasoningStep[];
  total_time_ms: number;
  token_usage?: TokenUsage;
}

export interface ReasoningStep {
  type: 'intent' | 'memory' | 'tool' | 'reasoning' | 'generate';
  timestamp: string;
  title: string;
  content: string;
  data?: Record<string, any>;
  duration_ms: number;
}

// Public: Sanitized processing trace for widget/visitor
export interface PublicProcessingTrace {
  steps: PublicProcessingStep[];
  total_time_ms: number;
}

export interface PublicProcessingStep {
  type: 'understanding' | 'search' | 'tool' | 'generating';
  title: string;
  tool_name?: string;
  status: 'success' | 'failed' | 'skipped';
  summary: string;
  duration_ms: number;
}

export interface TokenUsage {
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
}

// Message type extended with execution trace (admin)
export interface Message {
  id: string;
  conversation_id: string;
  content: string;
  sender_type: 'visitor' | 'assistant' | 'admin' | 'system';
  created_at: string;
  reasoning_trace?: ReasoningTrace;
  streaming?: boolean;
  stream_id?: string;
}

// Widget message type with public processing trace
export interface WidgetMessage {
  id: string;
  conversation_id: string;
  content: string;
  sender_type: 'visitor' | 'assistant' | 'admin';
  created_at: string;
  processing_trace?: PublicProcessingTrace;
}

// SSE message event (admin)
export interface MessagePushEvent {
  conversation_id: string;
  message_id: string;
  content: string;
  sender_type: string;
  created_at: string;
  reasoning_trace?: ReasoningTrace;
}

// SSE message event (widget)
export interface WidgetMessagePushEvent {
  conversation_id: string;
  message_id: string;
  content: string;
  sender_type: string;
  created_at: string;
  processing_trace?: PublicProcessingTrace;
}
