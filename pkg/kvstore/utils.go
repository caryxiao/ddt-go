package kvstore

import (
	"fmt"
	"reflect"
	"strconv"
	"time"

	"github.com/pkg/errors"
)

// ValidateObject 验证对象是否可以被序列化
func ValidateObject(obj interface{}) error {
	if obj == nil {
		return errors.New("object cannot be nil")
	}

	// 检查是否为指针类型
	rv := reflect.ValueOf(obj)
	if rv.Kind() != reflect.Ptr {
		return errors.New("object must be a pointer")
	}

	// 检查指针是否为 nil
	if rv.IsNil() {
		return errors.New("object pointer cannot be nil")
	}

	return nil
}

// ConvertToString 将各种类型转换为字符串
func ConvertToString(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case []byte:
		return string(v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// ConvertFromString 从字符串转换为指定类型
func ConvertFromString(value string, target interface{}) error {
	switch t := target.(type) {
	case *string:
		*t = value
	case *int:
		v, err := strconv.Atoi(value)
		if err != nil {
			return errors.Wrap(err, "failed to convert string to int")
		}
		*t = v
	case *int64:
		v, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return errors.Wrap(err, "failed to convert string to int64")
		}
		*t = v
	case *float64:
		v, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return errors.Wrap(err, "failed to convert string to float64")
		}
		*t = v
	case *bool:
		v, err := strconv.ParseBool(value)
		if err != nil {
			return errors.Wrap(err, "failed to convert string to bool")
		}
		*t = v
	case *[]byte:
		*t = []byte(value)
	default:
		return errors.New("unsupported target type")
	}
	return nil
}

// ParseTTL 解析TTL，支持默认值
func ParseTTL(ttl ...time.Duration) time.Duration {
	if len(ttl) > 0 {
		return ttl[0]
	}
	return 0 // 0 表示永不过期
}

// GenerateKey 生成标准化的key
func GenerateKey(namespace, key string) string {
	if namespace == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", namespace, key)
}

// IsKeyExpired 检查key是否过期
func IsKeyExpired(ttl time.Duration) bool {
	return ttl > 0 && ttl < time.Second
}

// BatchKeys 批量处理keys，支持分页
func BatchKeys(keys []string, batchSize int, processor func(batch []string) error) error {
	if batchSize <= 0 {
		batchSize = 100 // 默认批量大小
	}

	for i := 0; i < len(keys); i += batchSize {
		end := i + batchSize
		if end > len(keys) {
			end = len(keys)
		}

		batch := keys[i:end]
		if err := processor(batch); err != nil {
			return errors.Wrapf(err, "failed to process batch starting at index %d", i)
		}
	}

	return nil
}

// RetryOperation 重试操作
func RetryOperation(maxRetries int, delay time.Duration, operation func() error) error {
	var lastErr error

	for i := 0; i <= maxRetries; i++ {
		if err := operation(); err == nil {
			return nil
		} else {
			lastErr = err
			if i < maxRetries {
				time.Sleep(delay)
				delay *= 2 // 指数退避
			}
		}
	}

	return errors.Wrapf(lastErr, "operation failed after %d retries", maxRetries)
}

// TypeChecker 类型检查器
type TypeChecker struct{}

// NewTypeChecker 创建类型检查器
func NewTypeChecker() *TypeChecker {
	return &TypeChecker{}
}

// IsPointer 检查是否为指针类型
func (tc *TypeChecker) IsPointer(obj interface{}) bool {
	return reflect.ValueOf(obj).Kind() == reflect.Ptr
}

// IsNilPointer 检查是否为空指针
func (tc *TypeChecker) IsNilPointer(obj interface{}) bool {
	rv := reflect.ValueOf(obj)
	return rv.Kind() == reflect.Ptr && rv.IsNil()
}

// GetElementType 获取指针指向的元素类型
func (tc *TypeChecker) GetElementType(obj interface{}) reflect.Type {
	rv := reflect.ValueOf(obj)
	if rv.Kind() == reflect.Ptr {
		return rv.Type().Elem()
	}
	return rv.Type()
}

// TypesMatch 检查两个对象的类型是否匹配
func (tc *TypeChecker) TypesMatch(obj1, obj2 interface{}) bool {
	type1 := tc.GetElementType(obj1)
	type2 := tc.GetElementType(obj2)
	return type1 == type2
}
