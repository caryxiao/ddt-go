# KVStore - 强大的键值存储库

`pkg/kvstore` 是一个高性能、功能丰富的键值存储抽象库，为Go应用程序提供统一的接口来操作不同的后端存储系统。

## ✨ 主要特性

### 🎯 核心优势
- **统一接口**: 提供一致的API，无论底层使用Redis还是内存存储
- **类型安全**: 支持多种数据类型的自动转换（int, int64, float64, bool, []byte）
- **对象序列化**: 自动处理复杂对象的JSON序列化/反序列化
- **TTL支持**: 完整的生存时间控制，包括过期检查和延期功能
- **批量操作**: 高效的批量读写操作，减少网络往返
- **原子操作**: 支持递增/递减、比较交换、获取并删除等原子操作
- **管道模式**: 支持管道操作，显著提升性能
- **缓存模式**: 内置Cache-Aside模式，简化缓存逻辑
- **健壮性**: 完善的错误处理、连接管理和统计信息

### 🚀 高级功能
- **工厂模式**: 可扩展的存储后端注册机制
- **配置灵活**: 支持TOML、YAML等配置格式
- **性能监控**: 内置统计信息（命中率、响应时间等）
- **连接池**: Redis连接池管理和故障转移
- **集群支持**: 支持Redis Cluster和Sentinel模式
- **测试友好**: 内存存储实现，便于单元测试

## 📦 安装

```bash
go get github.com/caryxiao/ddt-go/pkg/kvstore
```

### 依赖包
```bash
# 核心依赖
go get github.com/pkg/errors
go get github.com/redis/go-redis/v9  # Redis后端

# 测试依赖
go get github.com/stretchr/testify
```

## 🏗️ 架构设计

### 目录结构
```
pkg/kvstore/
├── interfaces.go          # 核心接口定义
├── factory.go            # 工厂模式实现
├── errors.go             # 错误定义
├── utils.go              # 工具函数
├── init.go               # 初始化逻辑
├── memory/               # 内存存储实现
│   ├── store.go         # 内存存储核心
│   ├── pipeline.go      # 内存管道实现
│   └── factory.go       # 内存存储工厂
├── redis/                # Redis存储实现
│   ├── store.go         # Redis存储核心
│   ├── pipeline.go      # Redis管道实现
│   └── factory.go       # Redis存储工厂
├── serializers/          # 序列化器
│   ├── json.go          # JSON序列化器
│   └── factory.go       # 序列化器工厂
└── examples/             # 使用示例
    ├── basic_usage.go   # 基础使用示例
    └── redis_usage.go   # Redis高级示例
```

### 核心接口

```go
// Store 键值存储核心接口
type Store interface {
    // 基础操作
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key, value string) error
    SetWithTTL(ctx context.Context, key, value string, ttl time.Duration) error
    Del(ctx context.Context, keys ...string) (int64, error)
    Exists(ctx context.Context, keys ...string) (int64, error)
    TTL(ctx context.Context, key string) (time.Duration, error)
    Expire(ctx context.Context, key string, ttl time.Duration) error

    // 类型转换操作
    GetInt(ctx context.Context, key string) (int, error)
    SetInt(ctx context.Context, key string, value int, ttl ...time.Duration) error
    GetInt64(ctx context.Context, key string) (int64, error)
    SetInt64(ctx context.Context, key string, value int64, ttl ...time.Duration) error
    GetFloat64(ctx context.Context, key string) (float64, error)
    SetFloat64(ctx context.Context, key string, value float64, ttl ...time.Duration) error
    GetBool(ctx context.Context, key string) (bool, error)
    SetBool(ctx context.Context, key string, value bool, ttl ...time.Duration) error
    GetBytes(ctx context.Context, key string) ([]byte, error)
    SetBytes(ctx context.Context, key string, value []byte, ttl ...time.Duration) error

    // 对象序列化操作
    Read(ctx context.Context, key string, obj interface{}) (bool, error)
    Write(ctx context.Context, key string, obj interface{}, ttl ...time.Duration) error
    ReadOrGet(ctx context.Context, key string, obj interface{}, getter GetterFunc, ttl ...time.Duration) error

    // 原子操作
    GetAndDelete(ctx context.Context, key string) (string, error)
    CompareAndSwap(ctx context.Context, key, oldValue, newValue string, ttl ...time.Duration) (bool, error)
    Increment(ctx context.Context, key string, delta int64) (int64, error)
    Decrement(ctx context.Context, key string, delta int64) (int64, error)

    // 批量操作
    MGet(ctx context.Context, keys ...string) (map[string]string, error)
    MSet(ctx context.Context, pairs map[string]string, ttl ...time.Duration) error
    MSetWithTTL(ctx context.Context, pairs map[string]string, ttls map[string]time.Duration) error

    // 管道操作
    Pipeline() Pipeline

    // 健康检查
    Ping(ctx context.Context) error
    Close() error
}
```

