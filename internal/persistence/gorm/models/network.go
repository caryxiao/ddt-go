package models

import "github.com/caryxiao/ddt-go/internal/domain"

// Network 区块链网络持久化模型 - 严格对应 000001_create_networks.up.sql
type Network struct {
	BaseModel
	NativeChainID          string `gorm:"column:native_chain_id;uniqueIndex;size:255;not null;default:''" json:"native_chain_id"`   // 链的原始ID
	Name                   string `gorm:"column:name;size:255;not null;default:''" json:"name"`                                     // 链名称
	Type                   string `gorm:"column:type;size:50;not null;default:''" json:"type"`                                      // 区块链技术类型
	NetworkType            string `gorm:"column:network_type;size:50;not null;default:''" json:"network_type"`                      // 网络环境类型
	NativeCurrencySymbol   string `gorm:"column:native_currency_symbol;size:255;not null;default:''" json:"native_currency_symbol"` // 原生代币符号
	NativeCurrencyDecimals int    `gorm:"column:native_currency_decimals;not null;default:0" json:"native_currency_decimals"`       // 原生代币小数位数
	RpcURL                 string `gorm:"column:rpc_url;size:255;not null;default:''" json:"rpc_url"`                               // RPC URL
	WsURL                  string `gorm:"column:ws_url;size:255;not null;default:''" json:"ws_url"`                                 // WebSocket URL
	ExplorerURL            string `gorm:"column:explorer_url;size:255;not null;default:''" json:"explorer_url"`                     // 区块浏览器前端URL
	ApiURL                 string `gorm:"column:api_url;size:255;not null;default:''" json:"api_url"`                               // 区块浏览器API URL
	ConfirmThreshold       int    `gorm:"column:confirm_threshold;not null;default:12" json:"confirm_threshold"`                    // 区块确认数阈值
	MaxBlockRange          int    `gorm:"column:max_block_range;not null;default:1000" json:"max_block_range"`                      // 单次查询最大区块范围
	IsActive               bool   `gorm:"column:is_active;not null;default:false" json:"is_active"`                                 // 是否激活
	CreatedUID             int64  `gorm:"column:created_uid;not null;default:0" json:"created_uid"`                                 // 创建者ID
	UpdatedUID             int64  `gorm:"column:updated_uid;not null;default:0" json:"updated_uid"`                                 // 更新者ID
	DeletedUID             int64  `gorm:"column:deleted_uid;not null;default:0" json:"deleted_uid"`                                 // 删除者ID
}

// TableName 指定表名
func (Network) TableName() string {
	return "networks"
}

// ToEntity 转换为领域实体
func (n *Network) ToEntity() *domain.Network {
	return &domain.Network{
		NativeChainID:          n.NativeChainID,
		Name:                   n.Name,
		Type:                   n.Type,
		NetworkType:            n.NetworkType,
		NativeCurrencySymbol:   n.NativeCurrencySymbol,
		NativeCurrencyDecimals: n.NativeCurrencyDecimals,
		RpcURL:                 n.RpcURL,
		WsURL:                  n.WsURL,
		ExplorerURL:            n.ExplorerURL,
		ApiURL:                 n.ApiURL,
		ConfirmThreshold:       n.ConfirmThreshold,
		MaxBlockRange:          n.MaxBlockRange,
		IsActive:               n.IsActive,
	}
}
