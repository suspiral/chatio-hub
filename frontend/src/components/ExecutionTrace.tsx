import { useState, type ComponentType } from "react";
import { BrainCircuit, Check, ChevronDown, Circle, Database, FileText, MessageSquare, Sparkles, Star, Target, Wrench, X } from "lucide-react";
import { ReasoningTrace as ReasoningTraceType } from "../types/reasoning";

interface ExecutionTraceProps {
  trace: ReasoningTraceType;
  defaultExpanded?: boolean;
}

const stepIcons: Record<string, ComponentType<{ className?: string; strokeWidth?: number }>> = {
  intent: Target,
  memory: Database,
  tool: Wrench,
  reasoning: BrainCircuit,
  generate: Sparkles,
};

export function ExecutionTrace({ trace, defaultExpanded = false }: ExecutionTraceProps) {
  const [expanded, setExpanded] = useState(defaultExpanded);

  const formatDuration = (ms: number) => ms < 1000 ? `${ms} 毫秒` : `${(ms / 1000).toFixed(2)} 秒`;

  return (
    <div className="mt-2 rounded-md border bg-background">
      <button
        type="button"
        onClick={() => setExpanded(!expanded)}
        aria-expanded={expanded}
        className="group flex w-full items-center justify-between rounded-t-lg px-4 py-2.5 text-left transition-colors hover:bg-accent"
      >
        <span className="flex flex-wrap items-center gap-2 text-sm font-medium text-foreground">
          <BrainCircuit className="h-4 w-4 text-primary" strokeWidth={1.8} />
          <span>执行轨迹</span>
          <span className="text-xs font-normal text-muted-foreground">{trace.steps.length} 步骤 · {formatDuration(trace.total_time_ms)}</span>
        </span>
          <ChevronDown className={`h-4 w-4 text-muted-foreground transition-transform group-hover:text-foreground ${expanded ? "rotate-180" : ""}`} strokeWidth={2} />
      </button>

      {expanded && (
        <div className="space-y-3 px-4 pb-4">
          <div className="relative space-y-4 pl-6 pt-2">
            {trace.steps.map((step, index) => {
              const StepIcon = stepIcons[step.type] || Circle;
              return (
                <div key={`${step.type}-${index}`} className="relative">
                  {index < trace.steps.length - 1 && <div className="absolute left-[-18px] top-8 h-full w-px bg-border" />}
                  <div className="absolute left-[-27px] top-1 flex h-6 w-6 items-center justify-center rounded-full border-2 border-border bg-card text-muted-foreground shadow-sm">
                    <StepIcon className="h-3.5 w-3.5" strokeWidth={1.8} />
                  </div>
                  <div className="rounded-md border bg-card p-3">
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0 flex-1">
                        <div className="text-sm font-medium text-foreground">{step.title}</div>
                        <div className="mt-1 break-words text-sm text-muted-foreground">{step.content}</div>
                      </div>
                      <div className="shrink-0 whitespace-nowrap text-xs text-muted-foreground">{formatDuration(step.duration_ms)}</div>
                    </div>

                    {step.data?.memories && Array.isArray(step.data.memories) && step.data.memories.length > 0 && (
                      <div className="mt-3 space-y-1.5">
                        {step.data.memories.slice(0, 3).map((mem: any, memoryIndex: number) => {
                          const MemoryIcon = mem.type === "fact" ? FileText : mem.type === "preference" ? Star : MessageSquare;
                          return (
                            <div key={memoryIndex} className="flex items-start gap-2 rounded border border-primary/20 bg-card/80 p-2 text-xs">
                              <MemoryIcon className="h-3.5 w-3.5 shrink-0 text-muted-foreground" strokeWidth={1.8} />
                              <span className="line-clamp-2 flex-1 leading-relaxed text-foreground/80">{mem.content}</span>
                              <span className="shrink-0 font-medium text-muted-foreground">{(mem.importance * 100).toFixed(0)}%</span>
                            </div>
                          );
                        })}
                      </div>
                    )}

                    {step.type === "tool" && step.data?.status && (
                      <div className="mt-2">
                        <span className={`inline-flex items-center gap-1 rounded border px-2 py-1 text-xs font-medium ${step.data.status === "success" ? "border-emerald-200 bg-emerald-100 text-emerald-700" : "border-red-200 bg-red-100 text-red-700"}`}>
                          {step.data.status === "success" ? <Check className="h-3 w-3" /> : <X className="h-3 w-3" />}
                          {step.data.status === "success" ? "成功" : "失败"}
                        </span>
                      </div>
                    )}
                  </div>
                </div>
              );
            })}
          </div>

          {trace.token_usage && (
            <div className="rounded border bg-card px-3 py-2 text-xs text-muted-foreground">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span>词元使用：</span>
                <span className="font-mono">
                  输入 {trace.token_usage.prompt_tokens} + 输出 {trace.token_usage.completion_tokens} = 总计 {trace.token_usage.total_tokens}
                </span>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
