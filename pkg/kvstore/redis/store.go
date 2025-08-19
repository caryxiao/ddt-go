package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	goredis "github.com/redis/go-redis/v9"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
	"github.com/caryxiao/ddt-go/pkg/kvstore/serializers"
)

// RedisStore Redis 存储实现
type RedisStore struct {
	client     goredis.UniversalClient
	serializer kvstore.Serializer
	config     kvstore.Config
	stats      kvstore.Stats
}

// NewRedisStore 创建新的 Redis 存储
func NewRedisStore(config kvstore.Config) (*RedisStore, error) {
	// 创建 Redis 客户端
	client, err := createRedisClient(config.Redis)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create redis client")
	}

	// 创建序列化器
	serializerType := config.Serializer.Type
	if serializerType == "" {
		serializerType = "json"
	}

	serializer, err := serializers.CreateSerializer(serializerType)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create serializer")
	}

	store := &RedisStore{
		client:     client,
		serializer: serializer,
		config:     config,
		stats:      kvstore.Stats{LastReset: time.Now()},
	}

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, errors.Wrap(err, "failed to ping redis")
	}

	return store, nil
}

// createRedisClient 创建 Redis 客户端
func createRedisClient(config kvstore.RedisConfig) (goredis.UniversalClient, error) {
	if len(config.Addrs) == 0 {
		return nil, errors.New("redis addresses cannot be empty")
	}

	opts := &goredis.UniversalOptions{
		Addrs:        config.Addrs,
		Password:     config.Password,
		DB:           config.DB,
		PoolSize:     config.PoolSize,
		MinIdleConns: config.MinIdleConns,
		MaxRetries:   config.MaxRetries,
		DialTimeout:  config.DialTimeout,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
	}

	// 设置默认值
	if opts.PoolSize <= 0 {
		opts.PoolSize = 10
	}
	if opts.MaxRetries <= 0 {
		opts.MaxRetries = 3
	}
	if opts.DialTimeout <= 0 {
		opts.DialTimeout = 5 * time.Second
	}
	if opts.ReadTimeout <= 0 {
		opts.ReadTimeout = 3 * time.Second
	}
	if opts.WriteTimeout <= 0 {
		opts.WriteTimeout = 3 * time.Second
	}
	// 注意：新版本go-redis可能不支持IdleTimeout字段
	// 这里移除了相关设置

	// 处理集群模式
	if config.Cluster {
		return goredis.NewClusterClient(&goredis.ClusterOptions{
			Addrs:        opts.Addrs,
			Password:     opts.Password,
			PoolSize:     opts.PoolSize,
			MinIdleConns: opts.MinIdleConns,
			MaxRetries:   opts.MaxRetries,
			DialTimeout:  opts.DialTimeout,
			ReadTimeout:  opts.ReadTimeout,
			WriteTimeout: opts.WriteTimeout,
		}), nil
	}

	// 处理 Sentinel 模式
	if config.Sentinel.MasterName != "" {
		return goredis.NewFailoverClient(&goredis.FailoverOptions{
			MasterName:       config.Sentinel.MasterName,
			SentinelAddrs:    config.Sentinel.Addrs,
			Password:         opts.Password,
			SentinelPassword: config.Sentinel.Password,
			DB:               opts.DB,
			PoolSize:         opts.PoolSize,
			MinIdleConns:     opts.MinIdleConns,
			MaxRetries:       opts.MaxRetries,
			DialTimeout:      opts.DialTimeout,
			ReadTimeout:      opts.ReadTimeout,
			WriteTimeout:     opts.WriteTimeout,
		}), nil
	}

	// 单机模式
	return goredis.NewClient(&goredis.Options{
		Addr:         opts.Addrs[0],
		Password:     opts.Password,
		DB:           opts.DB,
		PoolSize:     opts.PoolSize,
		MinIdleConns: opts.MinIdleConns,
		MaxRetries:   opts.MaxRetries,
		DialTimeout:  opts.DialTimeout,
		ReadTimeout:  opts.ReadTimeout,
		WriteTimeout: opts.WriteTimeout,
	}), nil
}

