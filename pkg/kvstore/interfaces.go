package kvstore

import (
	"context"
	"time"
)

// Store 定义了键值存储的核心接口
// 支持多种数据类型和高级功能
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

	// 管道操作 (Pipeline)
	Pipeline() Pipeline

	// 健康检查
	Ping(ctx context.Context) error
	Close() error
}

// Pipeline 定义了管道操作接口
// 用于批量执行命令，提高性能
type Pipeline interface {
	Get(key string) *StringResult
	Set(key, value string) *StatusResult
	SetWithTTL(key, value string, ttl time.Duration) *StatusResult
	Del(keys ...string) *IntResult
	Exists(keys ...string) *IntResult
	Increment(key string, delta int64) *IntResult
	Write(key string, obj interface{}, ttl ...time.Duration) *StatusResult
	Exec(ctx context.Context) error
	Discard()
}

// DistributedLock 定义了分布式锁接口
type DistributedLock interface {
	Lock(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Unlock(ctx context.Context, key string, token string) error
	Extend(ctx context.Context, key string, token string, ttl time.Duration) error
}

// GetterFunc 定义了数据获取函数类型
// 用于在缓存未命中时从数据源获取数据
type GetterFunc func(ctx context.Context) (interface{}, error)

// Serializer 定义了序列化接口
// 支持多种序列化方式（JSON, MessagePack, Protobuf等）
type Serializer interface {
	Marshal(obj interface{}) ([]byte, error)
	Unmarshal(data []byte, obj interface{}) error
	Name() string
}

// Result 接口定义了异步操作结果
type Result interface {
	Err() error
}

// StringResult 字符串结果
type StringResult struct {
	Val    string
	ErrVal error
}

func (r *StringResult) Result() (string, error) { return r.Val, r.ErrVal }
func (r *StringResult) Err() error              { return r.ErrVal }
func (r *StringResult) SetError(err error)      { r.ErrVal = err }
func (r *StringResult) SetValue(val string)     { r.Val = val }

// StatusResult 状态结果
type StatusResult struct {
	ErrVal error
}

func (r *StatusResult) Err() error         { return r.ErrVal }
func (r *StatusResult) SetError(err error) { r.ErrVal = err }

// IntResult 整数结果
type IntResult struct {
	Val    int64
	ErrVal error
}

func (r *IntResult) Result() (int64, error) { return r.Val, r.ErrVal }
func (r *IntResult) Err() error             { return r.ErrVal }
func (r *IntResult) SetError(err error)     { r.ErrVal = err }
func (r *IntResult) SetValue(val int64)     { r.Val = val }

// Config 定义了存储配置
type Config struct {
	// 存储类型 (redis, memory)
	Type string `mapstructure:"type" json:"type"`

	// Redis 配置
	Redis RedisConfig `mapstructure:"redis" json:"redis"`

	// 序列化配置
	Serializer SerializerConfig `mapstructure:"serializer" json:"serializer"`

	// 性能配置
	Performance PerformanceConfig `mapstructure:"performance" json:"performance"`

	// 监控配置
	Metrics MetricsConfig `mapstructure:"metrics" json:"metrics"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Addrs        []string      `mapstructure:"addrs" json:"addrs"`
	Password     string        `mapstructure:"password" json:"password"`
	DB           int           `mapstructure:"db" json:"db"`
	PoolSize     int           `mapstructure:"pool_size" json:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns" json:"min_idle_conns"`
	MaxRetries   int           `mapstructure:"max_retries" json:"max_retries"`
	DialTimeout  time.Duration `mapstructure:"dial_timeout" json:"dial_timeout"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout" json:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout" json:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout" json:"idle_timeout"`

	// 集群配置
	Cluster bool `mapstructure:"cluster" json:"cluster"`

	// Sentinel 配置
	Sentinel SentinelConfig `mapstructure:"sentinel" json:"sentinel"`
}

// SentinelConfig Sentinel 配置
type SentinelConfig struct {
	MasterName string   `mapstructure:"master_name" json:"master_name"`
	Addrs      []string `mapstructure:"addrs" json:"addrs"`
	Password   string   `mapstructure:"password" json:"password"`
}

// SerializerConfig 序列化配置
type SerializerConfig struct {
	Type string `mapstructure:"type" json:"type"` // json, msgpack, protobuf
}

// PerformanceConfig 性能配置
type PerformanceConfig struct {
	BatchSize         int           `mapstructure:"batch_size" json:"batch_size"`
	PipelineTimeout   time.Duration `mapstructure:"pipeline_timeout" json:"pipeline_timeout"`
	EnableCompression bool          `mapstructure:"enable_compression" json:"enable_compression"`
}

// MetricsConfig 监控配置
type MetricsConfig struct {
	Enabled   bool   `mapstructure:"enabled" json:"enabled"`
	Namespace string `mapstructure:"namespace" json:"namespace"`
}

// Stats 存储统计信息
type Stats struct {
	Hits        int64     `json:"hits"`
	Misses      int64     `json:"misses"`
	Sets        int64     `json:"sets"`
	Deletes     int64     `json:"deletes"`
	Errors      int64     `json:"errors"`
	Connections int64     `json:"connections"`
	LastReset   time.Time `json:"last_reset"`
}

// StatsProvider 统计信息提供者接口
type StatsProvider interface {
	GetStats() Stats
	ResetStats()
}
