package domain

import "time"

// ChangeType 余额变更类型
type ChangeType string

const (
	ChangeTypeIncrease ChangeType = "increase" // 增加
	ChangeTypeDecrease ChangeType = "decrease" // 减少
)

// TokenBalanceLedger 代币余额账本领域实体
type TokenBalanceLedger struct {
	BaseEntity
	NetworkID      int64      `json:"network_id"`      // 网络ID
	TokenAddress   string     `json:"token_address"`   // 代币地址
	AccountAddress string     `json:"account_address"` // 账户地址
	ChangeType     ChangeType `json:"change_type"`     // 变更类型
	ChangeAmount   string     `json:"change_amount"`   // 变更数量（字符串存储大数）
	BalanceAfter   string     `json:"balance_after"`   // 变更后的余额（字符串存储大数）
	RelatedTxHash  string     `json:"related_tx_hash"` // 关联的交易哈希
	RelatedLogID   int64      `json:"related_log_id"`  // 关联的交易日志ID
	BlockNumber    uint64     `json:"block_number"`    // 区块号
	EventTime      *time.Time `json:"event_time"`      // 事件时间（可为空）

}

// NewTokenBalanceLedger 创建新的代币余额账本记录
func NewTokenBalanceLedger(networkID int64, tokenAddress, accountAddress string) *TokenBalanceLedger {
	return &TokenBalanceLedger{
		NetworkID:      networkID,
		TokenAddress:   tokenAddress,
		AccountAddress: accountAddress,
		ChangeAmount:   "0",
		BalanceAfter:   "0",
	}
}

// SetIncrease 设置为增加类型
func (t *TokenBalanceLedger) SetIncrease(amount, balanceAfter string) {
	t.ChangeType = ChangeTypeIncrease
	t.ChangeAmount = amount
	t.BalanceAfter = balanceAfter
}

// SetDecrease 设置为减少类型
func (t *TokenBalanceLedger) SetDecrease(amount, balanceAfter string) {
	t.ChangeType = ChangeTypeDecrease
	t.ChangeAmount = amount
	t.BalanceAfter = balanceAfter
}

// SetTransactionInfo 设置交易相关信息
func (t *TokenBalanceLedger) SetTransactionInfo(txHash string, logID int64, blockNumber uint64) {
	t.RelatedTxHash = txHash
	t.RelatedLogID = logID
	t.BlockNumber = blockNumber
}

// SetEventTime 设置事件时间
func (t *TokenBalanceLedger) SetEventTime(eventTime time.Time) {
	t.EventTime = &eventTime
}

// IsIncrease 检查是否为增加类型
func (t *TokenBalanceLedger) IsIncrease() bool {
	return t.ChangeType == ChangeTypeIncrease
}

// IsDecrease 检查是否为减少类型
func (t *TokenBalanceLedger) IsDecrease() bool {
	return t.ChangeType == ChangeTypeDecrease
}
