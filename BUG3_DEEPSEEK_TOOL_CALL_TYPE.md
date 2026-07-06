# Bug #3: DeepSeek API 400 错误 - ToolCall 缺少 type 字段

## 问题描述

**症状**: AI 无法回复,所有消息返回 fallback:
```
抱歉，我暂时无法生成回复。你可以稍后再试，或联系人工支持继续处理。
```

**Worker 日志错误**:
```
WARN ai reply generation failed ... err="ai generate (round 1): 
openai_compatible api returned status 400: 
{\"error\":{\"message\":\"Failed to deserialize the JSON body into the target type: 
messages[12]: missing field `type` at line 1 column 1445\",
\"type\":\"invalid_request_error\",...}}"
```

---

## 根本原因

DeepSeek API 要求 tool_calls 格式必须包含 `type: "function"` 字段:

**OpenAI 标准格式** (我们发的):
```json
{
  "role": "assistant",
  "content": "...",
  "tool_calls": [
    {
      "id": "call_0_0",
      "function": {
        "name": "hybrid_search",
        "arguments": "{\"query\":\"墨镜价格\"}"
      }
    }
  ]
}
```

**DeepSeek 要求** (严格):
```json
{
  "role": "assistant",
  "content": "...",
  "tool_calls": [
    {
      "id": "call_0_0",
      "type": "function",  // ← 缺少这个字段导致 400!
      "function": {
        "name": "hybrid_search",
        "arguments": "{\"query\":\"墨镜价格\"}"
      }
    }
  ]
}
```

---

## 修复代码

### 1. 修改 ToolCall 结构 (backend/internal/ai/provider.go)

**位置**: Line 31-35

**修改前**:
```go
type ToolCall struct {
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}
```

**修改后**:
```go
type ToolCall struct {
	ID   string `json:"id,omitempty"`
	// Type is "function" for OpenAI-compatible tool calls. Some gateways
	// (DeepSeek) reject the request when this field is missing on tool_calls
	// entries or on tool result messages.
	Type      string          `json:"type,omitempty"`
	Name      string          `json:"name,omitempty"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}
```

---

### 2. 设置 Type="function" (backend/internal/agent/runtime.go)

**位置**: Line 125-134

**修改前**:
```go
assistantCalls := make([]ai.ToolCall, len(resp.ToolCalls))
for i, tc := range resp.ToolCalls {
	id := tc.ID
	if id == "" {
		id = fmt.Sprintf("call_%d_%d", iter, i)
	}
	assistantCalls[i] = ai.ToolCall{ID: id, Name: tc.Name, Arguments: tc.Arguments}
}
```

**修改后**:
```go
assistantCalls := make([]ai.ToolCall, len(resp.ToolCalls))
for i, tc := range resp.ToolCalls {
	id := tc.ID
	if id == "" {
		id = fmt.Sprintf("call_%d_%d", iter, i)
	}
	// Type="function" is required by DeepSeek and other strict
	// OpenAI-compatible gateways; omit it and the request 400s.
	assistantCalls[i] = ai.ToolCall{ID: id, Type: "function", Name: tc.Name, Arguments: tc.Arguments}
}
```

---

## 重新构建

```bash
docker-compose up -d --build backend worker
```

**注意**: 如果 Docker Desktop 未运行,需要先启动:
- Windows: 打开 Docker Desktop 应用
- 或命令行: `Start-Process "C:\Program Files\Docker\Docker\Docker Desktop.exe"`

---

## 验证步骤

### 1. 重启服务
```bash
docker-compose up -d --build backend worker
```

### 2. 等待服务就绪
```bash
sleep 5
docker-compose logs worker --tail 10
```

**期望**: 看到 "ai worker queue ready"

### 3. 前端测试
浏览器: http://localhost:5173
- 发送消息: "墨镜多少钱"
- **期望**: AI 正常回复,不再是 fallback

### 4. 检查日志
```bash
docker-compose logs worker --tail 30 | grep -E "ai reply|tool_call|hybrid_search"
```

**期望**: 
- 看到 "INFO ai reply generated successfully"
- 看到工具调用日志(如果使用了 hybrid_search)
- 没有 400 错误

---

## 可能的额外问题

如果修复后还有错误,可能是 **tool result message** 也需要 type 字段。

DeepSeek 可能要求:
```json
{
  "role": "tool",
  "content": "搜索结果...",
  "tool_call_id": "call_0_0",
  "type": "tool_result"  // ← 可能也需要这个
}
```

如果还报错,需要在 runtime.go line 169-173 添加 Type 字段。

---

## 测试清单

- [ ] Docker Desktop 已启动
- [ ] `docker-compose up -d --build backend worker` 成功
- [ ] Worker 日志显示 "queue ready"
- [ ] 前端发送消息 "墨镜多少钱"
- [ ] AI 正常回复(不是 fallback)
- [ ] Worker 日志无 400 错误
- [ ] RAG 检索正常工作(从知识库找到"墨镜20元")

---

## 下一步

修复完成后,进行 **RAG 完整测试**:
1. 发送: "产品价格是多少？"
2. AI 应引用文档"产品价格说明完整版"内容
3. 回答包含"免费版"、"专业版 99元"、"企业版 999元"

如果 RAG 正常,系统即可上线!
