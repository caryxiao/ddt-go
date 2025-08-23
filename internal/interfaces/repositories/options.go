package repositories

import "gorm.io/gorm"

// ListOption 列表查询选项接口
type ListOption interface {
	Apply(db *gorm.DB) *gorm.DB
}

// listOption 列表查询选项实现
type listOption struct {
	Offset int
	Limit  int
	SortBy string
	Order  string // ASC, DESC
	Filter map[string]interface{}
}

// Apply 应用查询选项到 GORM 查询
func (o *listOption) Apply(db *gorm.DB) *gorm.DB {
	query := db
	
	// 应用过滤条件
	for key, value := range o.Filter {
		query = query.Where(key, value)
	}
	
	// 应用排序
	if o.SortBy != "" {
		query = query.Order(o.SortBy + " " + o.Order)
	}
	
	// 应用分页
	if o.Offset > 0 {
		query = query.Offset(o.Offset)
	}
	if o.Limit > 0 {
		query = query.Limit(o.Limit)
	}
	
	return query
}

// NewListOption 创建新的列表选项
func NewListOption() ListOption {
	return &listOption{
		Offset: 0,
		Limit:  20,
		SortBy: "id",
		Order:  "ASC",
		Filter: make(map[string]interface{}),
	}
}

// WithOffset 设置偏移量
func (o *listOption) WithOffset(offset int) ListOption {
	o.Offset = offset
	return o
}

// WithLimit 设置限制数量
func (o *listOption) WithLimit(limit int) ListOption {
	o.Limit = limit
	return o
}

// WithSort 设置排序
func (o *listOption) WithSort(sortBy, order string) ListOption {
	o.SortBy = sortBy
	o.Order = order
	return o
}

// WithFilter 设置过滤条件
func (o *listOption) WithFilter(key string, value interface{}) ListOption {
	o.Filter[key] = value
	return o
}
