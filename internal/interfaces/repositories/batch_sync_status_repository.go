package repositories

import (
	"context"

	"github.com/caryxiao/ddt-go/internal/domain"
)

// BatchSyncStatusRepository 批次同步状态仓储接口
type BatchSyncStatusRepository interface {
	BaseRepository[domain.BatchSyncStatus]
	
	// CreateBatch 批量创建同步任务
	CreateBatch(ctx context.Context, statuses []*domain.BatchSyncStatus) error
	
	// FindPendingByNetworkID 根据网络ID查找待处理的同步任务
	FindPendingByNetworkID(ctx context.Context, networkID int64) ([]*domain.BatchSyncStatus, error)
	
	// FindProcessableByNetworkID 根据网络ID查找可处理的同步任务（包括pending和可重试的failed任务）
	FindProcessableByNetworkID(ctx context.Context, networkID int64, maxRetries int) ([]*domain.BatchSyncStatus, error)
	
	// FindByNetworkIDAndBlockRange 根据网络ID和区块范围查找同步任务
	FindByNetworkIDAndBlockRange(ctx context.Context, networkID int64, fromBlock, toBlock uint64) ([]*domain.BatchSyncStatus, error)
	
	// UpdateStatus 更新同步状态
	UpdateStatus(ctx context.Context, id uint, status domain.SyncStatus) error
	
	// MarkAsStarted 标记为开始处理
	MarkAsStarted(ctx context.Context, id uint) error
	
	// MarkAsCompleted 标记为完成
	MarkAsCompleted(ctx context.Context, id uint, processedEventsCount int) error
	
	// MarkAsFailed 标记为失败
	MarkAsFailed(ctx context.Context, id uint, errorMessage string) error
	
	// FindFailedWithRetries 查找可以重试的失败任务
	FindFailedWithRetries(ctx context.Context, networkID int64, maxRetries int) ([]*domain.BatchSyncStatus, error)
	
	// GetSyncProgress 获取网络的同步进度统计
	GetSyncProgress(ctx context.Context, networkID int64) (*SyncProgress, error)
}

// SyncProgress 同步进度统计
type SyncProgress struct {
	NetworkID       int64 `json:"network_id"`
	TotalBatches    int   `json:"total_batches"`
	PendingBatches  int   `json:"pending_batches"`
	ProcessingBatches int `json:"processing_batches"`
	CompletedBatches int  `json:"completed_batches"`
	FailedBatches   int   `json:"failed_batches"`
	TotalBlocks     int64 `json:"total_blocks"`
	ProcessedBlocks int64 `json:"processed_blocks"`
	ProgressPercent float64 `json:"progress_percent"`
}
