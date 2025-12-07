package errors

import (
	"fmt"
	"net/http"
)

// AppError 应用错误
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap 实现 errors.Unwrap
func (e *AppError) Unwrap() error {
	return e.Err
}

// New 创建新错误
func New(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// Wrap 包装错误
func Wrap(err error, code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// 预定义错误
var (
	ErrBadRequest          = New(http.StatusBadRequest, "请求参数错误")
	ErrUnauthorized        = New(http.StatusUnauthorized, "未授权")
	ErrForbidden           = New(http.StatusForbidden, "权限不足")
	ErrNotFound            = New(http.StatusNotFound, "资源不存在")
	ErrInternalServerError = New(http.StatusInternalServerError, "服务器内部错误")
	ErrValidationFailed    = New(http.StatusBadRequest, "验证失败")
)
