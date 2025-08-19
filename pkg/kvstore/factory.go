package kvstore

import (
	"fmt"
	"strings"
	"time"

	"github.com/pkg/errors"
)

// StoreType 存储类型常量
const (
	StoreTypeMemory = "memory"
	StoreTypeRedis  = "redis"
)

// StoreFactory 存储工厂接口
type StoreFactory interface {
	CreateStore(config Config) (Store, error)
}

// factory registry
var factories = make(map[string]StoreFactory)

// RegisterStoreFactory 注册存储工厂
func RegisterStoreFactory(storeType string, factory StoreFactory) {
	factories[strings.ToLower(storeType)] = factory
}

// NewStore 创建新的存储实例
func NewStore(config Config) (Store, error) {
	if err := validateConfig(config); err != nil {
		return nil, errors.Wrap(err, "invalid configuration")
	}

	storeType := strings.ToLower(config.Type)

	factory, exists := factories[storeType]
	if !exists {
		return nil, fmt.Errorf("unsupported store type: %s", config.Type)
	}

	return factory.CreateStore(config)
}

// validateConfig 验证配置
func validateConfig(config Config) error {
	if config.Type == "" {
		return errors.New("store type cannot be empty")
	}

	storeType := strings.ToLower(config.Type)

	switch storeType {
	case StoreTypeRedis:
		if len(config.Redis.Addrs) == 0 {
			return errors.New("redis addresses cannot be empty")
		}

		// 验证 Redis 集群配置
		if config.Redis.Cluster && len(config.Redis.Addrs) < 3 {
			return errors.New("redis cluster requires at least 3 addresses")
		}

		// 验证 Sentinel 配置
		if config.Redis.Sentinel.MasterName != "" {
			if len(config.Redis.Sentinel.Addrs) == 0 {
				return errors.New("sentinel addresses cannot be empty when master name is specified")
			}
		}

	case StoreTypeMemory:
		// 内存存储不需要额外验证

	default:
		return fmt.Errorf("unsupported store type: %s", config.Type)
	}

	// 验证序列化器配置
	if config.Serializer.Type != "" {
		supportedSerializers := getSupportedSerializers()
		serializerType := strings.ToLower(config.Serializer.Type)

		found := false
		for _, supported := range supportedSerializers {
			if supported == serializerType {
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf("unsupported serializer type: %s", config.Serializer.Type)
		}
	}

	return nil
}

// getSupportedSerializers 获取支持的序列化器列表
func getSupportedSerializers() []string {
	return []string{"json"} // 目前只支持 JSON，后续可以扩展
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig(storeType string) Config {
	config := Config{
		Type: storeType,
		Serializer: SerializerConfig{
			Type: "json",
		},
		Performance: PerformanceConfig{
			BatchSize:         100,
			PipelineTimeout:   time.Second * 5,
			EnableCompression: false,
		},
		Metrics: MetricsConfig{
			Enabled:   false,
			Namespace: "kvstore",
		},
	}

	switch strings.ToLower(storeType) {
	case StoreTypeRedis:
		config.Redis = RedisConfig{
			Addrs:        []string{"localhost:6379"},
			Password:     "",
			DB:           0,
			PoolSize:     10,
			MinIdleConns: 3,
			MaxRetries:   3,
			DialTimeout:  time.Second * 5,
			ReadTimeout:  time.Second * 3,
			WriteTimeout: time.Second * 3,
			IdleTimeout:  time.Minute * 5,
			Cluster:      false,
		}
	case StoreTypeMemory:
		// 内存存储使用默认配置
	}

	return config
}

// MustNewStore 创建新的存储实例，失败时panic
func MustNewStore(config Config) Store {
	store, err := NewStore(config)
	if err != nil {
		panic(fmt.Sprintf("failed to create store: %v", err))
	}
	return store
}
