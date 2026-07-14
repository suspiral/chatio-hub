import { useState } from 'react';
import { ReasoningTrace as ReasoningTraceType } from '../types/reasoning';

interface ReasoningTraceProps {
  trace: ReasoningTraceType;
}

export function ReasoningTrace({ trace }: ReasoningTraceProps) {
  const [expanded, setExpanded] = useState(false);

  const getStepIcon = (type: string) => {
    switch (type) {
      case 'intent':
        return '🎯';
      case 'memory':
        return '📚';
      case 'tool':
        return '🛠️';
      case 'reasoning':
        return '🧠';
      case 'generate':
        return '✨';
      default:
        return '•';
    }
  };

  const getStepColor = (type: string) => {
    switch (type) {
      case 'intent':
        return 'border-blue-200 bg-blue-50';
      case 'memory':
        return 'border-purple-200 bg-purple-50';
      case 'tool':
        return 'border-orange-200 bg-orange-50';
      case 'reasoning':
        return 'border-green-200 bg-green-50';
      case 'generate':
        return 'border-pink-200 bg-pink-50';
      default:
        return 'border-slate-200 bg-white';
    }
  };

  const formatDuration = (ms: number) => {
    if (ms < 1000) return `${ms}ms`;
    return `${(ms / 1000).toFixed(2)}s`;
  };

  return (
    <div className="mt-2 rounded-lg border border-slate-200 bg-slate-50 shadow-sm">
      {/* 折叠/展开头部 */}
      <button
        onClick={() => setExpanded(!expanded)}
        className="w-full px-4 py-2.5 flex items-center justify-between hover:bg-slate-100 transition-colors rounded-t-lg group"
      >
        <span className="text-sm font-medium text-slate-700 flex items-center gap-2">
          <span className="text-base">🧠</span>
          <span>推理过程</span>
          <span className="text-xs text-slate-500 font-normal">
            {trace.steps.length} 步骤 · {formatDuration(trace.total_time_ms)}
          </span>
        </span>
        <svg
          className={`w-4 h-4 transition-transform text-slate-400 group-hover:text-slate-600 ${
            expanded ? 'rotate-180' : ''
          }`}
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      {/* 展开内容 */}
      {expanded && (
        <div className="px-4 pb-4 space-y-3">
          {/* 时间轴 */}
          <div className="relative pl-6 space-y-4 pt-2">
            {trace.steps.map((step, index) => (
              <div key={index} className="relative">
                {/* 连接线 */}
                {index < trace.steps.length - 1 && (
                  <div className="absolute left-[-18px] top-8 w-0.5 h-full bg-gradient-to-b from-slate-300 to-slate-200" />
                )}

                {/* 步骤图标 */}
                <div className="absolute left-[-26px] top-1 w-6 h-6 flex items-center justify-center text-sm bg-white rounded-full border-2 border-slate-200 shadow-sm">
                  {getStepIcon(step.type)}
                </div>

                {/* 步骤内容 */}
                <div className={`rounded-lg border p-3 ${getStepColor(step.type)}`}>
                  <div className="flex items-start justify-between gap-2">
                    <div className="flex-1 min-w-0">
                      <div className="font-medium text-sm text-slate-900">
                        {step.title}
                      </div>
                      <div className="text-sm text-slate-600 mt-1 break-words">
                        {step.content}
                      </div>
                    </div>
                    <div className="text-xs text-slate-400 whitespace-nowrap shrink-0">
                      {formatDuration(step.duration_ms)}
                    </div>
                  </div>

                  {/* 额外数据 - 记忆检索 */}
                  {step.data?.memories && Array.isArray(step.data.memories) && step.data.memories.length > 0 && (
                    <div className="mt-3 space-y-1.5">
                      {step.data.memories.slice(0, 3).map((mem: any, i: number) => (
                        <div key={i} className="text-xs flex items-start gap-2 p-2 bg-white/80 rounded border border-purple-100">
                          <span className="text-sm shrink-0">
                            {mem.type === 'fact' && '📝'}
                            {mem.type === 'preference' && '⭐'}
                            {mem.type === 'context' && '💬'}
                          </span>
                          <span className="flex-1 text-slate-700 leading-relaxed line-clamp-2">{mem.content}</span>
                          <span className="text-xs text-slate-400 shrink-0 font-medium">
                            {(mem.importance * 100).toFixed(0)}%
                          </span>
                        </div>
                      ))}
                    </div>
                  )}

                  {/* 额外数据 - 工具调用 */}
                  {step.type === 'tool' && step.data?.status && (
                    <div className="mt-2">
                      <span className={`inline-flex items-center gap-1 px-2 py-1 rounded text-xs font-medium ${
                        step.data.status === 'success'
                          ? 'bg-green-100 text-green-700 border border-green-200'
                          : 'bg-red-100 text-red-700 border border-red-200'
                      }`}>
                        {step.data.status === 'success' ? '✓' : '✗'}
                        {step.data.status === 'success' ? '成功' : '失败'}
                      </span>
                    </div>
                  )}
                </div>
              </div>
            ))}
          </div>

          {/* 统计信息 */}
          {trace.token_usage && (
            <div className="flex flex-wrap items-center gap-3 pt-3 border-t border-slate-200 text-xs text-slate-600">
              <div className="flex items-center gap-1">
                <span>⏱️</span>
                <span>总耗时:</span>
                <span className="font-medium text-slate-900">{formatDuration(trace.total_time_ms)}</span>
              </div>
              <div className="flex items-center gap-1">
                <span>🪙</span>
                <span>Token:</span>
                <span className="font-medium text-slate-900">{trace.token_usage.total_tokens}</span>
              </div>
              <div className="text-slate-400">
                (输入 {trace.token_usage.prompt_tokens} + 输出 {trace.token_usage.completion_tokens})
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
