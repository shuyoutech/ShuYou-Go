package repository

import (
	"gorm.io/gorm"
	"shuyou-go/internal/utils"
)

// BaseRepository 基础仓储
type BaseRepository struct {
	DB *gorm.DB
}

// NewBaseRepository 创建基础仓储
func NewBaseRepository(db *gorm.DB) *BaseRepository {
	return &BaseRepository{DB: db}
}

// Paginate 分页查询
func (r *BaseRepository) Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		p := &utils.Pagination{Page: page, PageSize: pageSize}
		return db.Offset(p.GetOffset()).Limit(p.GetPageSize())
	}
}

// Count 统计数量
func (r *BaseRepository) Count(model interface{}, conditions ...interface{}) (int64, error) {
	var count int64
	query := r.DB.Model(model)
	if len(conditions) > 0 {
		query = query.Where(conditions[0], conditions[1:]...)
	}
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