// Get 获取字符串值
func (r *RedisStore) Get(ctx context.Context, key string) (string, error) {
	result := r.client.Get(ctx, key)
	if err := result.Err(); err != nil {
		if errors.Is(err, goredis.Nil) {
			r.stats.Misses++
			return "", kvstore.ErrKeyNotFound
		}
		r.stats.Errors++
		return "", errors.Wrap(err, "redis get failed")
	}

	r.stats.Hits++
	return result.Val(), nil
}

// Set 设置字符串值
func (r *RedisStore) Set(ctx context.Context, key, value string) error {
	if err := r.client.Set(ctx, key, value, 0).Err(); err != nil {
		r.stats.Errors++
		return errors.Wrap(err, "redis set failed")
	}

	r.stats.Sets++
	return nil
}

// SetWithTTL 设置字符串值并指定TTL
func (r *RedisStore) SetWithTTL(ctx context.Context, key, value string, ttl time.Duration) error {
	if err := r.client.Set(ctx, key, value, ttl).Err(); err != nil {
		r.stats.Errors++
		return errors.Wrap(err, "redis setex failed")
	}

	r.stats.Sets++
	return nil
}

// Del 删除键
func (r *RedisStore) Del(ctx context.Context, keys ...string) (int64, error) {
	result := r.client.Del(ctx, keys...)
	if err := result.Err(); err != nil {
		r.stats.Errors++
		return 0, errors.Wrap(err, "redis del failed")
	}

	deleted := result.Val()
	r.stats.Deletes += deleted
	return deleted, nil
}

// Exists 检查键是否存在
func (r *RedisStore) Exists(ctx context.Context, keys ...string) (int64, error) {
	result := r.client.Exists(ctx, keys...)
	if err := result.Err(); err != nil {
		r.stats.Errors++
		return 0, errors.Wrap(err, "redis exists failed")
	}

	return result.Val(), nil
}

// TTL 获取键的剩余生存时间
func (r *RedisStore) TTL(ctx context.Context, key string) (time.Duration, error) {
	result := r.client.TTL(ctx, key)
	if err := result.Err(); err != nil {
		r.stats.Errors++
		return 0, errors.Wrap(err, "redis ttl failed")
	}

	return result.Val(), nil
}

// Expire 设置键的过期时间
func (r *RedisStore) Expire(ctx context.Context, key string, ttl time.Duration) error {
	if err := r.client.Expire(ctx, key, ttl).Err(); err != nil {
		r.stats.Errors++
		return errors.Wrap(err, "redis expire failed")
	}

	return nil
}

