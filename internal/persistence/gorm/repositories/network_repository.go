package repositories

import (
	"gorm.io/gorm"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/internal/persistence/gorm/models"
)

// NetworkRepository 网络仓库实现
type NetworkRepository struct {
	*BaseRepository[domain.Network, models.Network]
}

// NewNetworkRepository 创建网络仓库实例
func NewNetworkRepository(db *gorm.DB) repositories.NetworkRepository {
	return &NetworkRepository{
		BaseRepository: NewBaseRepository[domain.Network, models.Network](db),
	}
}

// Create 创建网络
func (r *NetworkRepository) Create(entity *domain.Network) error {
	model := models.Network{
		NativeChainID:          entity.NativeChainID,
		Name:                   entity.Name,
		Type:                   entity.Type,
		NetworkType:            entity.NetworkType,
		NativeCurrencySymbol:   entity.NativeCurrencySymbol,
		NativeCurrencyDecimals: entity.NativeCurrencyDecimals,
		RpcURL:                 entity.RpcURL,
		WsURL:                  entity.WsURL,
		ExplorerURL:            entity.ExplorerURL,
		ApiURL:                 entity.ApiURL,
		ConfirmThreshold:       entity.ConfirmThreshold,
		MaxBlockRange:          entity.MaxBlockRange,
		IsActive:               entity.IsActive,
		CreatedUID:             entity.CreatedUID,
		UpdatedUID:             entity.UpdatedUID,
		DeletedUID:             entity.DeletedUID,
	}

	if err := r.DB().Create(&model).Error; err != nil {
		return err
	}

	// 更新实体ID
	entity.ID = model.ID
	return nil
}

// GetByID 根据ID获取网络
func (r *NetworkRepository) GetByID(id uint) (*domain.Network, error) {
	var model models.Network
	if err := r.DB().First(&model, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return model.ToEntity(), nil
}

// Update 更新网络
func (r *NetworkRepository) Update(entity *domain.Network) error {
	model := models.Network{
		BaseModel: models.BaseModel{
			ID: entity.ID,
		},
		NativeChainID:          entity.NativeChainID,
		Name:                   entity.Name,
		Type:                   entity.Type,
		NetworkType:            entity.NetworkType,
		NativeCurrencySymbol:   entity.NativeCurrencySymbol,
		NativeCurrencyDecimals: entity.NativeCurrencyDecimals,
		RpcURL:                 entity.RpcURL,
		WsURL:                  entity.WsURL,
		ExplorerURL:            entity.ExplorerURL,
		ApiURL:                 entity.ApiURL,
		ConfirmThreshold:       entity.ConfirmThreshold,
		MaxBlockRange:          entity.MaxBlockRange,
		IsActive:               entity.IsActive,
		CreatedUID:             entity.CreatedUID,
		UpdatedUID:             entity.UpdatedUID,
		DeletedUID:             entity.DeletedUID,
	}

	return r.DB().Save(&model).Error
}

// Delete 删除网络
func (r *NetworkRepository) Delete(id uint) error {
	return r.DB().Delete(&models.Network{}, id).Error
}

// List 获取网络列表
func (r *NetworkRepository) List(opts ...repositories.ListOption) ([]*domain.Network, error) {
	var models []models.Network
	query := r.DB()

	// 应用查询选项
	for _, opt := range opts {
		query = opt.Apply(query)
	}

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	entities := make([]*domain.Network, len(models))
	for i, model := range models {
		entities[i] = model.ToEntity()
	}

	return entities, nil
}

// Count 获取网络总数
func (r *NetworkRepository) Count(opts ...repositories.ListOption) (int64, error) {
	var count int64
	query := r.db.Model(&models.Network{})

	// 应用查询选项
	for _, opt := range opts {
		query = opt.Apply(query)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}
