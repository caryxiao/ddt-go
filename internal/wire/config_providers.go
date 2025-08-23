package wire

import (
	"github.com/caryxiao/ddt-go/internal/config"
	"github.com/caryxiao/ddt-go/pkg/db"
	"github.com/google/wire"
)

// NewConfigFromPath 从路径创建配置
func NewConfigFromPath(configPath string) (*config.Config, error) {
	return config.LoadConfig(configPath)
}

// ExtractDatabaseConfig 从配置中提取数据库配置
func ExtractDatabaseConfig(cfg *config.Config) *db.MultiDBConfig {
	return cfg.Database
}

// ExtractDefaultDBConfig 提取默认数据库配置
func ExtractDefaultDBConfig(multiDBConfig *db.MultiDBConfig) *db.Config {
	if multiDBConfig == nil || multiDBConfig.DBs == nil {
		panic("数据库配置为空")
	}

	defaultDBName := multiDBConfig.Default
	if defaultDBName == "" {
		panic("默认数据库名称为空")
	}

	defaultDB, exists := multiDBConfig.DBs[defaultDBName]
	if !exists {
		panic("默认数据库配置不存在: " + defaultDBName)
	}

	return &defaultDB
}

// ConfigProviderSet 配置相关的 Wire provider 集合
var ConfigProviderSet = wire.NewSet(
	NewConfigFromPath,
	ExtractDatabaseConfig,
	ExtractDefaultDBConfig,
)
