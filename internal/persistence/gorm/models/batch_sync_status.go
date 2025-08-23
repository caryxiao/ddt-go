package models

// BatchSyncStatus 批次同步状态持久化模型 - 严格对应 000004_create_batch_sync_status.up.sql
type BatchSyncStatus struct {
	BaseModel
	NetworkID    int64  `gorm:"column:network_id;not null;default:0;index:idx_network_status" json:"network_id"`                                                        // 网络ID
	Status       string `gorm:"column:status;type:enum('pending','processing','completed','failed');not null;default:'pending';index:idx_network_status" json:"status"` // 状态
	FromBlock    int64  `gorm:"column:from_block;not null;default:0" json:"from_block"`                                                                                 // 开始区块
	ToBlock      int64  `gorm:"column:to_block;not null;default:0" json:"to_block"`                                                                                     // 结束区块
	FilterConfig string `gorm:"column:filter_config;type:json;not null" json:"filter_config"`                                                                           // 过滤配置 (JSON string)
	RetryCount   int    `gorm:"column:retry_count;not null;default:0" json:"retry_count"`                                                                               // 重试次数
	ErrorMessage string `gorm:"column:error_message;type:text" json:"error_message"`                                                                                    // 错误信息
	CreatedUID   int64  `gorm:"column:created_uid;not null;default:0" json:"created_uid"`                                                                               // 创建者ID
	UpdatedUID   int64  `gorm:"column:updated_uid;not null;default:0" json:"updated_uid"`                                                                               // 更新者ID
	DeletedUID   int64  `gorm:"column:deleted_uid;not null;default:0" json:"deleted_uid"`                                                                               // 删除者ID
}

// TableName 指定表名
func (BatchSyncStatus) TableName() string {
	return "batch_sync_status"
}
