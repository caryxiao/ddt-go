package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
	// 导入实现包以触发工厂注册
	_ "github.com/caryxiao/ddt-go/pkg/kvstore/memory"
	_ "github.com/caryxiao/ddt-go/pkg/kvstore/redis"
)

// User 用户结构体
type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func main() {
	// 基础使用示例
	basicUsageExample()

	// 类型转换示例
	typeConversionExample()

	// 对象序列化示例
	objectSerializationExample()

	// TTL示例
	ttlExample()

	// 批量操作示例
	batchOperationsExample()

	// 原子操作示例
	atomicOperationsExample()

	// 缓存模式示例
	cachePatternExample()
}

func basicUsageExample() {
	fmt.Println("=== 基础使用示例 ===")

	// 创建内存存储（用于示例，生产环境建议使用Redis）
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 设置和获取字符串
	err = store.Set(ctx, "greeting", "Hello, World!")
	if err != nil {
		log.Fatal(err)
	}

	value, err := store.Get(ctx, "greeting")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("获取到的值: %s\n", value)

	// 检查键是否存在
	count, err := store.Exists(ctx, "greeting")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("键存在数量: %d\n", count)

	// 删除键
	deleted, err := store.Del(ctx, "greeting")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("删除的键数量: %d\n", deleted)

	fmt.Println()
}

func typeConversionExample() {
	fmt.Println("=== 类型转换示例 ===")

	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 整数操作
	err = store.SetInt(ctx, "counter", 42)
	if err != nil {
		log.Fatal(err)
	}

	counter, err := store.GetInt(ctx, "counter")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("计数器值: %d\n", counter)

	// 浮点数操作
	err = store.SetFloat64(ctx, "pi", 3.14159)
	if err != nil {
		log.Fatal(err)
	}

	pi, err := store.GetFloat64(ctx, "pi")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("π值: %.5f\n", pi)

	// 布尔值操作
	err = store.SetBool(ctx, "is_enabled", true)
	if err != nil {
		log.Fatal(err)
	}

	enabled, err := store.GetBool(ctx, "is_enabled")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("启用状态: %t\n", enabled)

	fmt.Println()
}

func objectSerializationExample() {
	fmt.Println("=== 对象序列化示例 ===")

	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 创建用户对象
	user := &User{
		ID:    1,
		Name:  "Alice",
		Email: "alice@example.com",
		Age:   25,
	}

	// 写入对象
	err = store.Write(ctx, "user:1", user)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("已保存用户: %+v\n", user)

	// 读取对象
	var retrievedUser User
	exists, err := store.Read(ctx, "user:1", &retrievedUser)
	if err != nil {
		log.Fatal(err)
	}

	if exists {
		fmt.Printf("读取到的用户: %+v\n", retrievedUser)
	} else {
		fmt.Println("用户不存在")
	}

	fmt.Println()
}

func ttlExample() {
	fmt.Println("=== TTL示例 ===")

	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 设置带TTL的键
	err = store.SetWithTTL(ctx, "temp_key", "temporary value", 2*time.Second)
	if err != nil {
		log.Fatal(err)
	}

	// 立即检查
	value, err := store.Get(ctx, "temp_key")
	if err != nil {
		log.Printf("无法获取键: %v\n", err)
	} else {
		fmt.Printf("立即获取: %s\n", value)
	}

	// 检查TTL
	ttl, err := store.TTL(ctx, "temp_key")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("剩余TTL: %v\n", ttl)

	// 等待过期
	fmt.Println("等待键过期...")
	time.Sleep(3 * time.Second)

	// 再次尝试获取
	_, err = store.Get(ctx, "temp_key")
	if err != nil {
		fmt.Printf("键已过期: %v\n", err)
	}

	fmt.Println()
}

func batchOperationsExample() {
	fmt.Println("=== 批量操作示例 ===")

	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 批量设置
	pairs := map[string]string{
		"key1": "value1",
		"key2": "value2",
		"key3": "value3",
	}

	err = store.MSet(ctx, pairs)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("已批量设置键值对")

	// 批量获取
	keys := []string{"key1", "key2", "key3", "key4"} // key4不存在
	results, err := store.MGet(ctx, keys...)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("批量获取结果:")
	for key, value := range results {
		fmt.Printf("  %s: %s\n", key, value)
	}

	fmt.Println()
}

func atomicOperationsExample() {
	fmt.Println("=== 原子操作示例 ===")

	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 递增操作
	result, err := store.Increment(ctx, "counter", 5)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("递增后值: %d\n", result)

	result, err = store.Increment(ctx, "counter", 3)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("再次递增后值: %d\n", result)

	// 比较并交换
	err = store.Set(ctx, "status", "inactive")
	if err != nil {
		log.Fatal(err)
	}

	success, err := store.CompareAndSwap(ctx, "status", "inactive", "active")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("CAS操作成功: %t\n", success)

	current, err := store.Get(ctx, "status")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("当前状态: %s\n", current)

	// 获取并删除
	value, err := store.GetAndDelete(ctx, "status")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("获取并删除的值: %s\n", value)

	fmt.Println()
}

func cachePatternExample() {
	fmt.Println("=== 缓存模式示例 ===")

	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()

	// 模拟数据库查询计数
	dbQueryCount := 0

	// 定义获取函数（模拟从数据库获取数据）
	getUserFromDB := func(ctx context.Context) (interface{}, error) {
		dbQueryCount++
		fmt.Printf("从数据库查询用户 (第%d次查询)\n", dbQueryCount)

		// 模拟数据库延迟
		time.Sleep(100 * time.Millisecond)

		return &User{
			ID:    2,
			Name:  "Bob",
			Email: "bob@example.com",
			Age:   30,
		}, nil
	}

	// 第一次调用 - 从数据库获取
	var user1 User
	err = store.ReadOrGet(ctx, "user:2", &user1, getUserFromDB, 5*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("第一次获取用户: %+v\n", user1)

	// 第二次调用 - 从缓存获取
	var user2 User
	err = store.ReadOrGet(ctx, "user:2", &user2, getUserFromDB, 5*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("第二次获取用户: %+v\n", user2)

	fmt.Printf("总数据库查询次数: %d\n", dbQueryCount)

	fmt.Println()
}
