package kvstore_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
	// 导入实现包以触发工厂注册
	_ "github.com/caryxiao/ddt-go/pkg/kvstore/memory"
	_ "github.com/caryxiao/ddt-go/pkg/kvstore/redis"
)

// TestStore 通用存储测试套件
func TestStore(t *testing.T) {
	stores := []struct {
		name   string
		config kvstore.Config
	}{
		{
			name:   "Memory",
			config: kvstore.GetDefaultConfig(kvstore.StoreTypeMemory),
		},
		// Redis 测试需要 Redis 服务器运行
		// {
		// 	name:   "Redis",
		// 	config: kvstore.GetDefaultConfig(kvstore.StoreTypeRedis),
		// },
	}

	for _, storeTest := range stores {
		t.Run(storeTest.name, func(t *testing.T) {
			store, err := kvstore.NewStore(storeTest.config)
			require.NoError(t, err)
			defer store.Close()

			ctx := context.Background()

			// 测试基础字符串操作
			t.Run("BasicStringOperations", func(t *testing.T) {
				testBasicStringOperations(t, ctx, store)
			})

			// 测试类型转换操作
			t.Run("TypeConversions", func(t *testing.T) {
				testTypeConversions(t, ctx, store)
			})

			// 测试对象序列化
			t.Run("ObjectSerialization", func(t *testing.T) {
				testObjectSerialization(t, ctx, store)
			})

			// 测试TTL功能
			t.Run("TTLOperations", func(t *testing.T) {
				testTTLOperations(t, ctx, store)
			})

			// 测试批量操作
			t.Run("BatchOperations", func(t *testing.T) {
				testBatchOperations(t, ctx, store)
			})

			// 测试原子操作
			t.Run("AtomicOperations", func(t *testing.T) {
				testAtomicOperations(t, ctx, store)
			})

			// 测试缓存模式
			t.Run("CachePattern", func(t *testing.T) {
				testCachePattern(t, ctx, store)
			})
		})
	}
}

func testBasicStringOperations(t *testing.T, ctx context.Context, store kvstore.Store) {
	key := "test:string:basic"
	value := "hello world"

	// 测试 Set/Get
	err := store.Set(ctx, key, value)
	assert.NoError(t, err)

	result, err := store.Get(ctx, key)
	assert.NoError(t, err)
	assert.Equal(t, value, result)

	// 测试 Exists
	count, err := store.Exists(ctx, key)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), count)

	// 测试 Del
	deleted, err := store.Del(ctx, key)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), deleted)

	// 验证删除后不存在
	_, err = store.Get(ctx, key)
	assert.Error(t, err)
	assert.Equal(t, kvstore.ErrKeyNotFound, err)
}

func testTypeConversions(t *testing.T, ctx context.Context, store kvstore.Store) {
	// 测试整数
	intKey := "test:int"
	intValue := 42
	err := store.SetInt(ctx, intKey, intValue)
	assert.NoError(t, err)

	resultInt, err := store.GetInt(ctx, intKey)
	assert.NoError(t, err)
	assert.Equal(t, intValue, resultInt)

	// 测试64位整数
	int64Key := "test:int64"
	int64Value := int64(9223372036854775807)
	err = store.SetInt64(ctx, int64Key, int64Value)
	assert.NoError(t, err)

	resultInt64, err := store.GetInt64(ctx, int64Key)
	assert.NoError(t, err)
	assert.Equal(t, int64Value, resultInt64)

	// 测试浮点数
	floatKey := "test:float64"
	floatValue := 3.14159
	err = store.SetFloat64(ctx, floatKey, floatValue)
	assert.NoError(t, err)

	resultFloat, err := store.GetFloat64(ctx, floatKey)
	assert.NoError(t, err)
	assert.InDelta(t, floatValue, resultFloat, 0.00001)

	// 测试布尔值
	boolKey := "test:bool"
	boolValue := true
	err = store.SetBool(ctx, boolKey, boolValue)
	assert.NoError(t, err)

	resultBool, err := store.GetBool(ctx, boolKey)
	assert.NoError(t, err)
	assert.Equal(t, boolValue, resultBool)

	// 测试字节数组
	bytesKey := "test:bytes"
	bytesValue := []byte("hello bytes")
	err = store.SetBytes(ctx, bytesKey, bytesValue)
	assert.NoError(t, err)

	resultBytes, err := store.GetBytes(ctx, bytesKey)
	assert.NoError(t, err)
	assert.Equal(t, bytesValue, resultBytes)

	// 清理
	store.Del(ctx, intKey, int64Key, floatKey, boolKey, bytesKey)
}

