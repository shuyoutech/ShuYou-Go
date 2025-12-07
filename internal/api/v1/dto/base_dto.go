package dto

import "shuyou-go/internal/utils"

// BaseDTO 基础 DTO
type BaseDTO struct {
	Pagination utils.Pagination `json:"pagination,omitempty" form:"pagination"`
}

// IDRequest ID 请求
type IDRequest struct {
	ID uint `json:"id" uri:"id" binding:"required,min=1"`
}

// IDsRequest 多个 ID 请求
type IDsRequest struct {
	IDs []uint `json:"ids" binding:"required,min=1"`
}
