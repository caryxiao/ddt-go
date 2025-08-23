package repositories

// BaseRepository 基础仓库接口
type BaseRepository[T any] interface {
	// Create 创建实体
	Create(entity *T) error

	// GetByID 根据ID获取实体
	GetByID(id uint) (*T, error)

	// Update 更新实体
	Update(entity *T) error

	// Delete 删除实体
	Delete(id uint) error

	// List 列表查询
	List(opts ...ListOption) ([]*T, error)

	// Count 计数
	Count(opts ...ListOption) (int64, error)
}
