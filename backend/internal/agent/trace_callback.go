package agent

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components"
	einomodel "github.com/cloudwego/eino/components/model"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	"chatio-hub/backend/internal/model"
)

type modelStartTimeKey struct{}

type toolCallbackMeta struct {
	stepID    string
	toolName  string
	startedAt time.Time
}

type toolMetaKey struct{}

// traceCollector 通过 Eino Callbacks 自动收集每轮 ChatModel 调用的耗时、Token 用量与生成轨迹，
// 并在工具组件开始/结束时实时向 StepStreamObserver 推送进度事件。
type traceCollector struct {
	mu           sync.Mutex
	settings     model.AIProviderSettings
	guard        *runGuard
	stepObserver StepStreamObserver
	stepSeq      atomic.Int64
	round        int
	inputTokens  int
	outputTokens int
	wg           sync.WaitGroup
}

func newTraceCollector(
	settings model.AIProviderSettings,
	guard *runGuard,
	observer ReplyStreamObserver,
) *traceCollector {
	var stepObserver StepStreamObserver
	if so, ok := observer.(StepStreamObserver); ok {
		stepObserver = so
	}
	return &traceCollector{
		settings:     settings,
		guard:        guard,
		stepObserver: stepObserver,
	}
}

func (c *traceCollector) buildCallbackHandler() callbacks.Handler {
	return callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, _ callbacks.CallbackInput) context.Context {
			if info == nil {
				return ctx
			}
			switch info.Component {
			case components.ComponentOfChatModel:
				return context.WithValue(ctx, modelStartTimeKey{}, time.Now())
			case components.ComponentOfTool:
				meta := toolCallbackMeta{
					stepID:    fmt.Sprintf("step-%d", c.stepSeq.Add(1)),
					toolName:  strings.TrimSpace(info.Name),
					startedAt: time.Now(),
				}
				if c.stepObserver != nil && meta.toolName != "" {
					c.stepObserver.OnStep(ctx, StreamStepEvent{
						StepID:      meta.stepID,
						ToolName:    meta.toolName,
						Status:      "running",
						ResultCount: -1,
					})
				}
				return context.WithValue(ctx, toolMetaKey{}, meta)
			}
			return ctx
		}).
		OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			if info == nil {
				return ctx
			}
			switch info.Component {
			case components.ComponentOfChatModel:
				startedAt := startTimeFromContext(ctx)
				mo := einomodel.ConvCallbackOutput(output)
				var toolCount int
				var inTok, outTok int
				if mo != nil {
					if mo.Message != nil {
						toolCount = len(mo.Message.ToolCalls)
					}
					inTok, outTok = extractModelCallbackTokens(mo)
				}
				c.recordModelRound(startedAt, toolCount, false, inTok, outTok)
			case components.ComponentOfTool:
				c.emitToolFinished(ctx, info, output, nil)
			}
			return ctx
		}).
		OnErrorFn(func(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
			if info != nil && info.Component == components.ComponentOfTool {
				c.emitToolFinished(ctx, info, nil, err)
			}
			return ctx
		}).
		OnEndWithStreamOutputFn(func(
			ctx context.Context,
			info *callbacks.RunInfo,
			output *schema.StreamReader[callbacks.CallbackOutput],
		) context.Context {
			if info == nil || info.Component != components.ComponentOfChatModel {
				output.Close()
				return ctx
			}
			startedAt := startTimeFromContext(ctx)
			c.wg.Add(1)
			go func() {
				defer c.wg.Done()
				defer output.Close()

				var toolCount int
				var inTok, outTok int
				for {
					item, err := output.Recv()
					if err == io.EOF {
						break
					}
					if err != nil {
						break
					}
					mo := einomodel.ConvCallbackOutput(item)
					if mo == nil {
						continue
					}
					if mo.Message != nil && len(mo.Message.ToolCalls) > toolCount {
						toolCount = len(mo.Message.ToolCalls)
					}
					if p, comp := extractModelCallbackTokens(mo); p > 0 || comp > 0 {
						inTok = p
						outTok = comp
					}
				}
				c.recordModelRound(startedAt, toolCount, true, inTok, outTok)
			}()
			return ctx
		}).
		Build()
}

