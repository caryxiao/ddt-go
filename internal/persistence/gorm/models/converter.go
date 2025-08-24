package models

import (
	"time"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/pkg/timeutil"
	"gorm.io/gorm"
)

// ModelConverter 提供模型与实体之间的通用转换方法
// 这是企业级应用的标准做法，确保类型安全和代码复用
type ModelConverter struct{}

// NewModelConverter 创建模型转换器实例
func NewModelConverter() *ModelConverter {
	return &ModelConverter{}
}

// ConvertBaseModelToEntity 将 BaseModel 转换为 BaseEntity
// 处理 GORM 特有的时间字段类型转换，确保时间统一为 UTC
func (c *ModelConverter) ConvertBaseModelToEntity(model BaseModel) domain.BaseEntity {
	var deletedAt *time.Time

	// 处理 GORM 软删除字段，确保转换为 UTC
	if model.DeletedAt.Valid {
		utcTime := timeutil.ToUTC(model.DeletedAt.Time)
		deletedAt = &utcTime
	}

	// 确保所有时间字段都是 UTC
	createdAt := timeutil.ToUTC(model.CreatedAt)
	updatedAt := timeutil.ToUTC(model.UpdatedAt)

	return domain.BaseEntity{
		ID:        model.ID,
		CreatedAt: &createdAt,
		UpdatedAt: &updatedAt,
		DeletedAt: deletedAt,
	}
}

// ConvertEntityToBaseModel 将 BaseEntity 转换为 BaseModel
// 用于从领域实体创建持久化模型，确保时间统一为 UTC
func (c *ModelConverter) ConvertEntityToBaseModel(entity domain.BaseEntity) BaseModel {
	var deletedAt gorm.DeletedAt
	var createdAt, updatedAt time.Time

	// 处理时间字段，确保转换为 UTC
	if entity.CreatedAt != nil {
		createdAt = timeutil.ToUTC(*entity.CreatedAt)
	} else {
		createdAt = timeutil.NowUTC() // 如果为空，使用当前 UTC 时间
	}

	if entity.UpdatedAt != nil {
		updatedAt = timeutil.ToUTC(*entity.UpdatedAt)
	} else {
		updatedAt = timeutil.NowUTC() // 如果为空，使用当前 UTC 时间
	}

	// 处理软删除字段，确保 UTC
	if entity.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{
			Time:  timeutil.ToUTC(*entity.DeletedAt),
			Valid: true,
		}
	}

	return BaseModel{
		ID:        entity.ID,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		DeletedAt: deletedAt,
	}
}

// FormatTimeForDisplay 格式化时间用于显示
// 根据需要可以转换为不同时区
func (c *ModelConverter) FormatTimeForDisplay(t time.Time, timezone string) string {
	switch timezone {
	case "CST", "Asia/Shanghai":
		return timeutil.FormatCST(t, timeutil.DisplayDateTime)
	case "UTC":
		return timeutil.FormatUTC(t, timeutil.DisplayDateTime)
	default:
		// 默认使用 CST 显示
		return timeutil.FormatCST(t, timeutil.DisplayDateTime)
	}
}

// FormatEntityTimeForDisplay 格式化实体时间用于显示
func (c *ModelConverter) FormatEntityTimeForDisplay(entity domain.BaseEntity, timezone string) map[string]string {
	result := make(map[string]string)

	if entity.CreatedAt != nil {
		result["created_at"] = c.FormatTimeForDisplay(*entity.CreatedAt, timezone)
	}
	if entity.UpdatedAt != nil {
		result["updated_at"] = c.FormatTimeForDisplay(*entity.UpdatedAt, timezone)
	}
	if entity.DeletedAt != nil {
		result["deleted_at"] = c.FormatTimeForDisplay(*entity.DeletedAt, timezone)
	}

	return result
}

// ContractABIToDomain 将 ContractABI 模型转换为领域实体
func ContractABIToDomain(model *ContractABI) *domain.ContractABI {
	if model == nil {
		return nil
	}

	return &domain.ContractABI{
		BaseEntity:            Converter.ConvertBaseModelToEntity(model.BaseModel),
		NetworkID:             model.NetworkID,
		ContractName:          model.ContractName,
		ContractAddress:       model.ContractAddress,
		ImplementationAddress: model.ImplementationAddress,
		ABI:                   model.Abi,
	}
}

