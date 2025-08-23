package wire

import (
	"github.com/caryxiao/ddt-go/internal/config"
	"github.com/caryxiao/ddt-go/pkg/kvstore"
	_ "github.com/caryxiao/ddt-go/pkg/kvstore/redis"
	"github.com/google/wire"
)

// ExtractKVStoreConfig 从配置中提取 KVStore 配置
func ExtractKVStoreConfig(cfg *config.Config) *kvstore.Config {
	return cfg.KvStore
}

// NewKVStore 创建 KVStore 实例
func NewKVStore(cfg *kvstore.Config) (kvstore.Store, error) {
	return kvstore.NewStore(*cfg)
}

// KVStoreProviderSet KVStore 相关的 Wire provider 集合
var KVStoreProviderSet = wire.NewSet(
	ExtractKVStoreConfig,
	NewKVStore,
)
