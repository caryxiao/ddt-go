package models

import (
	"time"

	"github.com/caryxiao/ddt-go/internal/domain"
)

// BatchSyncStatus 批次同步状态持久化模型 - 对应数据库表结构
type BatchSyncStatus struct {
	BaseModel
	NetworkID            int64      `gorm:"column:network_id;not null;default:0;index:idx_batch_sync_network_status" json:"network_id"`                                                        // 网络ID
	Status               string     `gorm:"column:status;type:enum('pending','processing','completed','failed');not null;default:'pending';index:idx_batch_sync_network_status" json:"status"` // 状态
	FromBlock            uint64     `gorm:"column:from_block;not null;default:0;index:idx_batch_sync_block_range" json:"from_block"`                                                           // 开始区块
	ToBlock              uint64     `gorm:"column:to_block;not null;default:0;index:idx_batch_sync_block_range" json:"to_block"`                                                               // 结束区块
	FilterConfig         string     `gorm:"column:filter_config;type:json;not null" json:"filter_config"`                                                                                      // 过滤配置 (JSON string)
	RetryCount           int        `gorm:"column:retry_count;not null;default:0;index:idx_batch_sync_retry" json:"retry_count"`                                                               // 重试次数
	ErrorMessage         string     `gorm:"column:error_message;type:text" json:"error_message"`                                                                                               // 错误信息
	StartedAt            *time.Time `gorm:"column:started_at;default:null" json:"started_at"`                                                                                                  // 开始执行时间
	CompletedAt          *time.Time `gorm:"column:completed_at;default:null" json:"completed_at"`                                                                                              // 完成时间
	BatchSize            int        `gorm:"column:batch_size;not null;default:0" json:"batch_size"`                                                                                            // 批次大小（区块数量）
	ProcessedEventsCount int        `gorm:"column:processed_events_count;not null;default:0" json:"processed_events_count"`                                                                    // 处理的事件数量
	CreatedUID           int64      `gorm:"column:created_uid;not null;default:0" json:"created_uid"`                                                                                          // 创建者ID
	UpdatedUID           int64      `gorm:"column:updated_uid;not null;default:0" json:"updated_uid"`                                                                                          // 更新者ID
	DeletedUID           int64      `gorm:"column:deleted_uid;not null;default:0" json:"deleted_uid"`                                                                                          // 删除者ID
}

// TableName 指定表名
func (BatchSyncStatus) TableName() string {
	return "batch_sync_status"
}

// ToEntity 转换为领域实体
func (b *BatchSyncStatus) ToEntity() *domain.BatchSyncStatus {
	return &domain.BatchSyncStatus{
		BaseEntity:           Converter.ConvertBaseModelToEntity(b.BaseModel),
		NetworkID:            b.NetworkID,
		Status:               domain.SyncStatus(b.Status),
		FromBlock:            b.FromBlock,
		ToBlock:              b.ToBlock,
		FilterConfig:         b.FilterConfig,
		RetryCount:           b.RetryCount,
		ErrorMessage:         b.ErrorMessage,
		StartedAt:            b.StartedAt,
		CompletedAt:          b.CompletedAt,
		BatchSize:            b.BatchSize,
		ProcessedEventsCount: b.ProcessedEventsCount,
	}
}

// FromEntity 从领域实体创建模型
func (b *BatchSyncStatus) FromEntity(entity *domain.BatchSyncStatus) {
	b.BaseModel = Converter.ConvertEntityToBaseModel(entity.BaseEntity)
	b.NetworkID = entity.NetworkID
	b.Status = string(entity.Status)
	b.FromBlock = entity.FromBlock
	b.ToBlock = entity.ToBlock
	b.FilterConfig = entity.FilterConfig
	b.RetryCount = entity.RetryCount
	b.ErrorMessage = entity.ErrorMessage
	b.StartedAt = entity.StartedAt
	b.CompletedAt = entity.CompletedAt
	b.BatchSize = entity.BatchSize
	b.ProcessedEventsCount = entity.ProcessedEventsCount
}