// ContractABIToModel 将 ContractABI 领域实体转换为模型
func ContractABIToModel(entity *domain.ContractABI) *ContractABI {
	if entity == nil {
		return nil
	}

	return &ContractABI{
		BaseModel:             Converter.ConvertEntityToBaseModel(entity.BaseEntity),
		NetworkID:             entity.NetworkID,
		ContractName:          entity.ContractName,
		ContractAddress:       entity.ContractAddress,
		ImplementationAddress: entity.ImplementationAddress,
		Abi:                   entity.ABI,
	}
}

// TokenBalanceLedgerToDomain 将 TokenBalanceLedger 模型转换为领域实体
func TokenBalanceLedgerToDomain(model *TokenBalanceLedger) *domain.TokenBalanceLedger {
	if model == nil {
		return nil
	}

	return &domain.TokenBalanceLedger{
		BaseEntity:     Converter.ConvertBaseModelToEntity(model.BaseModel),
		NetworkID:      model.NetworkID,
		TokenAddress:   model.TokenAddress,
		AccountAddress: model.AccountAddress,
		ChangeType:     domain.ChangeType(model.ChangeType),
		ChangeAmount:   model.ChangeAmount,
		BalanceAfter:   model.BalanceAfter,
		RelatedTxHash:  model.RelatedTxHash,
		RelatedLogID:   model.RelatedLogID,
		BlockNumber:    model.BlockNumber,
		EventTime:      model.EventTime,

	}
}

// TokenBalanceLedgerToModel 将 TokenBalanceLedger 领域实体转换为模型
func TokenBalanceLedgerToModel(entity *domain.TokenBalanceLedger) *TokenBalanceLedger {
	if entity == nil {
		return nil
	}

	return &TokenBalanceLedger{
		BaseModel:      Converter.ConvertEntityToBaseModel(entity.BaseEntity),
		NetworkID:      entity.NetworkID,
		TokenAddress:   entity.TokenAddress,
		AccountAddress: entity.AccountAddress,
		ChangeType:     string(entity.ChangeType),
		ChangeAmount:   entity.ChangeAmount,
		BalanceAfter:   entity.BalanceAfter,
		RelatedTxHash:  entity.RelatedTxHash,
		RelatedLogID:   entity.RelatedLogID,
		BlockNumber:    entity.BlockNumber,
		EventTime:      entity.EventTime,

	}
}

// PointsLedgerToDomain 将 PointsLedger 模型转换为领域实体
func PointsLedgerToDomain(model *PointsLedger) *domain.PointsLedger {
	if model == nil {
		return nil
	}

	// 安全地处理时间指针
	var calculationPeriodStart, calculationPeriodEnd time.Time
	if model.CalculationPeriodStart != nil {
		calculationPeriodStart = *model.CalculationPeriodStart
	}
	if model.CalculationPeriodEnd != nil {
		calculationPeriodEnd = *model.CalculationPeriodEnd
	}

	return &domain.PointsLedger{
		BaseEntity:             Converter.ConvertBaseModelToEntity(model.BaseModel),
		NetworkID:              model.NetworkID,
		AccountAddress:         model.AccountAddress,
		ChangeType:             model.ChangeType,
		ChangePoint:            model.ChangePoints,
		TotalPointAfter:        model.TotalPointsAfter,
		RelatedBalanceLedgerID: model.RelatedBalanceLedgerID,
		CalculationPeriodStart: calculationPeriodStart,
		CalculationPeriodEnd:   calculationPeriodEnd,
		BaseBalance:            model.BaseBalance,
		HoldingHours:           model.HoldingHours,
		Rate:                   model.Rate,
	}
}

// PointsLedgerToModel 将 PointsLedger 领域实体转换为模型
func PointsLedgerToModel(entity *domain.PointsLedger) *PointsLedger {
	if entity == nil {
		return nil
	}

	return &PointsLedger{
		BaseModel:              Converter.ConvertEntityToBaseModel(entity.BaseEntity),
		NetworkID:              entity.NetworkID,
		AccountAddress:         entity.AccountAddress,
		ChangeType:             entity.ChangeType,
		ChangePoints:           entity.ChangePoint,
		TotalPointsAfter:       entity.TotalPointAfter,
		RelatedBalanceLedgerID: entity.RelatedBalanceLedgerID,
		CalculationPeriodStart: &entity.CalculationPeriodStart,
		CalculationPeriodEnd:   &entity.CalculationPeriodEnd,
		BaseBalance:            entity.BaseBalance,
		HoldingHours:           entity.HoldingHours,
		Rate:                   entity.Rate,
	}
}

// 全局转换器实例
var Converter = NewModelConverter()
