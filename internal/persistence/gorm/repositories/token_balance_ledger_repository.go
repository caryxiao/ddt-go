package repositories

import (
	"fmt"
	"time"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/internal/persistence/gorm/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// tokenBalanceLedgerRepository 代币余额账本仓库实现
type tokenBalanceLedgerRepository struct {
	*BaseRepository[domain.TokenBalanceLedger, models.TokenBalanceLedger]
}

// NewTokenBalanceLedgerRepository 创建代币余额账本仓库
func NewTokenBalanceLedgerRepository(db *gorm.DB) repositories.TokenBalanceLedgerRepository {
	baseRepo := NewBaseRepository[domain.TokenBalanceLedger, models.TokenBalanceLedger](db)
	baseRepo.SetConverters(models.TokenBalanceLedgerToDomain, models.TokenBalanceLedgerToModel)
	return &tokenBalanceLedgerRepository{
		BaseRepository: baseRepo,
	}
}

// FindByAccountAndToken 根据账户地址和代币地址查找余额记录
func (r *tokenBalanceLedgerRepository) FindByAccountAndToken(networkID int64, accountAddress, tokenAddress string, limit int) ([]*domain.TokenBalanceLedger, error) {
	var modelList []models.TokenBalanceLedger
	query := r.DB().Where("network_id = ? AND account_address = ? AND token_address = ?", networkID, accountAddress, tokenAddress).
		Order("block_number DESC, id DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&modelList).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find token balance ledger by account %s and token %s: %w", accountAddress, tokenAddress, err)
	}

	result := make([]*domain.TokenBalanceLedger, 0, len(modelList))
	for _, model := range modelList {
		result = append(result, models.TokenBalanceLedgerToDomain(&model))
	}

	return result, nil
}

// FindByTxHash 根据交易哈希查找余额记录
func (r *tokenBalanceLedgerRepository) FindByTxHash(txHash string) ([]*domain.TokenBalanceLedger, error) {
	var modelList []models.TokenBalanceLedger
	err := r.DB().Where("related_tx_hash = ?", txHash).Find(&modelList).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find token balance ledger by tx hash %s: %w", txHash, err)
	}

	result := make([]*domain.TokenBalanceLedger, 0, len(modelList))
	for _, model := range modelList {
		result = append(result, models.TokenBalanceLedgerToDomain(&model))
	}

	return result, nil
}

// GetLatestBalanceByAccountAndToken 获取指定账户和代币的最新余额
func (r *tokenBalanceLedgerRepository) GetLatestBalanceByAccountAndToken(networkID int64, accountAddress, tokenAddress string) (*domain.TokenBalanceLedger, error) {
	var model models.TokenBalanceLedger
	err := r.DB().Where("network_id = ? AND account_address = ? AND token_address = ?", networkID, accountAddress, tokenAddress).
		Order("block_number DESC, id DESC").
		First(&model).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get latest balance for account %s and token %s: %w", accountAddress, tokenAddress, err)
	}

	return models.TokenBalanceLedgerToDomain(&model), nil
}

// CreateBatch 批量创建代币余额账本记录（幂等性插入）
func (r *tokenBalanceLedgerRepository) CreateBatch(records []*domain.TokenBalanceLedger) error {
	if len(records) == 0 {
		return nil
	}

	var modelList []models.TokenBalanceLedger
	for _, record := range records {
		model := models.TokenBalanceLedgerToModel(record)
		if model != nil {
			modelList = append(modelList, *model)
		}
	}

	if len(modelList) == 0 {
		return nil
	}

	// 使用 ON DUPLICATE KEY UPDATE 实现幂等性插入
	// 当遇到重复的唯一索引 (network_id, block_number, related_log_id) 时，更新现有记录
	err := r.DB().Clauses(
		clause.OnConflict{
			// 指定冲突的列（对应唯一索引）
			Columns: []clause.Column{
				{Name: "network_id"},
				{Name: "block_number"},
				{Name: "related_log_id"},
			},
			// 发生冲突时更新的字段
			DoUpdates: clause.AssignmentColumns([]string{
				"token_address",
				"account_address",
				"change_type",
				"change_amount",
				"balance_after",
				"related_tx_hash",
				"event_time",
				"updated_at",
				"updated_uid",
			}),
		},
	).Create(&modelList).Error
	
	if err != nil {
		return fmt.Errorf("failed to batch create token balance ledger records: %w", err)
	}

	return nil
}

