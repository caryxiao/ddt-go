package repositories

// ListOption 列表查询选项
type ListOption struct {
	Offset int
	Limit  int
	SortBy string
	Order  string // ASC, DESC
	Filter map[string]interface{}
}

// NewListOption 创建新的列表选项
func NewListOption() *ListOption {
	return &ListOption{
		Offset: 0,
		Limit:  20,
		SortBy: "id",
		Order:  "ASC",
		Filter: make(map[string]interface{}),
	}
}

// WithOffset 设置偏移量
func (o *ListOption) WithOffset(offset int) *ListOption {
	o.Offset = offset
	return o
}

// WithLimit 设置限制数量
func (o *ListOption) WithLimit(limit int) *ListOption {
	o.Limit = limit
	return o
}

// WithSort 设置排序
func (o *ListOption) WithSort(sortBy, order string) *ListOption {
	o.SortBy = sortBy
	o.Order = order
	return o
}

// WithFilter 设置过滤条件
func (o *ListOption) WithFilter(key string, value interface{}) *ListOption {
	o.Filter[key] = value
	return o
}