type TestUser struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func testObjectSerialization(t *testing.T, ctx context.Context, store kvstore.Store) {
	key := "test:user:1"
	user := &TestUser{
		ID:    1,
		Name:  "Alice",
		Email: "alice@example.com",
	}

	// 测试 Write
	err := store.Write(ctx, key, user)
	assert.NoError(t, err)

	// 测试 Read
	var resultUser TestUser
	exists, err := store.Read(ctx, key, &resultUser)
	assert.NoError(t, err)
	assert.True(t, exists)
	assert.Equal(t, user.ID, resultUser.ID)
	assert.Equal(t, user.Name, resultUser.Name)
	assert.Equal(t, user.Email, resultUser.Email)

	// 测试读取不存在的键
	var notFoundUser TestUser
	exists, err = store.Read(ctx, "test:user:notfound", &notFoundUser)
	assert.NoError(t, err)
	assert.False(t, exists)

	// 清理
	store.Del(ctx, key)
}

func testTTLOperations(t *testing.T, ctx context.Context, store kvstore.Store) {
	key := "test:ttl"
	value := "expires soon"
	ttl := time.Millisecond * 100

	// 测试带TTL的设置
	err := store.SetWithTTL(ctx, key, value, ttl)
	assert.NoError(t, err)

	// 立即检查值
	result, err := store.Get(ctx, key)
	assert.NoError(t, err)
	assert.Equal(t, value, result)

	// 检查TTL
	remainingTTL, err := store.TTL(ctx, key)
	assert.NoError(t, err)
	assert.True(t, remainingTTL > 0)
	assert.True(t, remainingTTL <= ttl)

	// 等待过期
	time.Sleep(ttl + time.Millisecond*10)

	// 验证过期
	_, err = store.Get(ctx, key)
	assert.Error(t, err)
	assert.Equal(t, kvstore.ErrKeyNotFound, err)

	// 测试设置过期时间
	key2 := "test:expire"
	err = store.Set(ctx, key2, "test expire")
	assert.NoError(t, err)

	err = store.Expire(ctx, key2, time.Millisecond*50)
	assert.NoError(t, err)

	time.Sleep(time.Millisecond * 60)

	_, err = store.Get(ctx, key2)
	assert.Error(t, err)
}

func testBatchOperations(t *testing.T, ctx context.Context, store kvstore.Store) {
	// 测试 MSet/MGet
	pairs := map[string]string{
		"test:batch:1": "value1",
		"test:batch:2": "value2",
		"test:batch:3": "value3",
	}

	err := store.MSet(ctx, pairs)
	assert.NoError(t, err)

	keys := []string{"test:batch:1", "test:batch:2", "test:batch:3", "test:batch:notfound"}
	results, err := store.MGet(ctx, keys...)
	assert.NoError(t, err)

	assert.Equal(t, "value1", results["test:batch:1"])
	assert.Equal(t, "value2", results["test:batch:2"])
	assert.Equal(t, "value3", results["test:batch:3"])
	assert.NotContains(t, results, "test:batch:notfound")

	// 测试 Exists 多个键
	count, err := store.Exists(ctx, keys...)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), count) // 只有3个存在

	// 清理
	store.Del(ctx, "test:batch:1", "test:batch:2", "test:batch:3")
}

