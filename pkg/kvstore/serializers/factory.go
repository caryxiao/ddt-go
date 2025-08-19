package serializers

import (
	"fmt"
	"strings"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
)

// SerializerType 序列化器类型常量
const (
	JSON     = "json"
	MsgPack  = "msgpack"
	Protobuf = "protobuf"
)

// factory 序列化器工厂
type factory struct {
	serializers map[string]func() kvstore.Serializer
}

// globalFactory 全局工厂实例
var globalFactory = &factory{
	serializers: make(map[string]func() kvstore.Serializer),
}

func init() {
	// 注册默认序列化器
	RegisterSerializer(JSON, func() kvstore.Serializer {
		return NewJSONSerializer()
	})
}

// RegisterSerializer 注册序列化器
func RegisterSerializer(name string, constructor func() kvstore.Serializer) {
	globalFactory.serializers[strings.ToLower(name)] = constructor
}

// CreateSerializer 创建序列化器
func CreateSerializer(serializerType string) (kvstore.Serializer, error) {
	constructor, exists := globalFactory.serializers[strings.ToLower(serializerType)]
	if !exists {
		return nil, fmt.Errorf("unsupported serializer type: %s", serializerType)
	}

	return constructor(), nil
}

// GetSupportedSerializers 获取支持的序列化器列表
func GetSupportedSerializers() []string {
	types := make([]string, 0, len(globalFactory.serializers))
	for name := range globalFactory.serializers {
		types = append(types, name)
	}
	return types
}
