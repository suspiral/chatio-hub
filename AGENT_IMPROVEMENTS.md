# 🤖 Agent 功能评估 + 改进建议

> **注意**：本文档写于早期阶段，部分建议已实现，部分内容提到的 `create_ticket` 工具已移除。保留此文档作为历史参考。

## ❌ 当前 Agent 的问题

### 1. 记忆管理太简单

**当前实现**:
```go
// context.go
maxRecentMessages: 10  // 只取最近10条消息
```

**问题**:
- ❌ **无长期记忆** - 超过10条就忘了
- ❌ **无记忆优先级** - 重要信息和闲聊一视同仁
- ❌ **Summarizer 触发太晚** - 15条消息才触发,而且是异步的
- ❌ **无记忆检索** - 不能"用户之前说过什么"

**面试官会问**:
```
"如果用户说'我刚才告诉过你我的订单号是 12345',
但那条消息在第 11 条,超出了 10 条窗口,
你的 Agent 还能记得吗?"

答案: ❌ 记不得
```

---

### 2. 上下文管理太粗糙

**当前实现**:
```go
TokenBudget struct {
    SystemPrompt:   500
    Summary:        800
    Knowledge:      1500
    RecentMessages: 2500
    ToolResults:    1000
}

// 简单截断
func (cm *ContextManager) truncate(text string, budget int) string {
    targetChars := budget * 4
    return text[:targetChars] + "..."  // 直接切!
}
```

**问题**:
- ❌ **固定预算** - 不考虑实际 token 使用
- ❌ **暴力截断** - 可能切断关键信息
- ❌ **无动态调整** - 知识库没用完的 token 不能给历史消息

---

### 3. 工具调用太基础

**当前实现**:
```go
maxToolCalls: 3  // 最多3轮

// runtime.go
for iter := 0; ; iter++ {
    if iter >= maxToolCalls && len(toolCalls) > 0 {
        break  // 超过次数就强制停止
    }
}
```

**问题**:
- ❌ **无工具选择策略** - 不知道什么时候该用哪个工具
- ❌ **无失败重试** - 工具调用失败就结束了
- ❌ **无依赖关系** - 不能"先搜知识库,如果没结果再创建工单"
- ❌ **无成本考虑** - 不管 API 调用费用,无脑调用

---

### 4. System Prompt 太简单

**当前实现**:
```go
func (cm *ContextManager) buildSystemPrompt() string {
    return "你是网站客服助手。回答要简洁、准确、礼貌；如果知识库没有答案，不要编造。"
}
```

**问题**:
- ❌ **无个性化** - 所有客户都一样
- ❌ **无角色定义** - 不知道自己的权限和限制
- ❌ **无示例** - 没有 few-shot examples
- ❌ **无约束** - 不知道什么时候该转人工

---

### 5. 无 Planning 能力

**当前实现**:
```go
// 直接调用 AI,没有规划步骤
resp, err := r.aiProvider.GenerateReply(ctx, ai.GenerateReplyRequest{...})
```

**问题**:
- ❌ **无思考链(CoT)** - 不会"先想后答"
- ❌ **无任务分解** - 复杂问题不会拆解
- ❌ **无自我反思** - 不会检查自己的答案

---

## 🎯 应该加的高级功能

### 1. **长期记忆系统** (重要!)

#### 1.1 记忆类型分层
```
短期记忆 (Session Memory)
  - 当前对话的最近消息
  - 存储: 内存/Redis
  - 时效: 对话期间

工作记忆 (Working Memory)  ← 当前只有这个
  - 近期交互的消息
  - 存储: PostgreSQL
  - 时效: 最近 N 条

长期记忆 (Long-term Memory)  ← 缺失!
  - 用户信息/偏好/历史问题
  - 存储: PostgreSQL + 向量索引
  - 时效: 永久
```

#### 1.2 记忆检索 (类似 MemGPT)
```go
type MemoryRetriever struct {
    vectorStore VectorStore
}

// 根据当前问题检索相关记忆
func (mr *MemoryRetriever) Retrieve(ctx context.Context, query string, limit int) ([]Memory, error) {
    // 1. 向量检索相似的历史对话
    embedding := mr.embedder.Embed(query)
    memories := mr.vectorStore.Search(embedding, limit)
    
    // 2. 按重要性 + 时效性排序
    ranked := mr.rankMemories(memories, query)
    
    return ranked[:limit], nil
}
```

#### 1.3 记忆重要性评分
```go
type Memory struct {
    Content     string
    Timestamp   time.Time
    Importance  float64  // 0-1,由 LLM 评估
    AccessCount int      // 被访问次数
}

// 自动评估记忆重要性
func (mr *MemoryRetriever) EvaluateImportance(memory Memory) float64 {
    // 使用 LLM 评估这条消息的重要性
    prompt := fmt.Sprintf("评估这条消息的重要性(0-1):\n%s", memory.Content)
    // ...
}
```