func testAtomicOperations(t *testing.T, ctx context.Context, store kvstore.Store) {
	// 测试 Increment/Decrement
	counterKey := "test:counter"

	// 初始递增
	result, err := store.Increment(ctx, counterKey, 5)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), result)

	// 继续递增
	result, err = store.Increment(ctx, counterKey, 3)
	assert.NoError(t, err)
	assert.Equal(t, int64(8), result)

	// 递减
	result, err = store.Decrement(ctx, counterKey, 2)
	assert.NoError(t, err)
	assert.Equal(t, int64(6), result)

	// 测试 GetAndDelete
	result2, err := store.GetAndDelete(ctx, counterKey)
	assert.NoError(t, err)
	assert.Equal(t, "6", result2)

	// 验证键已删除
	_, err = store.Get(ctx, counterKey)
	assert.Error(t, err)
	assert.Equal(t, kvstore.ErrKeyNotFound, err)

	// 测试 CompareAndSwap
	casKey := "test:cas"
	err = store.Set(ctx, casKey, "old")
	assert.NoError(t, err)

	// 成功的CAS
	success, err := store.CompareAndSwap(ctx, casKey, "old", "new")
	assert.NoError(t, err)
	assert.True(t, success)

	value, err := store.Get(ctx, casKey)
	assert.NoError(t, err)
	assert.Equal(t, "new", value)

	// 失败的CAS
	success, err = store.CompareAndSwap(ctx, casKey, "old", "newer")
	assert.NoError(t, err)
	assert.False(t, success)

	value, err = store.Get(ctx, casKey)
	assert.NoError(t, err)
	assert.Equal(t, "new", value) // 值没有改变

	// 清理
	store.Del(ctx, casKey)
}

func testCachePattern(t *testing.T, ctx context.Context, store kvstore.Store) {
	key := "test:cache:user:1"
	callCount := 0

	// 定义获取函数
	getter := func(ctx context.Context) (interface{}, error) {
		callCount++
		return &TestUser{
			ID:    1,
			Name:  "Cached User",
			Email: "cached@example.com",
		}, nil
	}

	var user1 TestUser
	err := store.ReadOrGet(ctx, key, &user1, getter)
	assert.NoError(t, err)
	assert.Equal(t, 1, callCount) // 第一次调用获取函数

	// 再次调用，应该从缓存读取
	var user2 TestUser
	err = store.ReadOrGet(ctx, key, &user2, getter)
	assert.NoError(t, err)
	assert.Equal(t, 1, callCount) // 获取函数不应该再次调用

	assert.Equal(t, user1.ID, user2.ID)
	assert.Equal(t, user1.Name, user2.Name)
	assert.Equal(t, user1.Email, user2.Email)

	// 清理
	store.Del(ctx, key)
}

func TestStoreFactory(t *testing.T) {
	// 测试内存存储工厂
	memConfig := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(memConfig)
	assert.NoError(t, err)
	assert.NotNil(t, store)
	store.Close()

	// 测试无效配置
	invalidConfig := kvstore.Config{Type: "invalid"}
	_, err = kvstore.NewStore(invalidConfig)
	assert.Error(t, err)
}

func TestHealthCheck(t *testing.T) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	require.NoError(t, err)
	defer store.Close()

	ctx := context.Background()
	err = store.Ping(ctx)
	assert.NoError(t, err)
}

func TestStats(t *testing.T) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	require.NoError(t, err)
	defer store.Close()

	// 检查统计信息提供者接口
	if statsProvider, ok := store.(kvstore.StatsProvider); ok {
		stats := statsProvider.GetStats()
		assert.NotZero(t, stats.LastReset)

		// 执行一些操作后检查统计
		ctx := context.Background()
		store.Set(ctx, "test", "value")
		store.Get(ctx, "test")
		store.Get(ctx, "nonexistent")

		newStats := statsProvider.GetStats()
		assert.True(t, newStats.Sets > 0)
		assert.True(t, newStats.Hits > 0)
		assert.True(t, newStats.Misses > 0)

		// 重置统计
		statsProvider.ResetStats()
		resetStats := statsProvider.GetStats()
		assert.Equal(t, int64(0), resetStats.Sets)
		assert.Equal(t, int64(0), resetStats.Hits)
		assert.Equal(t, int64(0), resetStats.Misses)
	}
}
