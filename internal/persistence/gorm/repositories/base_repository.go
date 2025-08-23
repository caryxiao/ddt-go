package repositories

import (
	"fmt"

	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"gorm.io/gorm"
)

// ModelToEntityConverter 模型到实体的转换器函数类型
type ModelToEntityConverter[M, E any] func(*M) *E

// EntityToModelConverter 实体到模型的转换器函数类型
type EntityToModelConverter[M, E any] func(*E) *M

// BaseRepository 基础仓库实现
type BaseRepository[E, M any] struct {
	db            *gorm.DB
	modelToEntity ModelToEntityConverter[M, E]
	entityToModel EntityToModelConverter[M, E]
}

// NewBaseRepository 创建基础仓库
func NewBaseRepository[E, M any](db *gorm.DB) *BaseRepository[E, M] {
	return &BaseRepository[E, M]{
		db: db,
	}
}

// SetConverters 设置转换器
func (r *BaseRepository[E, M]) SetConverters(
	modelToEntity ModelToEntityConverter[M, E],
	entityToModel EntityToModelConverter[M, E],
) {
	r.modelToEntity = modelToEntity
	r.entityToModel = entityToModel
}

// DB 获取数据库连接
func (r *BaseRepository[E, M]) DB() *gorm.DB {
	return r.db
}

// Create 创建实体
func (r *BaseRepository[E, M]) Create(entity *E) error {
	if r.entityToModel == nil {
		return fmt.Errorf("entity to model converter not set")
	}

	model := r.entityToModel(entity)
	if err := r.db.Create(model).Error; err != nil {
		return fmt.Errorf("failed to create entity: %w", err)
	}

	return nil
}

// GetByID 根据ID获取实体
func (r *BaseRepository[E, M]) GetByID(id uint) (*E, error) {
	if r.modelToEntity == nil {
		return nil, fmt.Errorf("model to entity converter not set")
	}

	var model M
	if err := r.db.First(&model, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get entity by id %d: %w", id, err)
	}

	return r.modelToEntity(&model), nil
}

// Update 更新实体
func (r *BaseRepository[E, M]) Update(entity *E) error {
	if r.entityToModel == nil {
		return fmt.Errorf("entity to model converter not set")
	}

	model := r.entityToModel(entity)
	if err := r.db.Save(model).Error; err != nil {
		return fmt.Errorf("failed to update entity: %w", err)
	}

	return nil
}

// Delete 删除实体
func (r *BaseRepository[E, M]) Delete(id uint) error {
	var model M
	if err := r.db.Delete(&model, id).Error; err != nil {
		return fmt.Errorf("failed to delete entity with id %d: %w", id, err)
	}

	return nil
}

// List 列表查询
func (r *BaseRepository[E, M]) List(opts ...repositories.ListOption) ([]*E, error) {
	if r.modelToEntity == nil {
		return nil, fmt.Errorf("model to entity converter not set")
	}

	var models []M
	query := r.db.Model(new(M))

	// 应用选项
	for _, opt := range opts {
		query = opt.Apply(query)
	}

	if err := query.Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to list entities: %w", err)
	}

	result := make([]*E, 0, len(models))
	for _, model := range models {
		result = append(result, r.modelToEntity(&model))
	}

	return result, nil
}

// Count 计数
func (r *BaseRepository[E, M]) Count(opts ...repositories.ListOption) (int64, error) {
	var count int64
	query := r.db.Model(new(M))

	// 应用选项
	for _, opt := range opts {
		query = opt.Apply(query)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count entities: %w", err)
	}

	return count, nil
}
