// Reasoning trace types for visualizing agent's thought process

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

export interface TokenUsage {
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
}

// Message type extended with reasoning trace
export interface Message {
  id: string;
  conversation_id: string;
  content: string;
  sender_type: 'visitor' | 'agent' | 'admin';
  created_at: string;
  reasoning_trace?: ReasoningTrace;
}

// WebSocket message push event
export interface MessagePushEvent {
  conversation_id: string;
  message_id: string;
  content: string;
  sender_type: string;
  created_at: string;
  reasoning_trace?: ReasoningTrace;
}
