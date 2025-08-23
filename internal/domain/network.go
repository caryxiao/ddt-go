package domain

// Network 代表一个区块链网络实体
type Network struct {
	BaseEntity
	NativeChainID          string `json:"native_chain_id"`          // 链的原始ID
	Name                   string `json:"name"`                     // 链名称
	Type                   string `json:"type"`                     // 区块链技术类型
	NetworkType            string `json:"network_type"`             // 网络环境类型
	NativeCurrencySymbol   string `json:"native_currency_symbol"`   // 原生代币符号
	NativeCurrencyDecimals int    `json:"native_currency_decimals"` // 原生代币小数位数
	RpcURL                 string `json:"rpc_url"`                  // RPC URL
	WsURL                  string `json:"ws_url"`                   // WebSocket URL
	ExplorerURL            string `json:"explorer_url"`             // 区块浏览器前端URL
	ApiURL                 string `json:"api_url"`                  // 区块浏览器API URL
	ConfirmThreshold       int    `json:"confirm_threshold"`        // 区块确认数阈值
	MaxBlockRange          int    `json:"max_block_range"`          // 单次查询最大区块范围
	IsActive               bool   `json:"is_active"`                // 是否激活
	CreatedUID             int64  `json:"created_uid"`              // 创建者ID
	UpdatedUID             int64  `json:"updated_uid"`              // 更新者ID
	DeletedUID             int64  `json:"deleted_uid"`              // 删除者ID
}
