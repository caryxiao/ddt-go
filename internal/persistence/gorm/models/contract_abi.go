package models

// ContractABI 合约ABI持久化模型 - 严格对应 000005_create_contract_abis.up.sql
type ContractABI struct {
	BaseModel
	NetworkID             int64  `gorm:"column:network_id;not null;default:0;uniqueIndex:uni_network_address" json:"network_id"`                       // 网络ID
	ContractName          string `gorm:"column:contract_name;size:255;not null;default:''" json:"contract_name"`                                       // 合约名称
	ContractAddress       string `gorm:"column:contract_address;size:255;not null;default:'';uniqueIndex:uni_network_address" json:"contract_address"` // 合约地址
	ImplementationAddress string `gorm:"column:implementation_address;size:255;not null;default:''" json:"implementation_address"`                     // 实现合约地址
	Abi                   string `gorm:"column:abi;type:json;not null" json:"abi"`                                                                     // ABI (JSON string)
	IsProxy               bool   `gorm:"column:is_proxy;not null;default:false" json:"is_proxy"`                                                       // 是否为代理合约
	CreatedUID            int64  `gorm:"column:created_uid;not null;default:0" json:"created_uid"`                                                     // 创建者ID
	UpdatedUID            int64  `gorm:"column:updated_uid;not null;default:0" json:"updated_uid"`                                                     // 更新者ID
	DeletedUID            int64  `gorm:"column:deleted_uid;not null;default:0" json:"deleted_uid"`                                                     // 删除者ID
}

// TableName 指定表名
func (ContractABI) TableName() string {
	return "contract_abis"
}
