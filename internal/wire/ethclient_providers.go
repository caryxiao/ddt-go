package wire

import (
	"strconv"
	"time"

	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/pkg/ethclient"
	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/google/wire"
)

func NewEthClientManager(networkRepo repositories.NetworkRepository, logger logger.Logger) *ethclient.Manager {
	manager := ethclient.NewManager()

	// 从数据库中读取所有激活的网络配置
	networks, err := networkRepo.List()
	if err != nil {
		logger.Errorf("failed to load networks from database: %v", err)
		return manager
	}

	// 为每个激活的网络配置以太坊客户端
	for _, network := range networks {
		if !network.IsActive || network.RpcURL == "" {
			logger.Infof("跳过网络 %s：未激活或缺少 RPC URL", network.Name)
			continue
		}

		// 解析链ID
		chainID, err := strconv.ParseInt(network.NativeChainID, 10, 64)
		if err != nil {
			logger.Warnf("invalid chain ID for network %s: %s", network.Name, network.NativeChainID)
			continue
		}

		// 创建客户端配置
		config := &ethclient.Config{
			ChainID:        chainID,
			RpcURL:         network.RpcURL,
			WsURL:          network.WsURL,
			RequestTimeout: time.Second * 30,
			DialTimeout:    time.Second * 10,
			MaxRetries:     3,
			RetryInterval:  time.Second * 2,
			BatchSize:      100,
			MaxBlockRange:  network.MaxBlockRange,
		}

		if err := manager.AddClient(config); err != nil {
			logger.Warnf("failed to add client for network %s (chain ID %d): %v", network.Name, chainID, err)
		} else {
			logger.Infof("初始化以太坊客户端成功：网络 %s (链ID %d), RPC: %s", network.Name, chainID, network.RpcURL)
		}
	}

	if manager.GetClientCount() == 0 {
		logger.Warnf("未找到任何可用的以太坊客户端配置。请检查 network 表中的数据")
	}

	return manager
}

var EthClientProviderSet = wire.NewSet(
	NewEthClientManager,
)
