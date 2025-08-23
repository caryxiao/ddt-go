package models

import "time"

// PointsLedger 积分账本持久化模型 - 严格对应 000007_create_points_ledger.up.sql
type PointsLedger struct {
	BaseModel
	NetworkID              int64      `gorm:"column:network_id;not null;default:0" json:"network_id"`                                            // 网络ID
	AccountAddress         string     `gorm:"column:account_address;size:255;not null;default:'';index:idx_account_time" json:"account_address"` // 账户地址
	ChangeType             string     `gorm:"column:change_type;size:50;not null;default:''" json:"change_type"`                                 // 变更类型
	ChangePoints           int64      `gorm:"column:change_points;not null;default:0" json:"change_points"`                                      // 变更数量
	TotalPointsAfter       int64      `gorm:"column:total_points_after;not null;default:0" json:"total_points_after"`                            // 变更后的积分总数
	RelatedBalanceLedgerID int64      `gorm:"column:related_balance_ledger_id;not null;default:0" json:"related_balance_ledger_id"`              // 关联的余额账本ID
	CalculationPeriodStart *time.Time `gorm:"column:calculation_period_start;default:null" json:"calculation_period_start"`                      // 计算周期开始时间
	CalculationPeriodEnd   *time.Time `gorm:"column:calculation_period_end;default:null" json:"calculation_period_end"`                          // 计算周期结束时间
	BaseBalance            int64      `gorm:"column:base_balance;not null;default:0" json:"base_balance"`                                        // 计算基础余额
	HoldingHours           string     `gorm:"column:holding_hours;type:decimal(10,2);not null;default:0" json:"holding_hours"`                   // 持有小时数 (使用 string 存储 decimal)
	Rate                   string     `gorm:"column:rate;type:decimal(10,4);not null;default:0" json:"rate"`                                     // 积分费率 (使用 string 存储 decimal)
	CreatedUID             int64      `gorm:"column:created_uid;not null;default:0" json:"created_uid"`                                          // 创建者ID
	UpdatedUID             int64      `gorm:"column:updated_uid;not null;default:0" json:"updated_uid"`                                          // 更新者ID
	DeletedUID             int64      `gorm:"column:deleted_uid;not null;default:0" json:"deleted_uid"`                                          // 删除者ID
}

// TableName 指定表名
func (PointsLedger) TableName() string {
	return "points_ledger"
}
