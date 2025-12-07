package handler

import (
	"shuyou-go/internal/service"
	"shuyou-go/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// BaseHandler 基础处理器
type BaseHandler struct {
	Service *service.BaseService
}

// NewBaseHandler 创建基础处理器
func NewBaseHandler(db *gorm.DB) *BaseHandler {
	return &BaseHandler{
		Service: service.NewBaseService(db),
	}
}

// Success 成功响应
func (h *BaseHandler) Success(c *gin.Context, data interface{}) {
	response.Success(c, data)
}

// SuccessWithMessage 带消息的成功响应
func (h *BaseHandler) SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	response.SuccessWithMessage(c, message, data)
}

// Error 错误响应
func (h *BaseHandler) Error(c *gin.Context, code int, message string) {
	response.Error(c, code, message)
}