// BatchUpdateEventTime 批量更新事件时间戳
func (r *tokenBalanceLedgerRepository) BatchUpdateEventTime(blockTimeMap map[uint64]time.Time) error {
	if len(blockTimeMap) == 0 {
		return nil
	}

	// 为每个区块号批量更新对应的记录
	for blockNumber, eventTime := range blockTimeMap {
		err := r.DB().Model(&models.TokenBalanceLedger{}).
			Where("block_number = ? AND event_time IS NULL", blockNumber).
			Update("event_time", eventTime).Error
		if err != nil {
			return fmt.Errorf("failed to update event_time for block %d: %w", blockNumber, err)
		}
	}

	return nil
}

// FindRecordsWithoutEventTime 查找指定网络中event_time为空的记录
func (r *tokenBalanceLedgerRepository) FindRecordsWithoutEventTime(networkID int64, limit int) ([]*domain.TokenBalanceLedger, error) {
	var modelList []models.TokenBalanceLedger
	query := r.DB().Where("network_id = ? AND event_time IS NULL", networkID)

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&modelList).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find records without event_time for network %d: %w", networkID, err)
	}

	result := make([]*domain.TokenBalanceLedger, 0, len(modelList))
	for _, model := range modelList {
		result = append(result, models.TokenBalanceLedgerToDomain(&model))
	}

	return result, nil
}

// FindGroupedByNetworkAndAccount 按网络ID和账户地址分组查找记录
func (r *tokenBalanceLedgerRepository) FindGroupedByNetworkAndAccount() (map[string][]*domain.TokenBalanceLedger, error) {
	var modelList []models.TokenBalanceLedger
	err := r.DB().Where("event_time IS NOT NULL").Find(&modelList).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find grouped records: %w", err)
	}

	result := make(map[string][]*domain.TokenBalanceLedger)
	for _, model := range modelList {
		key := fmt.Sprintf("%d_%s", model.NetworkID, model.AccountAddress)
		domainRecord := models.TokenBalanceLedgerToDomain(&model)
		result[key] = append(result[key], domainRecord)
	}

	return result, nil
}

// FindByNetworkAndAccountWithEventTime 查找指定网络和账户的有event_time的记录
func (r *tokenBalanceLedgerRepository) FindByNetworkAndAccountWithEventTime(networkID int64, accountAddress string) ([]*domain.TokenBalanceLedger, error) {
	var modelList []models.TokenBalanceLedger
	err := r.DB().Where("network_id = ? AND account_address = ? AND event_time IS NOT NULL", networkID, accountAddress).
		Order("event_time ASC").Find(&modelList).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find records for network %d and account %s: %w", networkID, accountAddress, err)
	}

	result := make([]*domain.TokenBalanceLedger, 0, len(modelList))
	for _, model := range modelList {
		result = append(result, models.TokenBalanceLedgerToDomain(&model))
	}

	return result, nil
}

// CheckAccountsWithNullEventTime 检查所有网络和账户组合是否有event_time为空的记录
func (r *tokenBalanceLedgerRepository) CheckAccountsWithNullEventTime() (map[string]bool, error) {
	type AccountGroup struct {
		NetworkID      int64  `gorm:"column:network_id"`
		AccountAddress string `gorm:"column:account_address"`
		HasNullTime    bool   `gorm:"column:has_null_time"`
	}

	var groups []AccountGroup
	err := r.DB().Model(&models.TokenBalanceLedger{}).
		Select("network_id, account_address, COUNT(CASE WHEN event_time IS NULL THEN 1 END) > 0 as has_null_time").
		Group("network_id, account_address").
		Scan(&groups).Error
	if err != nil {
		return nil, fmt.Errorf("failed to check accounts with null event_time: %w", err)
	}

	result := make(map[string]bool)
	for _, group := range groups {
		key := fmt.Sprintf("%d_%s", group.NetworkID, group.AccountAddress)
		result[key] = group.HasNullTime
	}

	return result, nil
}
