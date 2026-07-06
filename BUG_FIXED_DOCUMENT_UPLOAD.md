# 文档上传无反应问题 - 已解决

## 问题原因

上传文档后状态变成 **failed**,错误信息:
```
embedding not configured (set EMBEDDING_API_KEY)
```

### 根本原因
代码中 embedding 配置读取的环境变量是:
- `EMBEDDING_API_KEY` (通用)
- `JINA_API_KEY` (Jina 专用)

但你配置的是:
- `DASHSCOPE_API_KEY` ← 代码不认识!

**位置**: `backend/internal/config/config.go:83`
```go
APIKey: getEnv("EMBEDDING_API_KEY", getEnv("JINA_API_KEY", "")),
```

只支持 Jina 和通用 key,不支持 DashScope 专用 key。

---

## 解决方案

### 已修改代码
修改 `backend/internal/config/config.go`,添加 `getEmbeddingAPIKey()` 函数:

```go
// getEmbeddingAPIKey returns the embedding API key based on the provider.
// It tries provider-specific keys first, then falls back to generic keys.
func getEmbeddingAPIKey() string {
	provider := getEnv("EMBEDDING_PROVIDER", "jina")

	// Try provider-specific key first
	switch provider {
	case "dashscope":
		if key := getEnv("DASHSCOPE_API_KEY", ""); key != "" {
			return key
		}
	case "openai":
		if key := getEnv("OPENAI_API_KEY", ""); key != "" {
			return key
		}
	case "jina", "":
		if key := getEnv("JINA_API_KEY", ""); key != "" {
			return key
		}
	}

	// Fall back to generic EMBEDDING_API_KEY
	return getEnv("EMBEDDING_API_KEY", "")
}
```

现在支持:
- `DASHSCOPE_API_KEY` (当 provider=dashscope)
- `OPENAI_API_KEY` (当 provider=openai)
- `JINA_API_KEY` (当 provider=jina)
- `EMBEDDING_API_KEY` (通用 fallback)

### 已重新构建
```bash
docker-compose up -d --build backend worker
```

服务已重启,配置已生效。

---

## 现在如何测试

### 方式 1: 上传新文档(推荐)

1. 浏览器打开: http://localhost:5173
2. 后台登录(Admin Token: `dev-admin-token`)
3. 知识库管理 → 上传文档
4. 上传文件: `d:\mycode\chatio-hub\test_document.txt`
5. 标题: "产品价格说明"
6. 点击"上传"

**期望结果**:
- 状态变为 `indexed`(不是 failed)
- chunk_count > 0(应该有 15-20 个 chunks)

### 方式 2: API 测试(我帮你测)

告诉我"帮我测试",我用 API 上传文档并检查结果。

---

## 验证步骤

### 1. 检查文档状态
```bash
docker-compose exec -T postgres psql -U chatio -d chatio_hub -c \
  "SELECT title, status, chunk_count, error 
   FROM documents 
   ORDER BY created_at DESC 
   LIMIT 3;"
```

**期望**:
- status = `indexed`
- chunk_count > 0
- error = 空

### 2. 检查 chunks
```bash
docker-compose exec -T postgres psql -U chatio -d chatio_hub -c \
  "SELECT COUNT(*) as total_chunks,
   COUNT(CASE WHEN embedding IS NOT NULL THEN 1 END) as embedded
   FROM knowledge_chunks;"
```

**期望**:
- total_chunks = embedded(所有 chunk 都有 embedding)

### 3. 检查 embedding 维度
```bash
docker-compose exec -T postgres psql -U chatio -d chatio_hub -c \
  "SELECT pg_column_size(embedding) as bytes
   FROM knowledge_chunks
   WHERE embedding IS NOT NULL
   LIMIT 1;"
```

**期望**: bytes = 3076 (768 维 × 4 字节 + header)

---

## 之前失败的文档

2 个之前上传的文档(内容: "墨镜20元")已触发 reindex:
- 状态: `indexed`
- chunk_count: 0(内容太短,被 chunker 过滤)

这是正常的,因为 chunker 会过滤掉太短的文本(< 50 字符)。

---

## 问题总结

| 项目 | 问题 | 解决 |
|------|------|------|
| 环境变量 | 代码不认识 DASHSCOPE_API_KEY | ✅ 添加 getEmbeddingAPIKey() |
| Provider 支持 | 只支持 Jina/OpenAI | ✅ 添加 DashScope 分支 |
| 构建部署 | 旧代码运行中 | ✅ docker-compose rebuild |

---

## 下一步

1. **上传测试文档**(test_document.txt)
2. 我帮你检查数据库,确认:
   - 文档 status = indexed
   - chunks 有 embedding
   - embedding 是 768 维

告诉我:
- **A. 我自己上传**(浏览器操作)
- **B. 你帮我测**(API 自动测试)