---

### 2. **智能上下文窗口管理** (重要!)

#### 2.1 动态 Token 分配
```go
type DynamicContextManager struct {
    maxTokens int  // 模型的上下文窗口
}

func (dcm *DynamicContextManager) Allocate(
    systemPrompt string,
    memories []Memory,
    knowledge []FAQ,
    tools []Tool,
) ContextWindow {
    
    available := dcm.maxTokens
    
    // 1. 优先级排序
    priorities := []struct{
        name   string
        tokens int
        priority int
    }{
        {"system_prompt", len(systemPrompt)/4, 10},  // 最高优先级
        {"current_message", len(currentMsg)/4, 9},
        {"tool_results", estimateToolTokens(), 8},
        {"recent_messages", estimateRecentTokens(), 7},
        {"long_term_memory", estimateMemoryTokens(), 6},
        {"knowledge", estimateKnowledgeTokens(), 5},
    }
    
    // 2. 贪心分配,优先级高的先拿 token
    window := ContextWindow{}
    for _, p := range priorities {
        if available >= p.tokens {
            window.Add(p.name, p.tokens)
            available -= p.tokens
        } else {
            // 部分分配
            window.Add(p.name, available)
            break
        }
    }
    
    return window
}
```

#### 2.2 智能摘要 (当前太简单)
```go
// 当前: 15条消息才触发,而且是异步的
// 问题: 用户等不及,已经忘记上下文了

// 改进: 滚动摘要 (Rolling Summary)
type RollingSummarizer struct {
    chunkSize     int  // 每 5 条消息摘要一次
    summaries     []string
    lastMessageID string
}

// 每隔几条消息就增量摘要
func (rs *RollingSummarizer) Update(messages []Message) string {
    newMessages := rs.getNewMessages(messages)
    
    if len(newMessages) >= rs.chunkSize {
        // 摘要新消息
        newSummary := rs.summarize(newMessages)
        rs.summaries = append(rs.summaries, newSummary)
        
        // 如果摘要太多,对摘要再摘要
        if len(rs.summaries) > 5 {
            metaSummary := rs.summarize(rs.summaries)
            rs.summaries = []string{metaSummary}
        }
    }
    
    return strings.Join(rs.summaries, "\n\n")
}
```

---

### 3. **Planning + Reasoning** (重要!)

#### 3.1 ReACT 模式 (Reason + Act)
```go
// 当前: 直接调用工具
// 改进: 先思考,再行动

type ReACTAgent struct {
    maxSteps int
}

func (agent *ReACTAgent) Run(ctx context.Context, task string) (string, error) {
    thought := ""
    
    for step := 0; step < agent.maxSteps; step++ {
        // 1. Thought: 思考下一步做什么
        thought = agent.think(ctx, task, thought)
        
        // 2. Act: 决定是否需要使用工具
        action, shouldAct := agent.decide(thought)
        if !shouldAct {
            break  // 不需要工具,直接回答
        }
        
        // 3. Observe: 执行工具并观察结果
        result := agent.executeTool(ctx, action)
        
        // 4. 更新思考
        thought += fmt.Sprintf("\nObservation: %s", result)
    }
    
    // 5. 基于所有思考和观察,生成最终答案
    return agent.answer(ctx, task, thought)
}

// 示例输出:
// Thought: 用户问价格,我需要先搜索知识库
// Action: knowledge_search(query="产品价格")
// Observation: 找到价格为 99 元
// Thought: 已找到价格,可以直接回答了
// Answer: 产品价格是 99 元
```

#### 3.2 Chain-of-Thought (CoT)
```go
// 当前: 直接生成答案
// 改进: 让 LLM 一步步思考

systemPrompt := `你是客服助手。回答问题时,请按以下步骤思考:

1. 理解问题: 用户在问什么?
2. 分析需求: 需要什么信息才能回答?
3. 检索信息: 从知识库/工具获取信息
4. 组织答案: 如何清晰准确地回答?

最后给出最终答案。`

// LLM 输出示例:
// <思考>
// 1. 理解: 用户问订单状态
// 2. 需求: 需要订单号和查询系统
// 3. 检索: 调用 order_lookup 工具
// 4. 组织: 告诉用户订单状态和预计送达时间
// </思考>
//
// <答案>
// 您的订单 #12345 正在配送中,预计明天送达。
// </答案>
```

---

### 4. **记忆控制策略**

