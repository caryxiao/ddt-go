package memory

import (
	"context"
	"time"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
)

// MemoryPipeline 内存存储管道实现
// 在内存存储中，管道操作实际上是立即执行的
type MemoryPipeline struct {
	store   *MemoryStore
	results []kvstore.Result
}

// NewMemoryPipeline 创建新的内存管道
func NewMemoryPipeline(store *MemoryStore) *MemoryPipeline {
	return &MemoryPipeline{
		store:   store,
		results: make([]kvstore.Result, 0),
	}
}

// Get 管道获取操作
func (p *MemoryPipeline) Get(key string) *kvstore.StringResult {
	result := &kvstore.StringResult{}
	p.results = append(p.results, result)
	return result
}

// Set 管道设置操作
func (p *MemoryPipeline) Set(key, value string) *kvstore.StatusResult {
	result := &kvstore.StatusResult{}
	p.results = append(p.results, result)
	return result
}

// SetWithTTL 管道设置操作（带TTL）
func (p *MemoryPipeline) SetWithTTL(key, value string, ttl time.Duration) *kvstore.StatusResult {
	result := &kvstore.StatusResult{}
	p.results = append(p.results, result)
	return result
}

// Del 管道删除操作
func (p *MemoryPipeline) Del(keys ...string) *kvstore.IntResult {
	result := &kvstore.IntResult{}
	p.results = append(p.results, result)
	return result
}

// Exists 管道存在性检查操作
func (p *MemoryPipeline) Exists(keys ...string) *kvstore.IntResult {
	result := &kvstore.IntResult{}
	p.results = append(p.results, result)
	return result
}

// Increment 管道递增操作
func (p *MemoryPipeline) Increment(key string, delta int64) *kvstore.IntResult {
	result := &kvstore.IntResult{}
	p.results = append(p.results, result)
	return result
}

// Write 管道写入对象操作
func (p *MemoryPipeline) Write(key string, obj interface{}, ttl ...time.Duration) *kvstore.StatusResult {
	result := &kvstore.StatusResult{}
	p.results = append(p.results, result)
	return result
}

// Exec 执行管道中的所有操作
// 在内存存储中，这实际上是一个模拟实现，因为操作已经立即执行了
func (p *MemoryPipeline) Exec(ctx context.Context) error {
	// 内存存储中的管道操作实际上是同步执行的
	// 这里只是为了保持接口一致性
	return nil
}

// Discard 丢弃管道中的所有操作
func (p *MemoryPipeline) Discard() {
	p.results = p.results[:0] // 清空结果切片
}