func (c *traceCollector) emitToolFinished(
	ctx context.Context,
	info *callbacks.RunInfo,
	output callbacks.CallbackOutput,
	runErr error,
) {
	if c.stepObserver == nil {
		return
	}
	meta, ok := ctx.Value(toolMetaKey{}).(toolCallbackMeta)
	if !ok {
		meta = toolCallbackMeta{
			stepID:    fmt.Sprintf("step-%d", c.stepSeq.Add(1)),
			toolName:  strings.TrimSpace(info.Name),
			startedAt: time.Now(),
		}
	}
	if meta.toolName == "" {
		return
	}

	responseText := ""
	if to := einotool.ConvCallbackOutput(output); to != nil {
		responseText = to.Response
	}

	status := "success"
	switch {
	case runErr != nil || strings.HasPrefix(responseText, "error:"):
		status = "failed"
	case strings.Contains(responseText, "已经执行过") ||
		strings.Contains(responseText, "调用次数已达上限") ||
		strings.Contains(responseText, "工具调用阶段已经结束"):
		status = "skipped"
	}

	resultCount := -1
	if meta.toolName == "knowledge_search" && status == "success" {
		resultCount = extractKnowledgeCountFromOutput(responseText)
	}

	c.stepObserver.OnStep(ctx, StreamStepEvent{
		StepID:      meta.stepID,
		ToolName:    meta.toolName,
		Status:      status,
		DurationMS:  time.Since(meta.startedAt).Milliseconds(),
		ResultCount: resultCount,
	})
}

// wait 阻塞至所有异步流式回调完成统计，避免 Run 返回时丢失最后一轮 Token 用量或竞态读写。
func (c *traceCollector) wait() {
	c.wg.Wait()
}

func (c *traceCollector) addTokens(inputTokens, outputTokens int) {
	c.mu.Lock()
	c.inputTokens += inputTokens
	c.outputTokens += outputTokens
	c.mu.Unlock()
}

func (c *traceCollector) tokens() (int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.inputTokens, c.outputTokens
}

func (c *traceCollector) recordModelRound(
	startedAt time.Time,
	toolCount int,
	streamed bool,
	inputTokens int,
	outputTokens int,
) {
	c.mu.Lock()
	c.round++
	round := c.round
	c.inputTokens += inputTokens
	c.outputTokens += outputTokens
	c.mu.Unlock()

	c.guard.appendTraceStep(generationTraceStep(
		startedAt,
		round,
		&c.settings,
		toolCount > 0,
		toolCount,
		streamed,
	))
}

func startTimeFromContext(ctx context.Context) time.Time {
	if startedAt, ok := ctx.Value(modelStartTimeKey{}).(time.Time); ok && !startedAt.IsZero() {
		return startedAt
	}
	return time.Now()
}

func extractModelCallbackTokens(mo *einomodel.CallbackOutput) (int, int) {
	if mo == nil {
		return 0, 0
	}
	if mo.TokenUsage != nil {
		return mo.TokenUsage.PromptTokens, mo.TokenUsage.CompletionTokens
	}
	if mo.Message != nil && mo.Message.ResponseMeta != nil && mo.Message.ResponseMeta.Usage != nil {
		u := mo.Message.ResponseMeta.Usage
		return u.PromptTokens, u.CompletionTokens
	}
	return 0, 0
}

func generationTraceStep(
	startedAt time.Time,
	round int,
	settings *model.AIProviderSettings,
	hasTools bool,
	toolCount int,
	streamed bool,
) ReasoningStep {
	return ReasoningStep{
		Type:      "generate",
		Timestamp: startedAt,
		Title:     fmt.Sprintf("AI 生成回复（第 %d 轮）", round),
		Content:   fmt.Sprintf("调用 %s 模型生成回复", settings.Model),
		Data: map[string]any{
			"model":      settings.Model,
			"provider":   settings.ProviderType,
			"has_tools":  hasTools,
			"tool_count": toolCount,
			"streamed":   streamed,
		},
		Duration: time.Since(startedAt).Milliseconds(),
	}
}