#### 4.1 遗忘机制
```go
type MemoryManager struct {
    decayFactor float64  // 遗忘衰减系数
}

// 根据时间和重要性决定是否保留记忆
func (mm *MemoryManager) ShouldKeep(memory Memory) bool {
    // 时间衰减
    age := time.Since(memory.Timestamp).Hours()
    timeScore := math.Exp(-age / 168.0)  // 一周衰减到 37%
    
    // 重要性加权
    finalScore := memory.Importance * 0.7 + timeScore * 0.3
    
    // 访问次数加成
    if memory.AccessCount > 5 {
        finalScore += 0.1
    }
    
    return finalScore > 0.3  // 阈值
}
```

#### 4.2 记忆合并
```go
// 相似的记忆合并,节省存储
func (mm *MemoryManager) MergeSimilar(memories []Memory) []Memory {
    clusters := mm.clusterBySimilarity(memories, 0.85)
    
    var merged []Memory
    for _, cluster := range clusters {
        if len(cluster) == 1 {
            merged = append(merged, cluster[0])
        } else {
            // 用 LLM 合并多条记忆
            mergedContent := mm.llmMerge(cluster)
            merged = append(merged, Memory{
                Content:    mergedContent,
                Importance: maxImportance(cluster),
                Timestamp:  cluster[0].Timestamp,
            })
        }
    }
    
    return merged
}
```

---

### 5. **工具使用优化**

#### 5.1 工具选择策略
```go
type ToolSelector struct {
    costModel map[string]float64  // 每个工具的成本
}

// 根据任务选择最合适的工具
func (ts *ToolSelector) Select(ctx context.Context, task string, availableTools []Tool) (Tool, error) {
    // 1. 让 LLM 评估每个工具的适用性
    scores := make(map[string]float64)
    for _, tool := range availableTools {
        prompt := fmt.Sprintf(
            "任务: %s\n工具: %s\n这个工具适合这个任务吗? (0-1)",
            task, tool.Description,
        )
        score := ts.llmEvaluate(ctx, prompt)
        scores[tool.Name] = score
    }
    
    // 2. 考虑成本和效果,选择最优工具
    bestTool := availableTools[0]
    bestScore := scores[bestTool.Name] / ts.costModel[bestTool.Name]
    
    for _, tool := range availableTools[1:] {
        score := scores[tool.Name] / ts.costModel[tool.Name]
        if score > bestScore {
            bestTool = tool
            bestScore = score
        }
    }
    
    return bestTool, nil
}
```

#### 5.2 工具失败处理
```go
// 当前: 工具失败就直接返回错误
// 改进: 重试 + 降级策略

func (agent *Agent) executeToolWithRetry(ctx context.Context, tool Tool, params map[string]any) (string, error) {
    maxRetries := 3
    
    for attempt := 0; attempt < maxRetries; attempt++ {
        result, err := tool.Execute(ctx, params)
        if err == nil {
            return result, nil
        }
        
        // 根据错误类型决定是否重试
        if isRetryable(err) {
            time.Sleep(time.Second * time.Duration(attempt+1))  // 指数退避
            continue
        } else {
            break  // 不可重试的错误,立即退出
        }
    }
    
    // 所有重试都失败,尝试降级策略
    return agent.fallbackStrategy(ctx, tool, params)
}

func (agent *Agent) fallbackStrategy(ctx context.Context, tool Tool, params map[string]any) (string, error) {
    switch tool.Name {
    case "knowledge_search":
        // 降级到关键词搜索
        return agent.keywordSearch(ctx, params["query"].(string))
    case "create_ticket":
        // 降级到转人工
        return "我无法创建工单,正在为您转接人工客服...", nil
    default:
        return "", fmt.Errorf("tool failed and no fallback available")
    }
}
```

---

## 📊 改进优先级

### 🔴 高优先级 (面试必问)

1. **长期记忆系统**
   - 用向量数据库存储历史对话
   - 实现记忆检索和重要性评分
   - **为什么**: "用户提到的订单号在第 11 条消息"这种问题,当前完全回答不了

2. **Planning / ReACT 模式**
   - 加入 Thought → Action → Observation 流程
   - 让 Agent 会"思考"
   - **为什么**: 当前只是"调 API",不是真正的 Agent

3. **智能上下文管理**
   - 动态 Token 分配
   - 滚动摘要
   - **为什么**: 当前固定预算太死板,长对话会丢信息

---

### 🟡 中优先级 (加分项)

4. **Chain-of-Thought**
   - System Prompt 加入思考步骤
   - 让输出更可解释
   - **为什么**: 面试官喜欢看"AI 怎么思考的"

