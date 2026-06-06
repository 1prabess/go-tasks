package response

import (
	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

func Success(c *gin.Context, status int, message string, data any, err any) {
	c.JSON(status, Response{
		Success: true,
		Message: message,
		Data:    data,
		Error:   err,
	})
}

func Error(c *gin.Context, status int, message string, data any, err any) {
	c.JSON(status, Response{
		Success: false,
		Message: message,
		Data:    data,
		Error:   err,
	})
}
