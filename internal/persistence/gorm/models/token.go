package models

import "github.com/caryxiao/ddt-go/internal/domain"

// Token 代币持久化模型 - 严格对应 000002_create_tokens.up.sql
type Token struct {
	BaseModel
	NetworkID        int64  `gorm:"column:network_id;not null;default:0;uniqueIndex:uni_network_address" json:"network_id"`                 // 网络ID
	TokenName        string `gorm:"column:token_name;size:255;not null;default:''" json:"token_name"`                                       // 代币名称
	TokenSymbol      string `gorm:"column:token_symbol;size:255;not null;default:''" json:"token_symbol"`                                   // 代币符号
	TokenDecimals    int    `gorm:"column:token_decimals;not null;default:0" json:"token_decimals"`                                         // 代币小数位数
	TokenType        string `gorm:"column:token_type;size:50;not null;default:''" json:"token_type"`                                        // 代币类型
	TokenAddress     string `gorm:"column:token_address;size:255;not null;default:'';uniqueIndex:uni_network_address" json:"token_address"` // 代币地址
	TokenLogo        string `gorm:"column:token_logo;size:255;not null;default:''" json:"token_logo"`                                       // 代币Logo
	TokenDescription string `gorm:"column:token_description;size:255;not null;default:''" json:"token_description"`                         // 代币描述
	IsActive         bool   `gorm:"column:is_active;not null;default:false" json:"is_active"`                                               // 是否激活
	CreatedUID       int64  `gorm:"column:created_uid;not null;default:0" json:"created_uid"`                                               // 创建者ID
	UpdatedUID       int64  `gorm:"column:updated_uid;not null;default:0" json:"updated_uid"`                                               // 更新者ID
	DeletedUID       int64  `gorm:"column:deleted_uid;not null;default:0" json:"deleted_uid"`                                               // 删除者ID
}

// TableName 指定表名
func (Token) TableName() string {
	return "tokens"
}

// ToEntity 转换为领域实体
func (t *Token) ToEntity() *domain.Token {
	return &domain.Token{
		NetworkID:   t.NetworkID,
		TokenName:   t.TokenName,
		TokenSymbol: t.TokenSymbol,
		Decimals:    t.TokenDecimals,
		TokenType:   domain.TokenType(t.TokenType),
		Address:     t.TokenAddress,
		LogoURL:     t.TokenLogo,
		Description: t.TokenDescription,
		IsActive:    t.IsActive,
	}
}
