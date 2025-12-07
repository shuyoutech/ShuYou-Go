package middleware

import (
	"shuyou-go/pkg/errors"
	"shuyou-go/pkg/logger"
	"shuyou-go/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ErrorHandler 错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 检查是否有错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			// 记录错误日志
			logger.Error("请求处理错误",
				zap.String("path", c.Request.URL.Path),
				zap.String("method", c.Request.Method),
				zap.Error(err),
			)

			// 处理应用错误
			if appErr, ok := err.Err.(*errors.AppError); ok {
				response.Error(c, appErr.Code, appErr.Message)
				c.Abort()
				return
			}

			// 处理其他错误
			response.InternalServerError(c, "服务器内部错误")
			c.Abort()
		}
	}
}
