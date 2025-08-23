package models

import (
	"time"
	"github.com/caryxiao/ddt-go/internal/domain"
)

// LogParsingConfig 日志解析配置持久化模型 - 严格对应 000003_create_log_parsing_configs.up.sql
type LogParsingConfig struct {
	BaseModel
	NetworkID        int64  `gorm:"column:network_id;not null;default:0;uniqueIndex:uni_network_addr_event" json:"network_id"`                       // 网络ID
	ConfigName       string `gorm:"column:config_name;size:255;not null;default:''" json:"config_name"`                                              // 配置名称
	IsActive         bool   `gorm:"column:is_active;not null;default:false" json:"is_active"`                                                        // 是否激活
	ContractAddress  string `gorm:"column:contract_address;size:255;not null;default:'';uniqueIndex:uni_network_addr_event" json:"contract_address"` // 监听的合约地址
	ContractName     string `gorm:"column:contract_name;size:255;not null;default:''" json:"contract_name"`                                          // 合约名称
	EventName        string `gorm:"column:event_name;size:255;not null;default:''" json:"event_name"`                                                // 事件名称
	EventDescription string `gorm:"column:event_description;size:255;not null;default:''" json:"event_description"`                                  // 事件描述
	EventSignature   string `gorm:"column:event_signature;size:66;not null;default:'';uniqueIndex:uni_network_addr_event" json:"event_signature"`    // 事件签名哈希
	AbiSignature     string `gorm:"column:abi_signature;type:text" json:"abi_signature"`                                                             // ABI签名
	LastSyncedBlock  uint64     `gorm:"column:last_synced_block;not null;default:0" json:"last_synced_block"`                                            // 最后同步区块
	ParserConfig     string     `gorm:"column:parser_config;type:json;not null" json:"parser_config"`                                                    // 解析器配置 (JSON string)
	ErrorState       string     `gorm:"column:error_state;size:20;not null;default:'normal'" json:"error_state"`                                         // 错误状态
	ErrorMessage     string     `gorm:"column:error_message;type:text" json:"error_message"`                                                            // 错误信息
	ErrorCount       int        `gorm:"column:error_count;not null;default:0" json:"error_count"`                                                       // 连续错误次数
	LastErrorTime    *time.Time `gorm:"column:last_error_time" json:"last_error_time"`                                                                  // 最后错误时间
	CreatedUID       int64      `gorm:"column:created_uid;not null;default:0" json:"created_uid"`                                                        // 创建者ID
	UpdatedUID       int64      `gorm:"column:updated_uid;not null;default:0" json:"updated_uid"`                                                        // 更新者ID
	DeletedUID       int64      `gorm:"column:deleted_uid;not null;default:0" json:"deleted_uid"`                                                        // 删除者ID
}

// TableName 指定表名
func (LogParsingConfig) TableName() string {
	return "log_parsing_configs"
}

// ToEntity 转换为领域实体 - 使用通用转换器确保类型安全
func (l *LogParsingConfig) ToEntity() *domain.LogParsingCfg {
	return &domain.LogParsingCfg{
		BaseEntity:       Converter.ConvertBaseModelToEntity(l.BaseModel),
		NetworkID:        l.NetworkID,
		ConfigName:       l.ConfigName,
		IsActive:         l.IsActive,
		ContractAddress:  l.ContractAddress,
		ContractName:     l.ContractName,
		EventName:        l.EventName,
		EventDescription: l.EventDescription,
		EventSignature:   l.EventSignature,
		AbiSignature:     l.AbiSignature,
		LastSyncedBlock:  l.LastSyncedBlock,
		ParserConfig:     l.ParserConfig,
		ErrorState:       domain.ErrorState(l.ErrorState),
		ErrorMessage:     l.ErrorMessage,
		ErrorCount:       l.ErrorCount,
		LastErrorTime:    l.LastErrorTime,
	}
}

// FromEntity 从领域实体创建模型 - 企业级应用的标准做法
func (l *LogParsingConfig) FromEntity(entity *domain.LogParsingCfg) {
	l.BaseModel = Converter.ConvertEntityToBaseModel(entity.BaseEntity)
	l.NetworkID = entity.NetworkID
	l.ConfigName = entity.ConfigName
	l.IsActive = entity.IsActive
	l.ContractAddress = entity.ContractAddress
	l.ContractName = entity.ContractName
	l.EventName = entity.EventName
	l.EventDescription = entity.EventDescription
	l.EventSignature = entity.EventSignature
	l.AbiSignature = entity.AbiSignature
	l.LastSyncedBlock = entity.LastSyncedBlock
	l.ParserConfig = entity.ParserConfig
	l.ErrorState = string(entity.ErrorState)
	l.ErrorMessage = entity.ErrorMessage
	l.ErrorCount = entity.ErrorCount
	l.LastErrorTime = entity.LastErrorTime
}
