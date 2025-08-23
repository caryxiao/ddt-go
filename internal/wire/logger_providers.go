package wire

import (
	"github.com/caryxiao/ddt-go/internal/config"
	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
	"github.com/google/wire"
)

// ExtractLoggerConfig 从配置中提取 Logger 配置
func ExtractLoggerConfig(cfg *config.Config) *logger.LogConf {
	return cfg.Logger
}

// NewLoggerFromConfig 从配置创建 Logger
func NewLoggerFromConfig(cfg *logger.LogConf) logger.Logger {
	// 初始化 zap logger
	zap_impl.Init(*cfg)
	return zap_impl.GetGlobalLogger()
}

// LoggerProviderSet Logger 相关的 Wire provider 集合
var LoggerProviderSet = wire.NewSet(
	ExtractLoggerConfig,
	NewLoggerFromConfig,
)
