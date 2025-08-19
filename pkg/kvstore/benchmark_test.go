package kvstore_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
	// 导入实现包
	_ "github.com/caryxiao/ddt-go/pkg/kvstore/memory"
)

// BenchmarkSet 基准测试Set操作
func BenchmarkSet(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("bench:set:%d", i)
			value := fmt.Sprintf("value:%d", i)
			err := store.Set(ctx, key, value)
			if err != nil {
				b.Fatal(err)
			}
			i++
		}
	})
}

// BenchmarkGet 基准测试Get操作
func BenchmarkGet(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 预填充数据
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("bench:get:%d", i)
		value := fmt.Sprintf("value:%d", i)
		err := store.Set(ctx, key, value)
		if err != nil {
			b.Fatal(err)
		}
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("bench:get:%d", i%1000)
			_, err := store.Get(ctx, key)
			if err != nil {
				b.Fatal(err)
			}
			i++
		}
	})
}

// BenchmarkSetInt 基准测试SetInt操作
func BenchmarkSetInt(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench:setint:%d", i)
		err := store.SetInt(ctx, key, i)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkGetInt 基准测试GetInt操作
func BenchmarkGetInt(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 预填充数据
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("bench:getint:%d", i)
		err := store.SetInt(ctx, key, i)
		if err != nil {
			b.Fatal(err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench:getint:%d", i%1000)
		_, err := store.GetInt(ctx, key)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWrite 基准测试对象序列化写入
func BenchmarkWrite(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	type TestData struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Value string `json:"value"`
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench:write:%d", i)
		data := &TestData{
			ID:    i,
			Name:  fmt.Sprintf("name_%d", i),
			Value: fmt.Sprintf("value_%d", i),
		}
		err := store.Write(ctx, key, data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRead 基准测试对象序列化读取
func BenchmarkRead(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	type TestData struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Value string `json:"value"`
	}

	// 预填充数据
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("bench:read:%d", i)
		data := &TestData{
			ID:    i,
			Name:  fmt.Sprintf("name_%d", i),
			Value: fmt.Sprintf("value_%d", i),
		}
		err := store.Write(ctx, key, data)
		if err != nil {
			b.Fatal(err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench:read:%d", i%1000)
		var data TestData
		_, err := store.Read(ctx, key, &data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkIncrement 基准测试递增操作
func BenchmarkIncrement(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("bench:incr:%d", i%100) // 使用100个不同的计数器
			_, err := store.Increment(ctx, key, 1)
			if err != nil {
				b.Fatal(err)
			}
			i++
		}
	})
}

// BenchmarkMSet 基准测试批量设置
func BenchmarkMSet(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pairs := make(map[string]string)
		for j := 0; j < 10; j++ { // 每次批量设置10个键值对
			key := fmt.Sprintf("bench:mset:%d:%d", i, j)
			value := fmt.Sprintf("value:%d:%d", i, j)
			pairs[key] = value
		}
		err := store.MSet(ctx, pairs)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkMGet 基准测试批量获取
func BenchmarkMGet(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 预填充数据
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("bench:mget:%d", i)
		value := fmt.Sprintf("value:%d", i)
		err := store.Set(ctx, key, value)
		if err != nil {
			b.Fatal(err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		keys := make([]string, 10)
		for j := 0; j < 10; j++ {
			keys[j] = fmt.Sprintf("bench:mget:%d", (i*10+j)%1000)
		}
		_, err := store.MGet(ctx, keys...)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCompareAndSwap 基准测试比较并交换
func BenchmarkCompareAndSwap(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 预设置一些键
	for i := 0; i < 100; i++ {
		key := fmt.Sprintf("bench:cas:%d", i)
		err := store.Set(ctx, key, "initial")
		if err != nil {
			b.Fatal(err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench:cas:%d", i%100)
		oldValue := "initial"
		if i%2 == 1 {
			oldValue = "updated"
		}
		newValue := "updated"
		if i%2 == 1 {
			newValue = "initial"
		}
		_, err := store.CompareAndSwap(ctx, key, oldValue, newValue)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkReadOrGet 基准测试缓存模式
func BenchmarkReadOrGet(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	type TestData struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Value string `json:"value"`
	}

	dbCallCount := 0
	getter := func(ctx context.Context) (interface{}, error) {
		dbCallCount++
		return &TestData{
			ID:    dbCallCount,
			Name:  fmt.Sprintf("name_%d", dbCallCount),
			Value: fmt.Sprintf("value_%d", dbCallCount),
		}, nil
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench:readget:%d", i%100) // 100个不同的键，会有缓存命中
		var data TestData
		err := store.ReadOrGet(ctx, key, &data, getter)
		if err != nil {
			b.Fatal(err)
		}
	}

	b.StopTimer()
	b.Logf("Database calls: %d out of %d operations (hit rate: %.2f%%)",
		dbCallCount, b.N, float64(b.N-dbCallCount)/float64(b.N)*100)
}

// BenchmarkMixed 混合操作基准测试
func BenchmarkMixed(b *testing.B) {
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 预填充一些数据
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("bench:mixed:%d", i)
		value := strconv.Itoa(i)
		err := store.Set(ctx, key, value)
		if err != nil {
			b.Fatal(err)
		}
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			op := i % 4
			key := fmt.Sprintf("bench:mixed:%d", i%1000)

			switch op {
			case 0: // 读操作 (40%)
				_, _ = store.Get(ctx, key)
			case 1: // 写操作 (25%)
				value := strconv.Itoa(i)
				_ = store.Set(ctx, key, value)
			case 2: // 递增操作 (25%)
				_, _ = store.Increment(ctx, key, 1)
			case 3: // 删除操作 (10%)
				_, _ = store.Del(ctx, key)
			}
			i++
		}
	})
}
