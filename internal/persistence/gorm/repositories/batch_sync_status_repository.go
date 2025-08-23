package repositories

import (
	"context"
	"fmt"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/internal/persistence/gorm/models"
	"gorm.io/gorm"
)

// batchSyncStatusRepository BatchSyncStatus 仓储实现
type batchSyncStatusRepository struct {
	db *gorm.DB
}

// NewBatchSyncStatusRepository 创建 BatchSyncStatus 仓储实例
func NewBatchSyncStatusRepository(db *gorm.DB) repositories.BatchSyncStatusRepository {
	return &batchSyncStatusRepository{
		db: db,
	}
}

// Create 创建实体
func (r *batchSyncStatusRepository) Create(entity *domain.BatchSyncStatus) error {
	model := &models.BatchSyncStatus{}
	model.FromEntity(entity)
	return r.db.Create(model).Error
}

// GetByID 根据ID获取实体
func (r *batchSyncStatusRepository) GetByID(id uint) (*domain.BatchSyncStatus, error) {
	var model models.BatchSyncStatus
	err := r.db.First(&model, id).Error
	if err != nil {
		return nil, err
	}
	return model.ToEntity(), nil
}

// Update 更新实体
func (r *batchSyncStatusRepository) Update(entity *domain.BatchSyncStatus) error {
	model := &models.BatchSyncStatus{}
	model.FromEntity(entity)
	return r.db.Save(model).Error
}

// Delete 删除实体
func (r *batchSyncStatusRepository) Delete(id uint) error {
	return r.db.Delete(&models.BatchSyncStatus{}, id).Error
}

// List 列表查询
func (r *batchSyncStatusRepository) List(opts ...repositories.ListOption) ([]*domain.BatchSyncStatus, error) {
	var models []models.BatchSyncStatus
	query := r.db

	// 应用查询选项
	for _, opt := range opts {
		query = opt.Apply(query)
	}

	err := query.Find(&models).Error
	if err != nil {
		return nil, err
	}

	entities := make([]*domain.BatchSyncStatus, len(models))
	for i, model := range models {
		entities[i] = model.ToEntity()
	}

	return entities, nil
}

// Count 计数
func (r *batchSyncStatusRepository) Count(opts ...repositories.ListOption) (int64, error) {
	query := r.db.Model(&models.BatchSyncStatus{})

	// 应用查询选项
	for _, opt := range opts {
		query = opt.Apply(query)
	}

	var count int64
	err := query.Count(&count).Error
	return count, err
}

// CreateBatch 批量创建同步任务
func (r *batchSyncStatusRepository) CreateBatch(ctx context.Context, statuses []*domain.BatchSyncStatus) error {
	if len(statuses) == 0 {
		return nil
	}

	// 转换为模型
	batchModels := make([]*models.BatchSyncStatus, len(statuses))
	for i, status := range statuses {
		model := &models.BatchSyncStatus{}
		model.FromEntity(status)
		batchModels[i] = model
	}

	// 分批插入，避免 MySQL 占位符限制
	// 每批最多插入 1000 条记录，估算每条记录大约 13 个字段，不会超过 MySQL 的 65535 占位符限制
	batchSize := 1000

	for i := 0; i < len(batchModels); i += batchSize {
		end := i + batchSize
		if end > len(batchModels) {
			end = len(batchModels)
		}

		batch := batchModels[i:end]
		if err := r.db.WithContext(ctx).Create(&batch).Error; err != nil {
			return fmt.Errorf("failed to create batch %d-%d: %w", i, end-1, err)
		}
	}

	return nil
}

// FindPendingByNetworkID 根据网络ID查找待处理的同步任务
func (r *batchSyncStatusRepository) FindPendingByNetworkID(ctx context.Context, networkID int64) ([]*domain.BatchSyncStatus, error) {
	var models []models.BatchSyncStatus
	err := r.db.WithContext(ctx).
		Where("network_id = ? AND status = ?", networkID, string(domain.SyncStatusPending)).
		Order("from_block ASC").
		Find(&models).Error

	if err != nil {
		return nil, err
	}

	entities := make([]*domain.BatchSyncStatus, len(models))
	for i, model := range models {
		entities[i] = model.ToEntity()
	}

	return entities, nil
}

// FindProcessableByNetworkID 根据网络ID查找可处理的同步任务（包括pending和可重试的failed任务）
func (r *batchSyncStatusRepository) FindProcessableByNetworkID(ctx context.Context, networkID int64, maxRetries int) ([]*domain.BatchSyncStatus, error) {
	var models []models.BatchSyncStatus
	err := r.db.WithContext(ctx).
		Where("network_id = ? AND (status = ? OR (status = ? AND retry_count < ?))", 
			networkID, 
			string(domain.SyncStatusPending), 
			string(domain.SyncStatusFailed), 
			maxRetries).
		Order("from_block ASC").
		Find(&models).Error

	if err != nil {
		return nil, err
	}

	entities := make([]*domain.BatchSyncStatus, len(models))
	for i, model := range models {
		entities[i] = model.ToEntity()
	}

	return entities, nil
}

