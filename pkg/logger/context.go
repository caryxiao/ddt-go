package logger

import "context"

// ctxMarker 是一个私有类型，用作 context.Context 中存储值的键。
// 使用私有类型可以避免与其他包中的键发生冲突。
type ctxMarker struct{}

var (
	// ctxMarkerKey 是用于在 context 中存储和检索 Tags 对象的唯一键。
	ctxMarkerKey = &ctxMarker{}
	// NoopTags 是一个“无操作”的 Tags 实现，当上下文中没有 Tags 时返回它，
	// 避免了空指针检查，简化了代码。
	NoopTags = &noopTags{}
)

// Tags 接口定义了在单个请求上下文中存储和检索键值对日志字段的能力。
// 这些字段（例如 trace_id, user_id）会自动附加到该请求生命周期内的所有日志中。
type Tags interface {
	// Set 设置一个键值对。
	Set(key string, value interface{}) Tags
	// Has 检查某个键是否存在。
	Has(key string) bool
	// Values 以 map 的形式返回所有存储的键值对。
	// 注意：返回的 map 不应该被直接修改。
	Values() map[string]interface{}
}

// --- mapTags: Tags 接口的 map 实现 ---

type mapTags struct {
	values map[string]interface{}
}

func (t *mapTags) Set(key string, value interface{}) Tags {
	t.values[key] = value
	return t
}

func (t *mapTags) Has(key string) bool {
	_, ok := t.values[key]
	return ok
}

func (t *mapTags) Values() map[string]interface{} {
	return t.values
}

// --- noopTags: Tags 接口的“无操作”实现 ---

type noopTags struct{}

func (t *noopTags) Set(key string, value interface{}) Tags { return t }
func (t *noopTags) Has(key string) bool                    { return false }
func (t *noopTags) Values() map[string]interface{}         { return nil }

// Extract 从 context.Context 中提取 Tags 对象。
// 如果上下文中没有设置 Tags，它会返回一个安全的 NoopTags 实例。
func Extract(ctx context.Context) Tags {
	t, ok := ctx.Value(ctxMarkerKey).(Tags)
	if !ok {
		return NoopTags
	}
	return t
}

// SetInContext 将一个 Tags 对象存入 context.Context，并返回一个新的 context。
func SetInContext(ctx context.Context, tags Tags) context.Context {
	return context.WithValue(ctx, ctxMarkerKey, tags)
}

// NewTags 创建一个新的、可用的 Tags 实例。
func NewTags() Tags {
	return &mapTags{values: make(map[string]interface{})}
}
