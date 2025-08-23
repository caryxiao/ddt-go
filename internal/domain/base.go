package domain

import "time"

// BaseEntity 基础实体，包含通用字段
type BaseEntity struct {
	ID        uint       `json:"id"`                   // 主键ID
	CreatedAt time.Time  `json:"created_at"`           // 创建时间
	UpdatedAt time.Time  `json:"updated_at"`           // 更新时间
	DeletedAt *time.Time `json:"deleted_at,omitempty"` // 删除时间
}

// IsDeleted 检查实体是否被软删除
func (b BaseEntity) IsDeleted() bool {
	return b.DeletedAt != nil
}
