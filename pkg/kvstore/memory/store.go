package memory

import (
	"context"
	"reflect"
	"sync"
	"time"

	"github.com/pkg/errors"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
	"github.com/caryxiao/ddt-go/pkg/kvstore/serializers"
)

// memoryItem 内存存储项
type memoryItem struct {
	value      string
	expiration time.Time
	hasExpiry  bool
}

// isExpired 检查项是否过期
func (i *memoryItem) isExpired() bool {
	return i.hasExpiry && time.Now().After(i.expiration)
}

// MemoryStore 内存存储实现
type MemoryStore struct {
	mu         sync.RWMutex
	data       map[string]*memoryItem
	serializer kvstore.Serializer
	stats      kvstore.Stats
	closed     bool
}

// NewMemoryStore 创建新的内存存储
func NewMemoryStore(config kvstore.Config) (*MemoryStore, error) {
	// 创建序列化器
	serializerType := config.Serializer.Type
	if serializerType == "" {
		serializerType = "json"
	}

	serializer, err := serializers.CreateSerializer(serializerType)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create serializer")
	}

	store := &MemoryStore{
		data:       make(map[string]*memoryItem),
		serializer: serializer,
		stats:      kvstore.Stats{LastReset: time.Now()},
	}

	// 启动清理协程
	go store.cleanupExpired()

	return store, nil
}