## 🚀 快速开始

### 基础使用

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/caryxiao/ddt-go/pkg/kvstore"
    // 导入实现包
    _ "github.com/caryxiao/ddt-go/pkg/kvstore/memory"
    _ "github.com/caryxiao/ddt-go/pkg/kvstore/redis"
)

func main() {
    // 创建存储实例
    config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
    store, err := kvstore.NewStore(config)
    if err != nil {
        log.Fatal(err)
    }
    defer store.Close()

    ctx := context.Background()

    // 基础字符串操作
    err = store.Set(ctx, "greeting", "Hello, World!")
    if err != nil {
        log.Fatal(err)
    }

    value, err := store.Get(ctx, "greeting")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Value:", value)
}
```

### 类型转换操作

```go
// 整数操作
err = store.SetInt(ctx, "counter", 42)
counter, err := store.GetInt(ctx, "counter")

// 浮点数操作  
err = store.SetFloat64(ctx, "pi", 3.14159)
pi, err := store.GetFloat64(ctx, "pi")

// 布尔值操作
err = store.SetBool(ctx, "enabled", true)
enabled, err := store.GetBool(ctx, "enabled")
```

### 对象序列化

```go
type User struct {
    ID    int64  `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

user := &User{ID: 1, Name: "Alice", Email: "alice@example.com"}

// 写入对象
err = store.Write(ctx, "user:1", user)

// 读取对象
var retrievedUser User
exists, err := store.Read(ctx, "user:1", &retrievedUser)
```

### 缓存模式 (Cache-Aside)

```go
// ReadOrGet 实现了经典的缓存查询模式
var user User
err = store.ReadOrGet(ctx, "user:123", &user, func(ctx context.Context) (interface{}, error) {
    // 只有缓存未命中时才会执行这个函数
    return getUserFromDatabase(123) // 从数据库查询
}, 10*time.Minute) // 缓存10分钟
```

### 原子操作

```go
// 递增操作（用于计数器）
views, err := store.Increment(ctx, "page:views", 1)

// 比较并交换（用于分布式锁）
acquired, err := store.CompareAndSwap(ctx, "lock:resource", "", "locked", 30*time.Second)

// 获取并删除（原子操作）
value, err := store.GetAndDelete(ctx, "one_time_token")
```

### 批量操作

```go
// 批量设置
pairs := map[string]string{
    "key1": "value1",
    "key2": "value2", 
    "key3": "value3",
}
err = store.MSet(ctx, pairs)

// 批量获取
results, err := store.MGet(ctx, "key1", "key2", "key3")
```

### 管道操作

```go
// 创建管道
pipe := store.Pipeline()

// 添加命令到管道
result1 := pipe.Set("key1", "value1")
result2 := pipe.Get("key2")
result3 := pipe.Increment("counter", 1)

// 执行所有命令
err := pipe.Exec(ctx)

// 获取结果
val, err := result2.Result()
count, err := result3.Result()
```

## ⚙️ 配置

### 内存存储配置

```go
config := kvstore.Config{
    Type: kvstore.StoreTypeMemory,
    Serializer: kvstore.SerializerConfig{
        Type: "json",
    },
}
```

### Redis存储配置

```go
config := kvstore.Config{
    Type: kvstore.StoreTypeRedis,
    Redis: kvstore.RedisConfig{
        Addrs:        []string{"localhost:6379"},
        Password:     "your_password",
        DB:           0,
        PoolSize:     10,
        MinIdleConns: 3,
        MaxRetries:   3,
        DialTimeout:  5 * time.Second,
        ReadTimeout:  3 * time.Second,
        WriteTimeout: 3 * time.Second,
        
        // 集群模式
        Cluster: false,
        
        // Sentinel模式
        Sentinel: kvstore.SentinelConfig{
            MasterName: "mymaster",
            Addrs:      []string{"localhost:26379"},
        },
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
        Namespace: "myapp",
    },
}
```

### 使用配置文件 (TOML示例)

```toml
# kvstore.toml
type = "redis"

[redis]
addrs = ["localhost:6379"]
password = ""
db = 0
pool_size = 10
min_idle_conns = 3
max_retries = 3
dial_timeout = "5s"
read_timeout = "3s"
write_timeout = "3s"
cluster = false

[redis.sentinel]
master_name = ""
addrs = []

[serializer]
type = "json"

[performance]
batch_size = 100
pipeline_timeout = "5s"
enable_compression = false

[metrics]
enabled = true
namespace = "myapp"
```

## 📊 性能监控

### 获取统计信息

```go
if statsProvider, ok := store.(kvstore.StatsProvider); ok {
    stats := statsProvider.GetStats()
    
    fmt.Printf("缓存命中: %d\n", stats.Hits)
    fmt.Printf("缓存未命中: %d\n", stats.Misses)
    fmt.Printf("写入次数: %d\n", stats.Sets)
    fmt.Printf("删除次数: %d\n", stats.Deletes)
    fmt.Printf("错误次数: %d\n", stats.Errors)
    fmt.Printf("连接数: %d\n", stats.Connections)
    
    // 计算命中率
    if total := stats.Hits + stats.Misses; total > 0 {
        hitRate := float64(stats.Hits) / float64(total) * 100
        fmt.Printf("命中率: %.2f%%\n", hitRate)
    }
    
    // 重置统计信息
    statsProvider.ResetStats()
}
```

## 🧪 测试

### 运行测试

```bash
# 运行所有测试
go test ./pkg/kvstore -v

# 运行特定测试
go test ./pkg/kvstore -v -run TestStore

# 运行基准测试
go test ./pkg/kvstore -bench=.

# 运行带覆盖率的测试
go test ./pkg/kvstore -v -cover
```

### 测试环境

```go
// 测试中使用内存存储
func TestYourFunction(t *testing.T) {
    config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
    store, err := kvstore.NewStore(config)
    require.NoError(t, err)
    defer store.Close()
    
    // 你的测试代码
}
```

## 🔧 扩展

### 添加新的存储后端

1. 实现 `kvstore.Store` 接口：

```go
type MyStore struct {
    // 你的存储实现
}

func (s *MyStore) Get(ctx context.Context, key string) (string, error) {
    // 实现获取逻辑
}

// 实现其他接口方法...
```

2. 创建工厂：

```go
type MyFactory struct{}

func (f *MyFactory) CreateStore(config kvstore.Config) (kvstore.Store, error) {
    return NewMyStore(config)
}

func init() {
    kvstore.RegisterStoreFactory("mystore", &MyFactory{})
}
```

### 添加新的序列化器

```go
type MySerializer struct{}

func (s *MySerializer) Marshal(obj interface{}) ([]byte, error) {
    // 你的序列化逻辑
}

func (s *MySerializer) Unmarshal(data []byte, obj interface{}) error {
    // 你的反序列化逻辑
}

func (s *MySerializer) Name() string {
    return "myformat"
}

func init() {
    serializers.RegisterSerializer("myformat", func() kvstore.Serializer {
        return &MySerializer{}
    })
}
```

## 🆚 与其他库的对比

| 特性 | kvstore | go-redis | bigcache | groupcache |
|------|---------|----------|-----------|------------|
| 统一接口 | ✅ | ❌ | ❌ | ❌ |
| 多后端支持 | ✅ | ❌ | ❌ | ❌ |
| 类型转换 | ✅ | 部分 | ❌ | ❌ |
| 对象序列化 | ✅ | ❌ | ❌ | ❌ |
| 缓存模式 | ✅ | ❌ | ❌ | ✅ |
| 原子操作 | ✅ | ✅ | ❌ | ❌ |
| 管道支持 | ✅ | ✅ | ❌ | ❌ |
| TTL支持 | ✅ | ✅ | ✅ | ❌ |
| 测试友好 | ✅ | ❌ | ✅ | ❌ |

## 🎯 最佳实践

### 1. 选择合适的存储后端

- **开发/测试**: 使用内存存储，快速且无需外部依赖
- **生产环境**: 使用Redis，提供持久化和高可用性
- **高性能场景**: 考虑Redis Cluster

### 2. 合理设置TTL

```go
// 会话数据 - 短期存储
store.SetWithTTL(ctx, "session:"+userID, sessionData, 30*time.Minute)

// 缓存数据 - 中期存储  
store.Write(ctx, "cache:user:"+userID, userData, 2*time.Hour)

// 配置数据 - 长期存储
store.Set(ctx, "config:"+key, value) // 永久存储
```

### 3. 错误处理

```go
value, err := store.Get(ctx, key)
if err != nil {
    if errors.Is(err, kvstore.ErrKeyNotFound) {
        // 处理键不存在的情况
        return handleKeyNotFound()
    }
    // 处理其他错误
    return fmt.Errorf("failed to get key %s: %w", key, err)
}
```

### 4. 使用批量操作

```go
// 好的做法 - 批量操作
pairs := make(map[string]string)
for i, item := range items {
    pairs[fmt.Sprintf("item:%d", i)] = item.Value
}
err := store.MSet(ctx, pairs)

// 避免 - 逐个操作
for i, item := range items {
    err := store.Set(ctx, fmt.Sprintf("item:%d", i), item.Value)
    // 这会产生多次网络往返
}
```

### 5. 使用缓存模式

```go
// 推荐的缓存使用模式
func GetUser(ctx context.Context, userID int64) (*User, error) {
    var user User
    key := fmt.Sprintf("user:%d", userID)
    
    err := store.ReadOrGet(ctx, key, &user, func(ctx context.Context) (interface{}, error) {
        // 只有缓存未命中时才查询数据库
        return db.GetUser(ctx, userID)
    }, 10*time.Minute)
    
    return &user, err
}
```

## 🐛 常见问题

### Q: 如何处理Redis连接失败？

A: 库会自动重试连接，你可以通过配置设置重试次数：

```go
config.Redis.MaxRetries = 3
config.Redis.DialTimeout = 5 * time.Second
```

### Q: 内存存储是否线程安全？

A: 是的，内存存储使用读写锁保证线程安全。

### Q: 如何监控缓存性能？

A: 使用统计信息接口：

```go
if stats, ok := store.(kvstore.StatsProvider); ok {
    info := stats.GetStats()
    // 监控命中率、错误率等
}
```

### Q: 如何处理大对象的序列化？

A: 对于大对象，考虑：
1. 使用压缩
2. 分片存储
3. 异步处理

```go
// 启用压缩
config.Performance.EnableCompression = true
```

## 📝 变更日志

### v1.0.0
- ✨ 初始版本发布
- ✅ 支持内存和Redis存储后端
- ✅ 完整的接口实现
- ✅ 批量操作和管道支持
- ✅ 完善的测试覆盖

## 🤝 贡献

欢迎提交Issue和Pull Request！

### 开发指南

1. Fork项目
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)  
5. 开启Pull Request

### 代码规范

- 遵循Go语言最佳实践
- 添加充分的测试
- 更新相关文档
- 添加必要的注释

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙏 致谢

感谢以下开源项目的灵感和支持：

- [go-redis](https://github.com/redis/go-redis) - Redis客户端
- [bigcache](https://github.com/allegro/bigcache) - 高性能缓存
- [groupcache](https://github.com/golang/groupcache) - 分布式缓存

---

**让键值存储变得简单而强大！** 🚀
