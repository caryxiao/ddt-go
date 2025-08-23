package domain

import "time"

// ErrorState 错误状态枚举
type ErrorState string

const (
	ErrorStateNormal   ErrorState = "normal"   // 正常状态
	ErrorStateError    ErrorState = "error"    // 错误状态
	ErrorStateDisabled ErrorState = "disabled" // 禁用状态
)

type LogParsingCfg struct {
	BaseEntity
	NetworkID        int64      `json:"network_id"`        // 网络ID
	ConfigName       string     `json:"config_name"`       // 配置名称
	IsActive         bool       `json:"is_active"`         // 是否激活
	ContractAddress  string     `json:"contract_address"`  // 合约地址
	ContractName     string     `json:"contract_name"`     // 合约名称
	EventName        string     `json:"event_name"`        // 事件名称
	EventDescription string     `json:"event_description"` // 事件描述
	EventSignature   string     `json:"event_signature"`   // 事件签名
	AbiSignature     string     `json:"abi_signature"`     // ABI签名
	LastSyncedBlock  uint64     `json:"last_synced_block"` // 最后同步区块
	ParserConfig     string     `json:"parser_config"`     // 解析配置
	ErrorState       ErrorState `json:"error_state"`       // 错误状态
	ErrorMessage     string     `json:"error_message"`     // 错误信息
	ErrorCount       int        `json:"error_count"`       // 连续错误次数
	LastErrorTime    *time.Time `json:"last_error_time"`   // 最后错误时间
}

// IsInErrorState 检查配置是否处于错误状态
func (cfg *LogParsingCfg) IsInErrorState() bool {
	return cfg.ErrorState == ErrorStateError
}

// IsDisabled 检查配置是否被禁用
func (cfg *LogParsingCfg) IsDisabled() bool {
	return cfg.ErrorState == ErrorStateDisabled
}

// CanProcess 检查配置是否可以处理（激活且非错误状态）
func (cfg *LogParsingCfg) CanProcess() bool {
	return cfg.IsActive && cfg.ErrorState == ErrorStateNormal
}

// MarkError 标记配置为错误状态
func (cfg *LogParsingCfg) MarkError(errorMessage string) {
	cfg.ErrorState = ErrorStateError
	cfg.ErrorMessage = errorMessage
	cfg.ErrorCount++
	now := time.Now()
	cfg.LastErrorTime = &now
}

// ClearError 清除错误状态
func (cfg *LogParsingCfg) ClearError() {
	cfg.ErrorState = ErrorStateNormal
	cfg.ErrorMessage = ""
	cfg.ErrorCount = 0
	cfg.LastErrorTime = nil
}

// Disable 禁用配置
func (cfg *LogParsingCfg) Disable(reason string) {
	cfg.ErrorState = ErrorStateDisabled
	cfg.ErrorMessage = reason
	now := time.Now()
	cfg.LastErrorTime = &now
}
