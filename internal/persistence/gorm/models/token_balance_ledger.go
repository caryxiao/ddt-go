package models

import "time"

// TokenBalanceLedger 代币余额账本持久化模型 - 严格对应 000006_create_token_balance_ledger.up.sql
type TokenBalanceLedger struct {
	BaseModel
	NetworkID      int64      `gorm:"column:network_id;not null;default:0" json:"network_id"`                                                  // 网络ID
	TokenAddress   string     `gorm:"column:token_address;size:255;not null;default:'';index:idx_account_token" json:"token_address"`     // 代币地址
	AccountAddress string     `gorm:"column:account_address;size:255;not null;default:'';index:idx_account_token" json:"account_address"` // 账户地址
	ChangeType     string     `gorm:"column:change_type;size:50;not null;default:''" json:"change_type"`                                       // 变更类型
	ChangeAmount   string     `gorm:"column:change_amount;type:decimal(38,0);not null;default:0" json:"change_amount"`                         // 变更数量 (使用 string 存储 decimal)
	BalanceAfter   string     `gorm:"column:balance_after;type:decimal(38,0);not null;default:0" json:"balance_after"`                         // 变更后的余额 (使用 string 存储 decimal)
	RelatedTxHash  string     `gorm:"column:related_tx_hash;size:255;not null;default:'';index:idx_related_tx_hash" json:"related_tx_hash"`    // 关联的交易哈希
	RelatedLogID   int64      `gorm:"column:related_log_id;not null;default:0" json:"related_log_id"`                                          // 关联的交易日志ID
	BlockNumber    uint64     `gorm:"column:block_number;not null;default:0;index:idx_block_number" json:"block_number"`                       // 区块号
	EventTime      *time.Time `gorm:"column:event_time;index:idx_event_time" json:"event_time"`                                                 // 事件时间（可为空）

	CreatedUID     int64      `gorm:"column:created_uid;not null;default:0" json:"created_uid"`                                                // 创建者ID
	UpdatedUID     int64      `gorm:"column:updated_uid;not null;default:0" json:"updated_uid"`                                                // 更新者ID
	DeletedUID     int64      `gorm:"column:deleted_uid;not null;default:0" json:"deleted_uid"`                                                // 删除者ID
}

// TableName 指定表名
func (TokenBalanceLedger) TableName() string {
	return "token_balance_ledger"
}
