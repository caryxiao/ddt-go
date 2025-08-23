package domain

import "time"

// SyncStatus 同步状态枚举
type SyncStatus string

const (
	SyncStatusPending    SyncStatus = "pending"    // 待处理
	SyncStatusProcessing SyncStatus = "processing" // 处理中
	SyncStatusCompleted  SyncStatus = "completed"  // 已完成
	SyncStatusFailed     SyncStatus = "failed"     // 失败
)

// BatchSyncStatus 批次同步状态领域实体
type BatchSyncStatus struct {
	BaseEntity
	NetworkID           int64     `json:"network_id"`           // 网络ID
	Status              SyncStatus `json:"status"`              // 状态
	FromBlock           uint64    `json:"from_block"`           // 开始区块
	ToBlock             uint64    `json:"to_block"`             // 结束区块
	FilterConfig        string    `json:"filter_config"`        // 过滤配置 (JSON string)
	RetryCount          int       `json:"retry_count"`          // 重试次数
	ErrorMessage        string    `json:"error_message"`        // 错误信息
	StartedAt           *time.Time `json:"started_at"`          // 开始执行时间
	CompletedAt         *time.Time `json:"completed_at"`        // 完成时间
	BatchSize           int       `json:"batch_size"`           // 批次大小（区块数量）
	ProcessedEventsCount int      `json:"processed_events_count"` // 处理的事件数量
}

// NewBatchSyncStatus 创建新的批次同步状态
func NewBatchSyncStatus(networkID int64, fromBlock, toBlock uint64, filterConfig string) *BatchSyncStatus {
	return &BatchSyncStatus{
		NetworkID:    networkID,
		Status:       SyncStatusPending,
		FromBlock:    fromBlock,
		ToBlock:      toBlock,
		FilterConfig: filterConfig,
		BatchSize:    int(toBlock - fromBlock + 1),
		RetryCount:   0,
	}
}

// Start 开始处理批次
func (b *BatchSyncStatus) Start() {
	b.Status = SyncStatusProcessing
	now := time.Now().UTC()
	b.StartedAt = &now
}

// Complete 完成批次处理
func (b *BatchSyncStatus) Complete(processedEventsCount int) {
	b.Status = SyncStatusCompleted
	b.ProcessedEventsCount = processedEventsCount
	now := time.Now().UTC()
	b.CompletedAt = &now
}

// Fail 标记批次失败
func (b *BatchSyncStatus) Fail(errorMessage string) {
	b.Status = SyncStatusFailed
	b.ErrorMessage = errorMessage
	b.RetryCount++
	now := time.Now().UTC()
	b.CompletedAt = &now
}

// CanRetry 检查是否可以重试
func (b *BatchSyncStatus) CanRetry(maxRetries int) bool {
	return b.Status == SyncStatusFailed && b.RetryCount < maxRetries
}

// Reset 重置状态以便重试
func (b *BatchSyncStatus) Reset() {
	b.Status = SyncStatusPending
	b.ErrorMessage = ""
	b.StartedAt = nil
	b.CompletedAt = nil
	b.ProcessedEventsCount = 0
}

// IsCompleted 检查是否已完成
func (b *BatchSyncStatus) IsCompleted() bool {
	return b.Status == SyncStatusCompleted
}

// IsFailed 检查是否失败
func (b *BatchSyncStatus) IsFailed() bool {
	return b.Status == SyncStatusFailed
}

// IsProcessing 检查是否正在处理
func (b *BatchSyncStatus) IsProcessing() bool {
	return b.Status == SyncStatusProcessing
}

// GetDuration 获取处理持续时间
func (b *BatchSyncStatus) GetDuration() *time.Duration {
	if b.StartedAt == nil {
		return nil
	}
	
	endTime := time.Now().UTC()
	if b.CompletedAt != nil {
		endTime = *b.CompletedAt
	}
	
	duration := endTime.Sub(*b.StartedAt)
	return &duration
}
