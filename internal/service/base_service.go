package service

import (
	"gorm.io/gorm"
	"shuyou-go/internal/repository"
)

// BaseService 基础服务
type BaseService struct {
	DB *gorm.DB
}

// NewBaseService 创建基础服务
func NewBaseService(db *gorm.DB) *BaseService {
	return &BaseService{DB: db}
}

// GetRepository 获取基础仓储
func (s *BaseService) GetRepository() *repository.BaseRepository {
	return repository.NewBaseRepository(s.DB)
}
