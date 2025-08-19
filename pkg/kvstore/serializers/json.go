package serializers

import (
	"encoding/json"
	"reflect"

	"github.com/pkg/errors"
)

// JSONSerializer JSON 序列化器
type JSONSerializer struct{}

// NewJSONSerializer 创建新的 JSON 序列化器
func NewJSONSerializer() *JSONSerializer {
	return &JSONSerializer{}
}

// Marshal 序列化对象为 JSON 字节数组
func (s *JSONSerializer) Marshal(obj interface{}) ([]byte, error) {
	if obj == nil {
		return nil, errors.New("cannot marshal nil object")
	}

	data, err := json.Marshal(obj)
	if err != nil {
		return nil, errors.Wrap(err, "failed to marshal object to JSON")
	}

	return data, nil
}

// Unmarshal 从 JSON 字节数组反序列化对象
func (s *JSONSerializer) Unmarshal(data []byte, obj interface{}) error {
	if len(data) == 0 {
		return errors.New("cannot unmarshal empty data")
	}

	if obj == nil {
		return errors.New("cannot unmarshal to nil object")
	}

	// 检查是否为指针类型
	if reflect.ValueOf(obj).Kind() != reflect.Ptr {
		return errors.New("object must be a pointer")
	}

	// 检查指针是否为 nil
	if reflect.ValueOf(obj).IsNil() {
		return errors.New("object pointer cannot be nil")
	}

	err := json.Unmarshal(data, obj)
	if err != nil {
		return errors.Wrap(err, "failed to unmarshal JSON to object")
	}

	return nil
}

// Name 返回序列化器名称
func (s *JSONSerializer) Name() string {
	return "json"
}
