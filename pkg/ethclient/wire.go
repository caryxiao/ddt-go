//go:build wireinject
// +build wireinject

package ethclient

import (
	"github.com/google/wire"
	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

// ProviderSet 提供ethclient相关的依赖注入
var ProviderSet = wire.NewSet(
	NewClientWithLogger,
)

// NewEthClientWithLogger 通过wire注入创建带有logger的以太坊客户端
func NewEthClientWithLogger(config *Config, logger *zap_impl.ZapLogger) (EthClient, error) {
	return NewClientWithLogger(config, logger)
}