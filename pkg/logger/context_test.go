package logger

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTags_SetAndGet 测试 Tags 的基本设置和获取功能。
func TestTags_SetAndGet(t *testing.T) {
	tags := NewTags()
	tags.Set("key1", "value1")
	tags.Set("key2", 123)

	assert.True(t, tags.Has("key1"))
	assert.False(t, tags.Has("key3"))
	assert.Equal(t, "value1", tags.Values()["key1"])
	assert.Equal(t, 123, tags.Values()["key2"])
	assert.Len(t, tags.Values(), 2)
}

// TestContextWithTags 测试将 Tags 注入 Context 以及从中提取。
func TestContextWithTags(t *testing.T) {
	// 1. 测试从一个没有 Tags 的 context 中提取
	ctx := context.Background()
	tagsFromEmptyCtx := Extract(ctx)
	// 应该返回一个无操作的 Tags 实例，而不是 nil
	assert.NotNil(t, tagsFromEmptyCtx)
	assert.False(t, tagsFromEmptyCtx.Has("any_key"))
	assert.Nil(t, tagsFromEmptyCtx.Values())

	// 2. 创建一个新的 Tags，设置值，并注入 context
	tags := NewTags()
	tags.Set("trace_id", "xyz-123")
	ctxWithTags := SetInContext(ctx, tags)
	assert.NotEqual(t, ctx, ctxWithTags) // SetInContext 应该返回一个新的 context

	// 3. 从新的 context 中提取 Tags 并验证
	extractedTags := Extract(ctxWithTags)
	assert.NotNil(t, extractedTags)
	assert.True(t, extractedTags.Has("trace_id"))
	assert.Equal(t, "xyz-123", extractedTags.Values()["trace_id"])

	// 4. 再次设置值，验证它是否作用于同一个 map
	extractedTags.Set("user_id", "99")
	assert.Equal(t, "99", extractedTags.Values()["user_id"])
}

// TestNoopTags 测试无操作 Tags 的行为是否符合预期（即所有操作都无效果）。
func TestNoopTags(t *testing.T) {
	noop := NoopTags
	assert.NotNil(t, noop)
	// Set 应该返回自身，并且不产生任何效果
	instance := noop.Set("key", "value")
	assert.False(t, instance.Has("key"))
	assert.Nil(t, instance.Values())
}
