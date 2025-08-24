package domain

import (
	"time"
)

// PointChangeType 积分变更类型
type PointChangeType string

const (
	ChangeTypeAdd PointChangeType = "increase" // 积分增加
	ChangeTypeSub PointChangeType = "decrease" // 积分减少
)

type PointsLedger struct {
	BaseEntity
	NetworkID              int64     `json:"network_id"`                // 网络ID
	AccountAddress         string    `json:"account_address"`           // 账号地址
	ChangeType             string    `json:"change_type"`               // 变更类型
	ChangePoint            int64     `json:"change_point"`              // 变更积分
	TotalPointAfter        int64     `json:"total_point_after"`         // 变更后积分
	RelatedBalanceLedgerID int64     `json:"related_balance_ledger_id"` // 关联余额变更记录ID
	CalculationPeriodStart time.Time `json:"calculation_period_start"`  // 计算周期开始时间
	CalculationPeriodEnd   time.Time `json:"calculation_period_end"`    // 计算周期结束时间
	BaseBalance            int64     `json:"base_balance"`              // 基础积分
	HoldingHours           string    `json:"holding_hours"`             // 持仓时间
	Rate                   string    `json:"rate"`                      // 积分率
}

// IsAdd 积分是否增加
func (p *PointsLedger) isAdd() bool {
	return p.ChangeType == string(ChangeTypeAdd)
}

// IsSub 积分是否减少
func (p *PointsLedger) isSub() bool {
	return p.ChangeType == string(ChangeTypeSub)
}
