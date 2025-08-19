package kvstore

import "errors"

// 预定义错误
var (
	// ErrKeyNotFound 键不存在错误
	ErrKeyNotFound = errors.New("key not found")

	// ErrInvalidKey 无效键错误
	ErrInvalidKey = errors.New("invalid key")

	// ErrInvalidValue 无效值错误
	ErrInvalidValue = errors.New("invalid value")

	// ErrKeyExpired 键已过期错误
	ErrKeyExpired = errors.New("key expired")

	// ErrStoreClosed 存储已关闭错误
	ErrStoreClosed = errors.New("store is closed")

	// ErrUnsupportedOperation 不支持的操作错误
	ErrUnsupportedOperation = errors.New("unsupported operation")

	// ErrInvalidConfig 无效配置错误
	ErrInvalidConfig = errors.New("invalid configuration")

	// ErrConnectionFailed 连接失败错误
	ErrConnectionFailed = errors.New("connection failed")

	// ErrTimeout 超时错误
	ErrTimeout = errors.New("operation timeout")

	// ErrLockFailed 获取锁失败错误
	ErrLockFailed = errors.New("failed to acquire lock")

	// ErrLockNotHeld 未持有锁错误
	ErrLockNotHeld = errors.New("lock not held")

	// ErrSerializationFailed 序列化失败错误
	ErrSerializationFailed = errors.New("serialization failed")

	// ErrDeserializationFailed 反序列化失败错误
	ErrDeserializationFailed = errors.New("deserialization failed")

	// ErrTypeMismatch 类型不匹配错误
	ErrTypeMismatch = errors.New("type mismatch")

	// ErrInvalidTTL 无效TTL错误
	ErrInvalidTTL = errors.New("invalid TTL")

	// ErrPipelineEmpty 管道为空错误
	ErrPipelineEmpty = errors.New("pipeline is empty")

	// ErrPipelineDiscarded 管道已丢弃错误
	ErrPipelineDiscarded = errors.New("pipeline has been discarded")
)
