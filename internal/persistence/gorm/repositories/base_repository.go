package repositories

import (
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"gorm.io/gorm"
)

// baseRepository 基础仓库实现
type baseRepository[M any, E any] struct {
	db *gorm.DB
}

// newBaseRepository 创建基础仓库
func newBaseRepository[M any, E any](db *gorm.DB) baseRepository[M, E] {
	return baseRepository[M, E]{
		db: db,
	}
}

// DB 获取数据库连接
func (r *baseRepository[M, E]) DB() *gorm.DB {
	return r.db
}

// Create 创建实体 - 基础实现
func (r *baseRepository[M, E]) Create(entity *E) error {
	// 需要具体实现类重写
	return nil
}

// GetByID 根据ID获取实体 - 基础实现
func (r *baseRepository[M, E]) GetByID(id uint) (*E, error) {
	// 需要具体实现类重写
	return nil, nil
}

// Update 更新实体 - 基础实现
func (r *baseRepository[M, E]) Update(entity *E) error {
	// 需要具体实现类重写
	return nil
}

// Delete 删除实体 - 基础实现
func (r *baseRepository[M, E]) Delete(id uint) error {
	// 需要具体实现类重写
	return nil
}

// List 列表查询 - 基础实现
func (r *baseRepository[M, E]) List(opts ...repositories.ListOption) ([]*E, error) {
	// 需要具体实现类重写
	return nil, nil
}

// Count 计数 - 基础实现
func (r *baseRepository[M, E]) Count(opts ...repositories.ListOption) (int64, error) {
	// 需要具体实现类重写
	return 0, nil
}
