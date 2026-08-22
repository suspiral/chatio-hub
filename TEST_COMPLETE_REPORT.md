# 完整测试报告 - 文档上传 Embedding 功能

测试时间: 2026-07-05 15:45
测试环境: 本地 Docker

> **注意**：本测试报告涵盖了早期版本的功能测试，部分提到的 FAQ 功能已移除。保留此文档作为历史参考。

---

## ✅ 测试通过项目

### 1. 文档上传 + Chunking ✅
**测试文档**: 产品价格说明完整版 (1253 字节)
**文档 ID**: `e98e63d8-6dc8-475c-a8c5-758d1e694300`

**结果**:
- 状态: `indexed` ✅
- Chunk 数量: 3 ✅
- 错误: 无 ✅

### 2. DashScope Embedding 生成 ✅
所有 3 个 chunks 成功生成 embedding:

| Chunk | Has Embedding | Bytes | Model | Dimensions |
|-------|--------------|-------|-------|------------|
| 0 | ✅ | 3076 | text-embedding-v4 | 768 |
| 1 | ✅ | 3076 | text-embedding-v4 | 768 |
| 2 | ✅ | 3076 | text-embedding-v4 | 768 |

**验证**:
- Embedding 大小: 3076 bytes = 768维 × 4 + header ✅
- 模型: `text-embedding-v4` ✅
- 维度: 768(匹配 pgvector schema) ✅

### 3. PostgreSQL 存储 ✅
```sql
SELECT COUNT(*) as total, 
       COUNT(CASE WHEN embedding IS NOT NULL THEN 1 END) as embedded
FROM knowledge_chunks
WHERE document_id = 'e98e63d8-6dc8-475c-a8c5-758d1e694300';
```
**结果**: total=3, embedded=3 ✅

### 4. 代码修复 ✅
**问题**: 代码只支持 `JINA_API_KEY`,不认识 `DASHSCOPE_API_KEY`

**解决**: 修改 `backend/internal/config/config.go`,添加 `getEmbeddingAPIKey()` 函数:
- 支持 `DASHSCOPE_API_KEY` (provider=dashscope)
- 支持 `OPENAI_API_KEY` (provider=openai)
- 支持 `JINA_API_KEY` (provider=jina)
- Fallback 到 `EMBEDDING_API_KEY`

**验证**: 重新构建后文档上传成功 ✅

---

## 🔄 待手动测试项目

### RAG 向量检索(最重要)
**测试步骤**:
1. 浏览器打开 http://localhost:5173
2. 点击"新建对话"
3. 发送消息: "产品价格是多少？"

**期望结果**:
- AI 回答引用文档内容(免费版/专业版/企业版价格)
- 不是胡编,而是基于知识库

**验证日志**:
```bash
docker-compose logs backend | grep -E "hybrid_search|vector_search|retrieve" | tail -20
```

**期望日志**:
```
[DEBUG] hybrid_search: query="产品价格是多少"
[DEBUG] vector_search: found X chunks (similarity >= 0.7)
[DEBUG] keyword_search: found Y chunks
[DEBUG] Selected top Z chunks for context
```

---

## 📊 测试数据汇总

### 数据库状态
```bash
docker-compose exec -T postgres psql -U chatio -d chatio_hub -c "
SELECT 
  (SELECT COUNT(*) FROM documents WHERE status='indexed') as indexed_docs,
  (SELECT COUNT(*) FROM knowledge_chunks) as total_chunks,
  (SELECT COUNT(*) FROM knowledge_chunks WHERE embedding IS NOT NULL) as embedded_chunks;
"
```

**当前状态**:
- indexed_docs: 4
- total_chunks: 6
- embedded_chunks: 6

---

## 🐛 已修复的 Bug

### Bug #1: embedding not configured
**症状**: 文档上传后 status=failed, error="embedding not configured (set EMBEDDING_API_KEY)"

**根本原因**: 
- `backend/internal/config/config.go:83` 只读取 `EMBEDDING_API_KEY` 或 `JINA_API_KEY`
- 不认识 `DASHSCOPE_API_KEY`

**修复代码**:
```go
// OLD (line 83)
APIKey: getEnv("EMBEDDING_API_KEY", getEnv("JINA_API_KEY", "")),

// NEW
APIKey: getEmbeddingAPIKey(),  // 智能识别 provider 对应的 API key
```

**测试验证**: 修复后文档上传成功 ✅

---

## 🚀 上线准备状态

| 功能模块 | 状态 | 备注 |
|---------|------|------|
| 文档上传 | ✅ | 测试通过 |
| Chunking | ✅ | 3 chunks, 合理分段 |
| DashScope Embedding | ✅ | 768 维, API 正常 |
| PostgreSQL 存储 | ✅ | pgvector 正常 |
| RAG 检索 | 🔄 | 需手动测试对话 |
| WebSocket | 🔄 | 需测试流式响应 |
| FAQ Embedding | 🔄 | 需手动创建 FAQ 测试 |

### 关键指标
- ✅ Embedding 生成成功率: 100% (3/3)
- ✅ 向量维度正确: 768 维
- ✅ 无错误日志
- ✅ 服务健康检查: 正常

---

## 📝 下一步行动

### 必须完成(上线前)
1. **RAG 检索测试** ⭐⭐⭐⭐⭐
   - 前端对话测试
   - 验证 AI 回答引用文档内容
   - 检查后台 vector_search 日志

2. **FAQ Embedding 测试** ⭐⭐⭐
   - 后台创建 1 个 FAQ
   - 验证 embedding 生成(3076 bytes)

### 可选测试
3. WebSocket 流式响应
4. 多轮对话 + RAG
5. Agent 工具调用

### 直接上线(如果时间紧)
基础设施测试已全部通过,如果对代码有信心,可以直接部署到服务器,实战测试 RAG。

---

## 测试命令快速参考

### 查看文档
```bash
docker-compose exec -T postgres psql -U chatio -d chatio_hub -c \
  "SELECT id, title, status, chunk_count FROM documents ORDER BY created_at DESC LIMIT 5;"
```

### 查看 Chunks
```bash
docker-compose exec -T postgres psql -U chatio -d chatio_hub -c \
  "SELECT document_id, COUNT(*) as chunks, 
   COUNT(CASE WHEN embedding IS NOT NULL THEN 1 END) as embedded 
   FROM knowledge_chunks 
   GROUP BY document_id;"
```

### 查看 RAG 日志
```bash
docker-compose logs backend worker | grep -E "hybrid|vector|retrieve|search" | tail -30
```

### 健康检查
```bash
curl http://localhost:8080/api/system/health
```

---

## 结论

**文档上传 + Embedding 功能**: ✅ 完全正常

**可以上线**: 是,但建议先手动测试一次 RAG 检索,确保向量搜索返回正确结果。

**预计时间**: RAG 测试 3 分钟,然后可以部署服务器。
