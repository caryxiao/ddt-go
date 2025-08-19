package redis

import (
	"github.com/caryxiao/ddt-go/pkg/kvstore"
)

// Factory Redis存储工厂
type Factory struct{}

// CreateStore 创建Redis存储实例
func (f *Factory) CreateStore(config kvstore.Config) (kvstore.Store, error) {
	return NewRedisStore(config)
}

func init() {
	// 注册Redis存储工厂
	kvstore.RegisterStoreFactory(kvstore.StoreTypeRedis, &Factory{})
}
