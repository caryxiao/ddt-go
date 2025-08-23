package models

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 基础持久化模型，包含通用字段 - 对应迁移文件中的通用字段
type BaseModel struct {
	ID        uint           `gorm:"primarykey;column:id" json:"id"`                                   // 主键ID
	CreatedAt *time.Time     `gorm:"column:created_at;default:null" json:"created_at"`                 // 创建时间
	UpdatedAt *time.Time     `gorm:"column:updated_at;default:null" json:"updated_at"`                 // 更新时间
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index;default:null" json:"deleted_at,omitempty"` // 删除时间
}
