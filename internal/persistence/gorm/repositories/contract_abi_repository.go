package repositories

import (
	"fmt"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/internal/persistence/gorm/models"
	"gorm.io/gorm"
)

// contractABIRepository 合约ABI仓库实现
type contractABIRepository struct {
	*BaseRepository[domain.ContractABI, models.ContractABI]
}

// NewContractABIRepository 创建合约ABI仓库
func NewContractABIRepository(db *gorm.DB) repositories.ContractABIRepository {
	baseRepo := NewBaseRepository[domain.ContractABI, models.ContractABI](db)
	baseRepo.SetConverters(models.ContractABIToDomain, models.ContractABIToModel)
	return &contractABIRepository{
		BaseRepository: baseRepo,
	}
}

// FindByNetworkAndAddress 根据网络ID和合约地址查找ABI
func (r *contractABIRepository) FindByNetworkAndAddress(networkID int64, contractAddress string) (*domain.ContractABI, error) {
	var model models.ContractABI
	err := r.DB().Where("network_id = ? AND contract_address = ?", networkID, contractAddress).First(&model).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find contract ABI by network %d and address %s: %w", networkID, contractAddress, err)
	}

	return models.ContractABIToDomain(&model), nil
}

// FindByNetworkID 根据网络ID查找所有ABI
func (r *contractABIRepository) FindByNetworkID(networkID int64) ([]*domain.ContractABI, error) {
	var modelList []models.ContractABI
	err := r.DB().Where("network_id = ?", networkID).Find(&modelList).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find contract ABIs by network %d: %w", networkID, err)
	}

	result := make([]*domain.ContractABI, 0, len(modelList))
	for _, model := range modelList {
		result = append(result, models.ContractABIToDomain(&model))
	}

	return result, nil
}

// ExistsByNetworkAndAddress 检查指定网络和地址的ABI是否存在
func (r *contractABIRepository) ExistsByNetworkAndAddress(networkID int64, contractAddress string) (bool, error) {
	var count int64
	err := r.DB().Model(&models.ContractABI{}).
		Where("network_id = ? AND contract_address = ?", networkID, contractAddress).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed to check existence of contract ABI: %w", err)
	}

	return count > 0, nil
}
