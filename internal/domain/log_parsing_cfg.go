package domain

type LogParsingCfg struct {
	BaseEntity
	NetworkID        int64  `json:"network_id"`        // 网络ID
	ConfigName       string `json:"config_name"`       // 配置名称
	IsActive         bool   `json:"is_active"`         // 是否激活
	ContractAddress  string `json:"contract_address"`  // 合约地址
	ContractName     string `json:"contract_name"`     // 合约名称
	EventName        string `json:"event_name"`        // 事件名称
	EventDescription string `json:"event_description"` // 事件描述
	EventSignature   string `json:"event_signature"`   // 事件签名
	AbiSignature     string `json:"abi_signature"`     // ABI签名
	LastSyncedBlock  uint64 `json:"last_synced_block"` // 最后同步区块
	ParserConfig     string `json:"parser_config"`     // 解析配置
}
