package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
	// 导入Redis实现
	_ "github.com/caryxiao/ddt-go/pkg/kvstore/redis"
)

func main() {
	// Redis配置示例
	redisConfig := kvstore.Config{
		Type: kvstore.StoreTypeRedis,
		Redis: kvstore.RedisConfig{
			Addrs:        []string{"localhost:6379"},
			Password:     "", // 如果有密码请填写
			DB:           0,  // 使用数据库0
			PoolSize:     10,
			MinIdleConns: 3,
			MaxRetries:   3,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
		},
		Serializer: kvstore.SerializerConfig{
			Type: "json",
		},
		Performance: kvstore.PerformanceConfig{
			BatchSize:         100,
			PipelineTimeout:   5 * time.Second,
			EnableCompression: false,
		},
		Metrics: kvstore.MetricsConfig{
			Enabled:   true,
			Namespace: "myapp_kvstore",
		},
	}

	// 创建Redis存储
	store, err := kvstore.NewStore(redisConfig)
	if err != nil {
		log.Printf("无法连接到Redis，错误: %v", err)
		log.Println("请确保Redis服务器正在运行在localhost:6379")
		return
	}
	defer store.Close()

	ctx := context.Background()

	// 测试连接
	err = store.Ping(ctx)
	if err != nil {
		log.Fatal("Redis连接测试失败:", err)
	}
	fmt.Println("✓ Redis连接成功")

	// Redis特有的功能示例
	redisSpecificExample(store)

	// 管道操作示例
	pipelineExample(store)

	// 性能测试示例
	performanceExample(store)

	// 统计信息示例
	statsExample(store)
}

func redisSpecificExample(store kvstore.Store) {
	fmt.Println("\n=== Redis特有功能示例 ===")

	ctx := context.Background()

	// 设置带过期时间的键
	err := store.SetWithTTL(ctx, "session:user123", "session_data", 1*time.Hour)
	if err != nil {
		log.Fatal(err)
	}

	// 检查TTL
	ttl, err := store.TTL(ctx, "session:user123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("会话TTL: %v\n", ttl)

	// 原子递增（用于计数器）
	views, err := store.Increment(ctx, "page:views", 1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("页面浏览量: %d\n", views)

	// 再次递增
	views, err = store.Increment(ctx, "page:views", 5)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("页面浏览量: %d\n", views)

	// 比较并交换（分布式锁基础）
	lockKey := "lock:resource123"
	acquired, err := store.CompareAndSwap(ctx, lockKey, "", "locked", 30*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("锁获取成功: %t\n", acquired)

	// 清理
	store.Del(ctx, "session:user123", "page:views", lockKey)
}

func pipelineExample(store kvstore.Store) {
	fmt.Println("\n=== 管道操作示例 ===")

	ctx := context.Background()

	// 创建管道
	pipe := store.Pipeline()

	// 批量添加命令到管道
	result1 := pipe.Set("pipeline:key1", "value1")
	result2 := pipe.Set("pipeline:key2", "value2")
	result3 := pipe.Increment("pipeline:counter", 10)
	result4 := pipe.Get("pipeline:key1")

	// 执行所有命令
	err := pipe.Exec(ctx)
	if err != nil {
		log.Fatal("管道执行失败:", err)
	}

	// 检查结果
	fmt.Printf("Set result1 error: %v\n", result1.Err())
	fmt.Printf("Set result2 error: %v\n", result2.Err())

	counterVal, err := result3.Result()
	if err != nil {
		log.Printf("Counter increment error: %v\n", err)
	} else {
		fmt.Printf("Counter value: %d\n", counterVal)
	}

	getValue, err := result4.Result()
	if err != nil {
		log.Printf("Get error: %v\n", err)
	} else {
		fmt.Printf("Retrieved value: %s\n", getValue)
	}

	// 清理
	store.Del(ctx, "pipeline:key1", "pipeline:key2", "pipeline:counter")
}

func performanceExample(store kvstore.Store) {
	fmt.Println("\n=== 性能测试示例 ===")

	ctx := context.Background()

	// 批量写入测试
	start := time.Now()
	batchSize := 100

	pairs := make(map[string]string)
	for i := 0; i < batchSize; i++ {
		key := fmt.Sprintf("perf:test:%d", i)
		value := fmt.Sprintf("value_%d", i)
		pairs[key] = value
	}

	err := store.MSet(ctx, pairs)
	if err != nil {
		log.Fatal(err)
	}

	writeTime := time.Since(start)
	fmt.Printf("批量写入%d个键值对耗时: %v\n", batchSize, writeTime)

	// 批量读取测试
	start = time.Now()
	keys := make([]string, 0, batchSize)
	for i := 0; i < batchSize; i++ {
		keys = append(keys, fmt.Sprintf("perf:test:%d", i))
	}

	results, err := store.MGet(ctx, keys...)
	if err != nil {
		log.Fatal(err)
	}

	readTime := time.Since(start)
	fmt.Printf("批量读取%d个键值对耗时: %v\n", len(results), readTime)

	// 清理测试数据
	store.Del(ctx, keys...)
}

func statsExample(store kvstore.Store) {
	fmt.Println("\n=== 统计信息示例 ===")

	// 检查是否支持统计信息
	if statsProvider, ok := store.(kvstore.StatsProvider); ok {
		stats := statsProvider.GetStats()

		fmt.Printf("缓存命中: %d\n", stats.Hits)
		fmt.Printf("缓存未命中: %d\n", stats.Misses)
		fmt.Printf("写入次数: %d\n", stats.Sets)
		fmt.Printf("删除次数: %d\n", stats.Deletes)
		fmt.Printf("错误次数: %d\n", stats.Errors)
		fmt.Printf("连接数: %d\n", stats.Connections)
		fmt.Printf("统计重置时间: %v\n", stats.LastReset)

		// 计算命中率
		if total := stats.Hits + stats.Misses; total > 0 {
			hitRate := float64(stats.Hits) / float64(total) * 100
			fmt.Printf("命中率: %.2f%%\n", hitRate)
		}
	} else {
		fmt.Println("当前存储不支持统计信息")
	}
}
