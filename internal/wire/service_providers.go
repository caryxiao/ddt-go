package wire

import (
	"github.com/caryxiao/ddt-go/internal/blockchain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/pkg/ethclient"
	"github.com/caryxiao/ddt-go/pkg/kvstore"
	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/caryxiao/ddt-go/pkg/metrics"
	"github.com/google/wire"
)

// NewLogParsingServiceDeps 创建日志解析服务依赖
func NewLogParsingServiceDeps(
	networkRepo repositories.NetworkRepository,
	logParsingCfgRepo repositories.LogParsingCfgRepository,
	batchSyncStatusRepo repositories.BatchSyncStatusRepository,
	contractABIRepo repositories.ContractABIRepository,
	tokenBalanceLedgerRepo repositories.TokenBalanceLedgerRepository,
	ethClientManager *ethclient.Manager,
	eventTimeBatchService *blockchain.EventTimeBatchService,
	logger logger.Logger,
) blockchain.LogParsingServiceDeps {
	return blockchain.LogParsingServiceDeps{
		NetworkRepository:            networkRepo,
		LogParsingCfgRepository:      logParsingCfgRepo,
		BatchSyncStatusRepository:    batchSyncStatusRepo,
		ContractABIRepository:        contractABIRepo,
		TokenBalanceLedgerRepository: tokenBalanceLedgerRepo,
		EthClientManager:             ethClientManager,
		EventTimeBatchService:        eventTimeBatchService,
		Logger:                       logger,
	}
}

// NewEventTimeBatchServiceDeps 创建事件时间批量更新服务依赖
func NewEventTimeBatchServiceDeps(
	logger logger.Logger,
	tokenBalanceLedgerRepository repositories.TokenBalanceLedgerRepository,
	networkRepository repositories.NetworkRepository,
	ethClientManager *ethclient.Manager,
	kvstore kvstore.Store,
) *blockchain.EventTimeBatchServiceDeps {
	// 创建Metrics实例
	metricsInstance := metrics.NewEventTimeBatchMetrics()
	
	return &blockchain.EventTimeBatchServiceDeps{
		Logger:                       logger,
		TokenBalanceLedgerRepository: tokenBalanceLedgerRepository,
		NetworkRepository:            networkRepository,
		EthClientManager:             ethClientManager,
		KvStore:                      kvstore,
		Metrics:                      metricsInstance,
	}
}

// ServiceProviderSet 服务层相关的Provider集合
var ServiceProviderSet = wire.NewSet(
	wire.Struct(new(blockchain.SyncService), "*"),
	wire.Struct(new(blockchain.BatchTaskGenerator), "*"),
	NewEventTimeBatchServiceDeps,
	blockchain.NewEventTimeBatchService,
	NewLogParsingServiceDeps,
	blockchain.NewLogParsingService,
)