5. **工具使用优化**
   - 工具选择策略
   - 失败重试和降级
   - **为什么**: 展示工程能力

---

### 🟢 低优先级 (锦上添花)

6. **记忆遗忘和合并**
7. **多模态支持** (图片/语音)
8. **个性化 System Prompt**

---

## 🎤 面试话术

### 当前版本(不够)
```
"我实现了一个 Agent,支持工具调用和 RAG 检索"

面试官:"记忆怎么管理的?"
你:"最近 10 条消息..."

面试官: 😐 (太基础了)
```

### 改进后版本(有深度)
```
"我实现了一个 AI Agent,采用 ReACT 架构:

1. 记忆系统:
   - 短期记忆(最近10条) + 长期记忆(向量检索)
   - 自动评估记忆重要性,保留关键信息
   
2. Planning:
   - Thought → Action → Observation 循环
   - Chain-of-Thought 让推理过程可见
   
3. 上下文管理:
   - 动态 Token 分配,高优先级内容先放
   - 滚动摘要,长对话不丢信息
   
4. 工具策略:
   - 根据成本和效果选择工具
   - 失败重试 + 降级策略

现在能处理'用户在20条消息前提到的订单号'这种问题,
而且 Agent 会先思考再行动,输出更可解释。"

面试官: 😍 (这才是 Agent!)
```

---

## 🎯 2周实现计划

### Week 1

#### Day 1-2: 长期记忆系统
```go
// 1. 数据库表
CREATE TABLE conversation_memories (
    id UUID PRIMARY KEY,
    conversation_id UUID,
    content TEXT,
    embedding vector(768),
    importance FLOAT,
    created_at TIMESTAMP
);

CREATE INDEX ON conversation_memories 
USING ivfflat (embedding vector_cosine_ops);

// 2. 实现记忆检索
type MemoryRetriever struct {
    repos *repository.Repository
    embedder embedding.Embedder
}

func (mr *MemoryRetriever) Retrieve(ctx context.Context, query string, limit int) ([]Memory, error) {
    // 向量检索相关记忆
}
```

#### Day 3-4: ReACT 循环
```go
// 改造 runtime.go
func (r *Runtime) RunWithReACT(ctx context.Context, req RunRequest) (*RunResult, error) {
    thought := ""
    
    for step := 0; step < maxSteps; step++ {
        // Thought
        thought = r.think(ctx, req, thought)
        
        // Action
        action, done := r.decideAction(thought)
        if done {
            break
        }
        
        // Observation
        result := r.executeTool(ctx, action)
        thought += fmt.Sprintf("\nObs: %s", result)
    }
    
    return r.generateAnswer(ctx, req, thought)
}
```

#### Day 5-7: 动态上下文管理
```go
type DynamicContextManager struct {
    maxTokens int
    priorities map[string]int
}

func (dcm *DynamicContextManager) Build(
    systemPrompt string,
    longTermMemory []Memory,
    shortTermMemory []Message,
    knowledge []FAQ,
) Context {
    // 动态分配 token
}
```

---

### Week 2

#### Day 8-10: Chain-of-Thought
```go
// 改进 System Prompt
systemPrompt := `你是客服助手。回答问题时:

1. 先在 <思考> 标签中分析:
   - 用户需求是什么?
   - 需要什么信息?
   - 如何获取信息?

2. 再在 <答案> 标签中给出回复

示例:
<思考>
用户问价格 → 需要搜索知识库 → 调用 knowledge_search
</思考>
<答案>
产品价格是 99 元
</答案>
`
```

#### Day 11-12: 工具选择和重试
```go
// 工具选择器
type ToolSelector struct {
    costModel map[string]float64
}

// 重试机制
func executeWithRetry(tool Tool, maxRetries int) (string, error) {
    // ...
}
```

#### Day 13-14: 测试和文档
- 写单元测试
- 更新 README
- 画架构图

---

## 📝 总结

### 当前问题
- ❌ **记忆**: 只有工作记忆(10条),无长期记忆
- ❌ **Planning**: 无思考过程,直接调用
- ❌ **上下文**: 固定预算,暴力截断
- ❌ **工具**: 无选择策略,无失败处理

### 应该达到的水平
- ✅ **记忆**: 短期 + 长期,向量检索
- ✅ **Planning**: ReACT (Thought → Action → Observation)
- ✅ **上下文**: 动态分配 + 滚动摘要
- ✅ **工具**: 智能选择 + 重试降级

### 面试效果
- **改进前**: "实现了工具调用" → 🤷 太基础
- **改进后**: "长期记忆 + ReACT + CoT + 动态上下文" → 😍 有深度!

---

**建议: 优先实现长期记忆 + ReACT,这两个最重要!** 🚀