// Get 获取字符串值
func (m *MemoryStore) Get(ctx context.Context, key string) (string, error) {
	if err := m.checkClosed(); err != nil {
		return "", err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	item, exists := m.data[key]
	if !exists {
		m.stats.Misses++
		return "", kvstore.ErrKeyNotFound
	}

	if item.isExpired() {
		m.stats.Misses++
		// 惰性删除过期项
		go func() {
			m.mu.Lock()
			delete(m.data, key)
			m.mu.Unlock()
		}()
		return "", kvstore.ErrKeyNotFound
	}

	m.stats.Hits++
	return item.value, nil
}

// Set 设置字符串值
func (m *MemoryStore) Set(ctx context.Context, key, value string) error {
	return m.SetWithTTL(ctx, key, value, 0)
}

// SetWithTTL 设置字符串值并指定TTL
func (m *MemoryStore) SetWithTTL(ctx context.Context, key, value string, ttl time.Duration) error {
	if err := m.checkClosed(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	item := &memoryItem{
		value: value,
	}

	if ttl > 0 {
		item.expiration = time.Now().Add(ttl)
		item.hasExpiry = true
	}

	m.data[key] = item
	m.stats.Sets++
	return nil
}

// Del 删除键
func (m *MemoryStore) Del(ctx context.Context, keys ...string) (int64, error) {
	if err := m.checkClosed(); err != nil {
		return 0, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	deleted := int64(0)
	for _, key := range keys {
		if _, exists := m.data[key]; exists {
			delete(m.data, key)
			deleted++
		}
	}

	m.stats.Deletes += deleted
	return deleted, nil
}

// Exists 检查键是否存在
func (m *MemoryStore) Exists(ctx context.Context, keys ...string) (int64, error) {
	if err := m.checkClosed(); err != nil {
		return 0, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	count := int64(0)
	for _, key := range keys {
		if item, exists := m.data[key]; exists && !item.isExpired() {
			count++
		}
	}

	return count, nil
}

// TTL 获取键的剩余生存时间
func (m *MemoryStore) TTL(ctx context.Context, key string) (time.Duration, error) {
	if err := m.checkClosed(); err != nil {
		return 0, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	item, exists := m.data[key]
	if !exists {
		return -2 * time.Second, nil // 键不存在
	}

	if !item.hasExpiry {
		return -1 * time.Second, nil // 永不过期
	}

	if item.isExpired() {
		return -2 * time.Second, nil // 已过期
	}

	return time.Until(item.expiration), nil
}

// Expire 设置键的过期时间
func (m *MemoryStore) Expire(ctx context.Context, key string, ttl time.Duration) error {
	if err := m.checkClosed(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	item, exists := m.data[key]
	if !exists {
		return kvstore.ErrKeyNotFound
	}

	if ttl > 0 {
		item.expiration = time.Now().Add(ttl)
		item.hasExpiry = true
	} else {
		item.hasExpiry = false
	}

	return nil
}

// GetInt 获取整数值
func (m *MemoryStore) GetInt(ctx context.Context, key string) (int, error) {
	value, err := m.Get(ctx, key)
	if err != nil {
		return 0, err
	}

	var result int
	if err := kvstore.ConvertFromString(value, &result); err != nil {
		return 0, errors.Wrap(err, "failed to convert value to int")
	}

	return result, nil
}

// SetInt 设置整数值
func (m *MemoryStore) SetInt(ctx context.Context, key string, value int, ttl ...time.Duration) error {
	return m.SetWithTTL(ctx, key, kvstore.ConvertToString(value), kvstore.ParseTTL(ttl...))
}

// GetInt64 获取64位整数值
func (m *MemoryStore) GetInt64(ctx context.Context, key string) (int64, error) {
	value, err := m.Get(ctx, key)
	if err != nil {
		return 0, err
	}

	var result int64
	if err := kvstore.ConvertFromString(value, &result); err != nil {
		return 0, errors.Wrap(err, "failed to convert value to int64")
	}

	return result, nil
}

// SetInt64 设置64位整数值
func (m *MemoryStore) SetInt64(ctx context.Context, key string, value int64, ttl ...time.Duration) error {
	return m.SetWithTTL(ctx, key, kvstore.ConvertToString(value), kvstore.ParseTTL(ttl...))
}

// GetFloat64 获取浮点数值
func (m *MemoryStore) GetFloat64(ctx context.Context, key string) (float64, error) {
	value, err := m.Get(ctx, key)
	if err != nil {
		return 0, err
	}

	var result float64
	if err := kvstore.ConvertFromString(value, &result); err != nil {
		return 0, errors.Wrap(err, "failed to convert value to float64")
	}

	return result, nil
}

// SetFloat64 设置浮点数值
func (m *MemoryStore) SetFloat64(ctx context.Context, key string, value float64, ttl ...time.Duration) error {
	return m.SetWithTTL(ctx, key, kvstore.ConvertToString(value), kvstore.ParseTTL(ttl...))
}

// GetBool 获取布尔值
func (m *MemoryStore) GetBool(ctx context.Context, key string) (bool, error) {
	value, err := m.Get(ctx, key)
	if err != nil {
		return false, err
	}

	var result bool
	if err := kvstore.ConvertFromString(value, &result); err != nil {
		return false, errors.Wrap(err, "failed to convert value to bool")
	}

	return result, nil
}

// SetBool 设置布尔值
func (m *MemoryStore) SetBool(ctx context.Context, key string, value bool, ttl ...time.Duration) error {
	return m.SetWithTTL(ctx, key, kvstore.ConvertToString(value), kvstore.ParseTTL(ttl...))
}

// GetBytes 获取字节数组
func (m *MemoryStore) GetBytes(ctx context.Context, key string) ([]byte, error) {
	value, err := m.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	return []byte(value), nil
}

// SetBytes 设置字节数组
func (m *MemoryStore) SetBytes(ctx context.Context, key string, value []byte, ttl ...time.Duration) error {
	return m.SetWithTTL(ctx, key, string(value), kvstore.ParseTTL(ttl...))
}

// Read 读取对象
func (m *MemoryStore) Read(ctx context.Context, key string, obj interface{}) (bool, error) {
	if err := kvstore.ValidateObject(obj); err != nil {
		return false, err
	}

	data, err := m.GetBytes(ctx, key)
	if err != nil {
		if errors.Is(err, kvstore.ErrKeyNotFound) {
			return false, nil
		}
		return false, err
	}

	if len(data) == 0 {
		return false, nil
	}

	if err := m.serializer.Unmarshal(data, obj); err != nil {
		return false, errors.Wrap(err, "failed to unmarshal object")
	}

	return true, nil
}

// Write 写入对象
func (m *MemoryStore) Write(ctx context.Context, key string, obj interface{}, ttl ...time.Duration) error {
	if obj == nil {
		return errors.New("cannot write nil object")
	}

	data, err := m.serializer.Marshal(obj)
	if err != nil {
		return errors.Wrap(err, "failed to marshal object")
	}

	return m.SetBytes(ctx, key, data, ttl...)
}

// ReadOrGet 读取或获取对象（缓存模式）
func (m *MemoryStore) ReadOrGet(ctx context.Context, key string, obj interface{}, getter kvstore.GetterFunc, ttl ...time.Duration) error {
	if err := kvstore.ValidateObject(obj); err != nil {
		return err
	}

	// 尝试从缓存读取
	exists, err := m.Read(ctx, key, obj)
	if err != nil {
		return errors.Wrap(err, "failed to read from cache")
	}

	if exists {
		return nil // 缓存命中
	}

	// 缓存未命中，调用获取函数
	data, err := getter(ctx)
	if err != nil {
		return errors.Wrap(err, "getter function failed")
	}

	if data == nil {
		return errors.New("getter function returned nil data")
	}

	// 类型检查
	checker := kvstore.NewTypeChecker()
	if !checker.TypesMatch(obj, data) {
		return errors.New("getter result type does not match target object type")
	}

	// 将数据赋值给目标对象
	if err := m.copyValue(data, obj); err != nil {
		return errors.Wrap(err, "failed to copy data to target object")
	}

	// 写入缓存
	if err := m.Write(ctx, key, data, ttl...); err != nil {
		// 写入缓存失败不应该影响正常的数据返回
		// 这里可以记录日志
	}

	return nil
}

// GetAndDelete 获取并删除
func (m *MemoryStore) GetAndDelete(ctx context.Context, key string) (string, error) {
	if err := m.checkClosed(); err != nil {
		return "", err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	item, exists := m.data[key]
	if !exists {
		return "", kvstore.ErrKeyNotFound
	}

	if item.isExpired() {
		delete(m.data, key)
		return "", kvstore.ErrKeyNotFound
	}

	value := item.value
	delete(m.data, key)
	m.stats.Deletes++
	return value, nil
}

// CompareAndSwap 比较并交换
func (m *MemoryStore) CompareAndSwap(ctx context.Context, key, oldValue, newValue string, ttl ...time.Duration) (bool, error) {
	if err := m.checkClosed(); err != nil {
		return false, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	item, exists := m.data[key]

	// 如果键不存在
	if !exists {
		// 只有当期望的旧值为空字符串时才能设置新值
		if oldValue != "" {
			return false, nil
		}
		// 创建新项并设置
		newItem := &memoryItem{
			value: newValue,
		}

		if len(ttl) > 0 && ttl[0] > 0 {
			newItem.expiration = time.Now().Add(ttl[0])
			newItem.hasExpiry = true
		}

		m.data[key] = newItem
		m.stats.Sets++
		return true, nil
	}

	// 如果键存在但已过期
	if item.isExpired() {
		delete(m.data, key)
		// 如果期望的旧值为空，则可以设置新值
		if oldValue == "" {
			newItem := &memoryItem{
				value: newValue,
			}

			if len(ttl) > 0 && ttl[0] > 0 {
				newItem.expiration = time.Now().Add(ttl[0])
				newItem.hasExpiry = true
			}

			m.data[key] = newItem
			m.stats.Sets++
			return true, nil
		}
		return false, nil
	}

	// 键存在且未过期，检查值是否匹配
	if item.value != oldValue {
		return false, nil
	}

	// 执行交换
	newItem := &memoryItem{
		value: newValue,
	}

	if len(ttl) > 0 && ttl[0] > 0 {
		newItem.expiration = time.Now().Add(ttl[0])
		newItem.hasExpiry = true
	}

	m.data[key] = newItem
	m.stats.Sets++
	return true, nil
}

// Increment 递增
func (m *MemoryStore) Increment(ctx context.Context, key string, delta int64) (int64, error) {
	if err := m.checkClosed(); err != nil {
		return 0, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	item, exists := m.data[key]
	var currentValue int64 = 0

	if exists && !item.isExpired() {
		var err error
		if err = kvstore.ConvertFromString(item.value, &currentValue); err != nil {
			return 0, errors.Wrap(err, "failed to convert current value to int64")
		}
	}

	newValue := currentValue + delta

	newItem := &memoryItem{
		value: kvstore.ConvertToString(newValue),
	}

	if exists && item.hasExpiry {
		newItem.expiration = item.expiration
		newItem.hasExpiry = true
	}

	m.data[key] = newItem
	m.stats.Sets++
	return newValue, nil
}

// Decrement 递减
func (m *MemoryStore) Decrement(ctx context.Context, key string, delta int64) (int64, error) {
	return m.Increment(ctx, key, -delta)
}

// MGet 批量获取
func (m *MemoryStore) MGet(ctx context.Context, keys ...string) (map[string]string, error) {
	if err := m.checkClosed(); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]string)

	for _, key := range keys {
		if item, exists := m.data[key]; exists && !item.isExpired() {
			result[key] = item.value
			m.stats.Hits++
		} else {
			m.stats.Misses++
		}
	}

	return result, nil
}

// MSet 批量设置
func (m *MemoryStore) MSet(ctx context.Context, pairs map[string]string, ttl ...time.Duration) error {
	if err := m.checkClosed(); err != nil {
		return err
	}

	expiry := kvstore.ParseTTL(ttl...)

	m.mu.Lock()
	defer m.mu.Unlock()

	for key, value := range pairs {
		item := &memoryItem{
			value: value,
		}

		if expiry > 0 {
			item.expiration = time.Now().Add(expiry)
			item.hasExpiry = true
		}

		m.data[key] = item
		m.stats.Sets++
	}

	return nil
}

// MSetWithTTL 批量设置（每个键不同的TTL）
func (m *MemoryStore) MSetWithTTL(ctx context.Context, pairs map[string]string, ttls map[string]time.Duration) error {
	if err := m.checkClosed(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for key, value := range pairs {
		item := &memoryItem{
			value: value,
		}

		if ttl, exists := ttls[key]; exists && ttl > 0 {
			item.expiration = time.Now().Add(ttl)
			item.hasExpiry = true
		}

		m.data[key] = item
		m.stats.Sets++
	}

	return nil
}

// Pipeline 创建管道（内存存储中管道操作直接执行）
func (m *MemoryStore) Pipeline() kvstore.Pipeline {
	return NewMemoryPipeline(m)
}

// Ping 健康检查
func (m *MemoryStore) Ping(ctx context.Context) error {
	if m.closed {
		return errors.New("memory store is closed")
	}
	return nil
}

// Close 关闭存储
func (m *MemoryStore) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil
	}

	m.closed = true
	m.data = nil
	return nil
}

// GetStats 获取统计信息
func (m *MemoryStore) GetStats() kvstore.Stats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := m.stats
	stats.Connections = 1 // 内存存储总是只有一个连接
	return stats
}

// ResetStats 重置统计信息
func (m *MemoryStore) ResetStats() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.stats = kvstore.Stats{LastReset: time.Now()}
}

// checkClosed 检查存储是否已关闭
func (m *MemoryStore) checkClosed() error {
	if m.closed {
		return errors.New("memory store is closed")
	}
	return nil
}

// copyValue 使用反射复制值
func (m *MemoryStore) copyValue(src, dst interface{}) error {
	srcVal := reflect.ValueOf(src)
	dstVal := reflect.ValueOf(dst)

	if dstVal.Kind() != reflect.Ptr {
		return errors.New("destination must be a pointer")
	}

	if srcVal.Kind() == reflect.Ptr {
		srcVal = srcVal.Elem()
	}

	dstVal = dstVal.Elem()

	if !srcVal.Type().AssignableTo(dstVal.Type()) {
		return errors.Errorf("cannot assign %v to %v", srcVal.Type(), dstVal.Type())
	}

	dstVal.Set(srcVal)
	return nil
}

// cleanupExpired 清理过期项
func (m *MemoryStore) cleanupExpired() {
	ticker := time.NewTicker(time.Minute) // 每分钟清理一次
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.mu.Lock()
			for key, item := range m.data {
				if item.isExpired() {
					delete(m.data, key)
				}
			}
			m.mu.Unlock()
		}

		// 检查是否已关闭
		m.mu.RLock()
		closed := m.closed
		m.mu.RUnlock()

		if closed {
			return
		}
	}
}