// FindByNetworkIDAndBlockRange 根据网络ID和区块范围查找同步任务
func (r *batchSyncStatusRepository) FindByNetworkIDAndBlockRange(ctx context.Context, networkID int64, fromBlock, toBlock uint64) ([]*domain.BatchSyncStatus, error) {
	var models []models.BatchSyncStatus
	err := r.db.WithContext(ctx).
		Where("network_id = ? AND from_block >= ? AND to_block <= ?", networkID, fromBlock, toBlock).
		Order("from_block ASC").
		Find(&models).Error

	if err != nil {
		return nil, err
	}

	entities := make([]*domain.BatchSyncStatus, len(models))
	for i, model := range models {
		entities[i] = model.ToEntity()
	}

	return entities, nil
}

// UpdateStatus 更新同步状态
func (r *batchSyncStatusRepository) UpdateStatus(ctx context.Context, id uint, status domain.SyncStatus) error {
	return r.db.WithContext(ctx).
		Model(&models.BatchSyncStatus{}).
		Where("id = ?", id).
		Update("status", string(status)).Error
}

// MarkAsStarted 标记为开始处理
func (r *batchSyncStatusRepository) MarkAsStarted(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Model(&models.BatchSyncStatus{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     string(domain.SyncStatusProcessing),
			"started_at": gorm.Expr("NOW()"),
		}).Error
}

// MarkAsCompleted 标记为完成
func (r *batchSyncStatusRepository) MarkAsCompleted(ctx context.Context, id uint, processedEventsCount int) error {
	return r.db.WithContext(ctx).
		Model(&models.BatchSyncStatus{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":                 string(domain.SyncStatusCompleted),
			"completed_at":           gorm.Expr("NOW()"),
			"processed_events_count": processedEventsCount,
		}).Error
}

// MarkAsFailed 标记为失败
func (r *batchSyncStatusRepository) MarkAsFailed(ctx context.Context, id uint, errorMessage string) error {
	return r.db.WithContext(ctx).
		Model(&models.BatchSyncStatus{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        string(domain.SyncStatusFailed),
			"completed_at":  gorm.Expr("NOW()"),
			"error_message": errorMessage,
			"retry_count":   gorm.Expr("retry_count + 1"),
		}).Error
}

// FindFailedWithRetries 查找可以重试的失败任务
func (r *batchSyncStatusRepository) FindFailedWithRetries(ctx context.Context, networkID int64, maxRetries int) ([]*domain.BatchSyncStatus, error) {
	var models []models.BatchSyncStatus
	err := r.db.WithContext(ctx).
		Where("network_id = ? AND status = ? AND retry_count < ?", networkID, string(domain.SyncStatusFailed), maxRetries).
		Order("from_block ASC").
		Find(&models).Error

	if err != nil {
		return nil, err
	}

	entities := make([]*domain.BatchSyncStatus, len(models))
	for i, model := range models {
		entities[i] = model.ToEntity()
	}

	return entities, nil
}

// GetSyncProgress 获取网络的同步进度统计
func (r *batchSyncStatusRepository) GetSyncProgress(ctx context.Context, networkID int64) (*repositories.SyncProgress, error) {
	type result struct {
		Status      string `gorm:"column:status"`
		Count       int    `gorm:"column:count"`
		TotalBlocks int64  `gorm:"column:total_blocks"`
	}

	var results []result
	err := r.db.WithContext(ctx).
		Model(&models.BatchSyncStatus{}).
		Select("status, COUNT(*) as count, SUM(batch_size) as total_blocks").
		Where("network_id = ?", networkID).
		Group("status").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	progress := &repositories.SyncProgress{
		NetworkID: networkID,
	}

	var processedBlocks int64
	for _, r := range results {
		progress.TotalBatches += r.Count
		progress.TotalBlocks += r.TotalBlocks

		switch r.Status {
		case string(domain.SyncStatusPending):
			progress.PendingBatches = r.Count
		case string(domain.SyncStatusProcessing):
			progress.ProcessingBatches = r.Count
		case string(domain.SyncStatusCompleted):
			progress.CompletedBatches = r.Count
			processedBlocks += r.TotalBlocks
		case string(domain.SyncStatusFailed):
			progress.FailedBatches = r.Count
		}
	}

	progress.ProcessedBlocks = processedBlocks
	if progress.TotalBlocks > 0 {
		progress.ProgressPercent = float64(processedBlocks) / float64(progress.TotalBlocks) * 100
	}

	return progress, nil
}
