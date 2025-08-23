package models

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 基础持久化模型，包含通用字段 - 对应迁移文件中的通用字段
// 使用 GORM 标准时间字段，这是业内最佳实践
type BaseModel struct {
	ID        uint           `gorm:"primarykey;column:id" json:"id"`                      // 主键ID
	CreatedAt time.Time      `gorm:"column:created_at" json:"created_at"`                 // 创建时间 - GORM 自动管理
	UpdatedAt time.Time      `gorm:"column:updated_at" json:"updated_at"`                 // 更新时间 - GORM 自动管理
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"` // 删除时间 - GORM 软删除
}
