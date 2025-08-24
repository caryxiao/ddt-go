package repositories

import (
	"fmt"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/internal/persistence/gorm/models"
	"gorm.io/gorm"
)

// pointsLedgerRepository 积分账本仓库实现
type pointsLedgerRepository struct {
	*BaseRepository[domain.PointsLedger, models.PointsLedger]
}

// NewPointsLedgerRepository 创建积分账本仓库
func NewPointsLedgerRepository(db *gorm.DB) repositories.PointsLedgerRepository {
	baseRepo := NewBaseRepository[domain.PointsLedger, models.PointsLedger](db)
	baseRepo.SetConverters(models.PointsLedgerToDomain, models.PointsLedgerToModel)
	return &pointsLedgerRepository{
		BaseRepository: baseRepo,
	}
}

// FindByNetworkAndAccount 根据网络ID和账户地址查找积分记录
func (r *pointsLedgerRepository) FindByNetworkAndAccount(networkID int64, accountAddress string) ([]*domain.PointsLedger, error) {
	var modelList []models.PointsLedger
	err := r.DB().Where("network_id = ? AND account_address = ?", networkID, accountAddress).
		Order("calculation_period_start DESC").Find(&modelList).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find points ledger by network %d and account %s: %w", networkID, accountAddress, err)
	}

	result := make([]*domain.PointsLedger, 0, len(modelList))
	for _, model := range modelList {
		result = append(result, models.PointsLedgerToDomain(&model))
	}

	return result, nil
}

// FindLatestByNetworkAndAccount 根据网络ID和账户地址查找最新的积分记录
func (r *pointsLedgerRepository) FindLatestByNetworkAndAccount(networkID int64, accountAddress string) (*domain.PointsLedger, error) {
	var model models.PointsLedger
	err := r.DB().Where("network_id = ? AND account_address = ?", networkID, accountAddress).
		Order("calculation_period_start DESC").First(&model).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find latest points ledger by network %d and account %s: %w", networkID, accountAddress, err)
	}

	return models.PointsLedgerToDomain(&model), nil
}

// FindByRelatedBalanceLedgerID 根据关联的余额账本ID查找积分记录
func (r *pointsLedgerRepository) FindByRelatedBalanceLedgerID(relatedBalanceLedgerID int64) (*domain.PointsLedger, error) {
	var model models.PointsLedger
	err := r.DB().Where("related_balance_ledger_id = ?", relatedBalanceLedgerID).First(&model).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find points ledger by related balance ledger ID %d: %w", relatedBalanceLedgerID, err)
	}

	return models.PointsLedgerToDomain(&model), nil
}

// CreateBatch 批量创建积分记录
func (r *pointsLedgerRepository) CreateBatch(records []*domain.PointsLedger) error {
	if len(records) == 0 {
		return nil
	}

	modelList := make([]models.PointsLedger, 0, len(records))
	for _, record := range records {
		modelList = append(modelList, *models.PointsLedgerToModel(record))
	}

	err := r.DB().CreateInBatches(modelList, 100).Error
	if err != nil {
		return fmt.Errorf("failed to create points ledger batch: %w", err)
	}

	return nil
}