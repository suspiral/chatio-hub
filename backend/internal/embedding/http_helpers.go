package embedding

import (
	"fmt"
	"io"
	"strings"
)

const maxEmbeddingErrorBody = 8 * 1024

// readEmbeddingErrorBody 限制错误响应大小，避免异常上游返回过大内容。
func readEmbeddingErrorBody(reader io.Reader) string {
	body, err := io.ReadAll(io.LimitReader(reader, maxEmbeddingErrorBody))
	if err != nil {
		return fmt.Sprintf("读取错误响应失败: %v", err)
	}
	return strings.TrimSpace(string(body))
}
