package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type responseBody struct {
	Success   bool      `json:"success"`
	Data      any       `json:"data,omitempty"`
	Error     *apiError `json:"error,omitempty"`
	RequestID string    `json:"request_id"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func respondOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, responseBody{
		Success:   true,
		Data:      data,
		RequestID: requestIDFromContext(c),
	})
}

func respondError(c *gin.Context, status int, code string, message string) {
	c.JSON(status, responseBody{
		Success: false,
		Error: &apiError{
			Code:    code,
			Message: message,
		},
		RequestID: requestIDFromContext(c),
	})
}

func requestIDFromContext(c *gin.Context) string {
	value, ok := c.Get(requestIDKey)
	if !ok {
		return ""
	}

	requestID, ok := value.(string)
	if !ok {
		return ""
	}

	return requestID
}
