package memory

import (
	"github.com/caryxiao/ddt-go/pkg/kvstore"
)

// Factory 内存存储工厂
type Factory struct{}

// CreateStore 创建内存存储实例
func (f *Factory) CreateStore(config kvstore.Config) (kvstore.Store, error) {
	return NewMemoryStore(config)
}

func init() {
	// 注册内存存储工厂
	kvstore.RegisterStoreFactory(kvstore.StoreTypeMemory, &Factory{})
}