// GetInt 获取整数值
func (r *RedisStore) GetInt(ctx context.Context, key string) (int, error) {
	value, err := r.Get(ctx, key)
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
func (r *RedisStore) SetInt(ctx context.Context, key string, value int, ttl ...time.Duration) error {
	return r.SetWithTTL(ctx, key, kvstore.ConvertToString(value), kvstore.ParseTTL(ttl...))
}

// GetInt64 获取64位整数值
func (r *RedisStore) GetInt64(ctx context.Context, key string) (int64, error) {
	value, err := r.Get(ctx, key)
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
func (r *RedisStore) SetInt64(ctx context.Context, key string, value int64, ttl ...time.Duration) error {
	return r.SetWithTTL(ctx, key, kvstore.ConvertToString(value), kvstore.ParseTTL(ttl...))
}

// GetFloat64 获取浮点数值
func (r *RedisStore) GetFloat64(ctx context.Context, key string) (float64, error) {
	value, err := r.Get(ctx, key)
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
func (r *RedisStore) SetFloat64(ctx context.Context, key string, value float64, ttl ...time.Duration) error {
	return r.SetWithTTL(ctx, key, kvstore.ConvertToString(value), kvstore.ParseTTL(ttl...))
}

// GetBool 获取布尔值
func (r *RedisStore) GetBool(ctx context.Context, key string) (bool, error) {
	value, err := r.Get(ctx, key)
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
func (r *RedisStore) SetBool(ctx context.Context, key string, value bool, ttl ...time.Duration) error {
	return r.SetWithTTL(ctx, key, kvstore.ConvertToString(value), kvstore.ParseTTL(ttl...))
}

// GetBytes 获取字节数组
func (r *RedisStore) GetBytes(ctx context.Context, key string) ([]byte, error) {
	value, err := r.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	return []byte(value), nil
}

// SetBytes 设置字节数组
func (r *RedisStore) SetBytes(ctx context.Context, key string, value []byte, ttl ...time.Duration) error {
	return r.SetWithTTL(ctx, key, string(value), kvstore.ParseTTL(ttl...))
}

// Read 读取对象
func (r *RedisStore) Read(ctx context.Context, key string, obj interface{}) (bool, error) {
	if err := kvstore.ValidateObject(obj); err != nil {
		return false, err
	}

	data, err := r.GetBytes(ctx, key)
	if err != nil {
		if errors.Is(err, kvstore.ErrKeyNotFound) {
			return false, nil
		}
		return false, err
	}

	if len(data) == 0 {
		return false, nil
	}

	if err := r.serializer.Unmarshal(data, obj); err != nil {
		return false, errors.Wrap(err, "failed to unmarshal object")
	}

	return true, nil
}

// Write 写入对象
func (r *RedisStore) Write(ctx context.Context, key string, obj interface{}, ttl ...time.Duration) error {
	if obj == nil {
		return errors.New("cannot write nil object")
	}

	data, err := r.serializer.Marshal(obj)
	if err != nil {
		return errors.Wrap(err, "failed to marshal object")
	}

	return r.SetBytes(ctx, key, data, ttl...)
}

// ReadOrGet 读取或获取对象（缓存模式）
func (r *RedisStore) ReadOrGet(ctx context.Context, key string, obj interface{}, getter kvstore.GetterFunc, ttl ...time.Duration) error {
	if err := kvstore.ValidateObject(obj); err != nil {
		return err
	}

	// 尝试从缓存读取
	exists, err := r.Read(ctx, key, obj)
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

	// 类型检查和赋值
	if err := r.assignValue(data, obj); err != nil {
		return errors.Wrap(err, "failed to assign data to target object")
	}

	// 写入缓存
	if err := r.Write(ctx, key, data, ttl...); err != nil {
		// 写入缓存失败不应该影响正常的数据返回
		// 这里可以记录日志
	}

	return nil
}

// GetAndDelete 获取并删除（使用 Lua 脚本保证原子性）
func (r *RedisStore) GetAndDelete(ctx context.Context, key string) (string, error) {
	script := `
		local value = redis.call('GET', KEYS[1])
		if value then
			redis.call('DEL', KEYS[1])
		end
		return value
	`

	result := r.client.Eval(ctx, script, []string{key})
	if err := result.Err(); err != nil {
		r.stats.Errors++
		return "", errors.Wrap(err, "redis eval failed")
	}

	value := result.Val()
	if value == nil {
		return "", kvstore.ErrKeyNotFound
	}

	r.stats.Deletes++
	return fmt.Sprintf("%v", value), nil
}

// CompareAndSwap 比较并交换（使用 Lua 脚本保证原子性）
func (r *RedisStore) CompareAndSwap(ctx context.Context, key, oldValue, newValue string, ttl ...time.Duration) (bool, error) {
	var script string
	var args []interface{}

	parsedTTL := kvstore.ParseTTL(ttl...)

	if parsedTTL > 0 {
		script = `
			local current = redis.call('GET', KEYS[1])
			if current == ARGV[1] then
				redis.call('SETEX', KEYS[1], ARGV[3], ARGV[2])
				return 1
			end
			return 0
		`
		args = []interface{}{oldValue, newValue, int(parsedTTL.Seconds())}
	} else {
		script = `
			local current = redis.call('GET', KEYS[1])
			if current == ARGV[1] then
				redis.call('SET', KEYS[1], ARGV[2])
				return 1
			end
			return 0
		`
		args = []interface{}{oldValue, newValue}
	}

	result := r.client.Eval(ctx, script, []string{key}, args...)
	if err := result.Err(); err != nil {
		r.stats.Errors++
		return false, errors.Wrap(err, "redis eval failed")
	}

	success := result.Val().(int64) == 1
	if success {
		r.stats.Sets++
	}

	return success, nil
}

// Increment 递增
func (r *RedisStore) Increment(ctx context.Context, key string, delta int64) (int64, error) {
	result := r.client.IncrBy(ctx, key, delta)
	if err := result.Err(); err != nil {
		r.stats.Errors++
		return 0, errors.Wrap(err, "redis incrby failed")
	}

	r.stats.Sets++
	return result.Val(), nil
}

// Decrement 递减
func (r *RedisStore) Decrement(ctx context.Context, key string, delta int64) (int64, error) {
	return r.Increment(ctx, key, -delta)
}

// MGet 批量获取
func (r *RedisStore) MGet(ctx context.Context, keys ...string) (map[string]string, error) {
	result := r.client.MGet(ctx, keys...)
	if err := result.Err(); err != nil {
		r.stats.Errors++
		return nil, errors.Wrap(err, "redis mget failed")
	}

	values := result.Val()
	resultMap := make(map[string]string)

	for i, key := range keys {
		if i < len(values) && values[i] != nil {
			resultMap[key] = fmt.Sprintf("%v", values[i])
			r.stats.Hits++
		} else {
			r.stats.Misses++
		}
	}

	return resultMap, nil
}

// MSet 批量设置
func (r *RedisStore) MSet(ctx context.Context, pairs map[string]string, ttl ...time.Duration) error {
	parsedTTL := kvstore.ParseTTL(ttl...)

	if parsedTTL > 0 {
		// 使用管道批量设置TTL
		pipe := r.client.Pipeline()
		for key, value := range pairs {
			pipe.Set(ctx, key, value, parsedTTL)
		}

		_, err := pipe.Exec(ctx)
		if err != nil {
			r.stats.Errors++
			return errors.Wrap(err, "redis pipeline exec failed")
		}
	} else {
		// 使用 MSET
		args := make([]interface{}, 0, len(pairs)*2)
		for key, value := range pairs {
			args = append(args, key, value)
		}

		if err := r.client.MSet(ctx, args...).Err(); err != nil {
			r.stats.Errors++
			return errors.Wrap(err, "redis mset failed")
		}
	}

	r.stats.Sets += int64(len(pairs))
	return nil
}

// MSetWithTTL 批量设置（每个键不同的TTL）
func (r *RedisStore) MSetWithTTL(ctx context.Context, pairs map[string]string, ttls map[string]time.Duration) error {
	pipe := r.client.Pipeline()

	for key, value := range pairs {
		if ttl, exists := ttls[key]; exists && ttl > 0 {
			pipe.Set(ctx, key, value, ttl)
		} else {
			pipe.Set(ctx, key, value, 0)
		}
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		r.stats.Errors++
		return errors.Wrap(err, "redis pipeline exec failed")
	}

	r.stats.Sets += int64(len(pairs))
	return nil
}

// Pipeline 创建管道
func (r *RedisStore) Pipeline() kvstore.Pipeline {
	return NewRedisPipeline(r.client, r.serializer)
}

// Ping 健康检查
func (r *RedisStore) Ping(ctx context.Context) error {
	if err := r.client.Ping(ctx).Err(); err != nil {
		return errors.Wrap(err, "redis ping failed")
	}
	return nil
}

// Close 关闭存储
func (r *RedisStore) Close() error {
	return r.client.Close()
}

// GetStats 获取统计信息
func (r *RedisStore) GetStats() kvstore.Stats {
	stats := r.stats

	// 尝试获取连接池统计信息
	if poolStats := r.client.PoolStats(); poolStats != nil {
		stats.Connections = int64(poolStats.TotalConns)
	}

	return stats
}

// ResetStats 重置统计信息
func (r *RedisStore) ResetStats() {
	r.stats = kvstore.Stats{LastReset: time.Now()}
}

// assignValue 赋值函数
func (r *RedisStore) assignValue(src, dst interface{}) error {
	// 这里可以使用反射来实现更复杂的赋值逻辑
	// 为了简单起见，我们使用序列化/反序列化的方式
	data, err := r.serializer.Marshal(src)
	if err != nil {
		return err
	}

	return r.serializer.Unmarshal(data, dst)
}
