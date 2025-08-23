package blockchain

import (
	"context"
	"fmt"
	"strconv"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/pkg/ethclient"
	"github.com/caryxiao/ddt-go/pkg/kvstore"
	"github.com/caryxiao/ddt-go/pkg/logger"
)

type SyncServiceDeps struct {
	LogParsingCfgRepository   repositories.LogParsingCfgRepository
	NetworkRepository         repositories.NetworkRepository
	BatchSyncStatusRepository repositories.BatchSyncStatusRepository
	BatchTaskGenerator        *BatchTaskGenerator
	LogParsingService         *LogParsingService
	EthClientManager          *ethclient.Manager
	KvStore                   kvstore.Store
	Logger                    logger.Logger
}

type SyncService struct {
	LogParsingCfgRepository   repositories.LogParsingCfgRepository
	NetworkRepository         repositories.NetworkRepository
	BatchSyncStatusRepository repositories.BatchSyncStatusRepository
	BatchTaskGenerator        *BatchTaskGenerator
	LogParsingService         *LogParsingService
	EthClientManager          *ethclient.Manager
	KvStore                   kvstore.Store
	Logger                    logger.Logger
}

func NewSyncService(deps SyncServiceDeps) *SyncService {
	return &SyncService{
		LogParsingCfgRepository:   deps.LogParsingCfgRepository,
		NetworkRepository:         deps.NetworkRepository,
		BatchSyncStatusRepository: deps.BatchSyncStatusRepository,
		BatchTaskGenerator:        deps.BatchTaskGenerator,
		LogParsingService:         deps.LogParsingService,
		EthClientManager:          deps.EthClientManager,
		KvStore:                   deps.KvStore,
		Logger:                    deps.Logger,
	}
}

func (s *SyncService) Sync(ctx context.Context, networkID int64) error {
	cfg, err := s.LogParsingCfgRepository.FindActiveOrderByLastSyncedBlock(networkID)
	if err != nil {
		s.Logger.Errorf("failed to find active log parsing cfg", "error", err)
		return err
	}

	for _, c := range cfg {
		s.Logger.Infof("syncing log parsing cfg: %+v", c)
	}

	return nil
}

// ProcessLogs 处理网络的日志解析
func (s *SyncService) ProcessLogs(ctx context.Context, networkID int64, maxBatches int) error {
	s.Logger.Infof("开始处理网络 %d 的日志解析，最多处理 %d 个批次", networkID, maxBatches)

	if s.LogParsingService == nil {
		return fmt.Errorf("日志解析服务未初始化")
	}

	return s.LogParsingService.ProcessPendingBatches(ctx, networkID, maxBatches)
}

// ProcessSingleBatch 处理单个批次的日志解析
func (s *SyncService) ProcessSingleBatch(ctx context.Context, batchID uint) error {
	// 获取批次信息
	batch, err := s.BatchSyncStatusRepository.GetByID(batchID)
	if err != nil {
		return fmt.Errorf("获取批次 %d 失败: %w", batchID, err)
	}

	if s.LogParsingService == nil {
		return fmt.Errorf("日志解析服务未初始化")
	}

	return s.LogParsingService.ProcessBatchTask(ctx, batch)
}

// PreBatchData 根据 networkID 和 lastSyncedBlock 生成批次同步任务数据
func (s *SyncService) PreBatchData(ctx context.Context, networkID int64, targetBlock uint64) error {
	s.Logger.Infof("preparing batch data for network %d up to block %d", networkID, targetBlock)

	// 使用批次任务生成器生成并保存任务
	err := s.BatchTaskGenerator.GenerateAndSaveBatchTasks(ctx, networkID, targetBlock)
	if err != nil {
		s.Logger.Errorf("failed to generate batch tasks for network %d: %v", networkID, err)
		return err
	}

	// 获取同步进度统计
	progress, err := s.BatchSyncStatusRepository.GetSyncProgress(ctx, networkID)
	if err != nil {
		s.Logger.Warnf("failed to get sync progress for network %d: %v", networkID, err)
	} else {
		s.Logger.Infof("sync progress for network %d: %d total batches, %d pending, %d completed, %.2f%% done",
			networkID, progress.TotalBatches, progress.PendingBatches, progress.CompletedBatches, progress.ProgressPercent)
	}

	return nil
}

// GetPendingBatchTasks 获取待处理的批次任务（包括可重试的失败任务）
func (s *SyncService) GetPendingBatchTasks(ctx context.Context, networkID int64) ([]*domain.BatchSyncStatus, error) {
	const maxRetries = 3 // 最大重试次数
	return s.BatchSyncStatusRepository.FindProcessableByNetworkID(ctx, networkID, maxRetries)
}

// GetSyncProgress 获取同步进度
func (s *SyncService) GetSyncProgress(ctx context.Context, networkID int64) (*repositories.SyncProgress, error) {
	return s.BatchSyncStatusRepository.GetSyncProgress(ctx, networkID)
}

// GetLatestBlockNumber 获取网络的最新区块号
func (s *SyncService) GetLatestBlockNumber(ctx context.Context, networkID int64) (uint64, error) {
	// 先根据 networkID 获取网络信息
	network, err := s.NetworkRepository.GetByID(uint(networkID))
	if err != nil {
		s.Logger.Errorf("failed to get network %d: %v", networkID, err)
		return 0, err
	}

	// 解析链 ID
	chainID, err := strconv.ParseInt(network.NativeChainID, 10, 64)
	if err != nil {
		s.Logger.Errorf("invalid chain ID for network %d: %s", networkID, network.NativeChainID)
		return 0, err
	}

	// 根据链 ID 获取以太坊客户端
	client, err := s.EthClientManager.GetClient(chainID)
	if err != nil {
		s.Logger.Warnf("以太坊客户端未配置，networkID: %d, chainID: %d, 错误: %v", networkID, chainID, err)
		s.Logger.Infof("提示：可以通过配置 RPC 端点来连接以太坊网络")
		return 0, err
	}

	helper := ethclient.NewBlockNumberHelper(client)
	return helper.GetCurrentMaxBlockID(ctx)
}

// ConfigureEthClient 手动配置以太坊客户端
func (s *SyncService) ConfigureEthClient(networkID int64, rpcURL string) error {
	config := ethclient.DefaultConfig()
	config.ChainID = networkID
	config.RpcURL = rpcURL

	err := s.EthClientManager.AddClient(config)
	if err != nil {
		s.Logger.Errorf("failed to configure eth client for network %d: %v", networkID, err)
		return err
	}

	s.Logger.Infof("successfully configured eth client for network %d with RPC %s", networkID, rpcURL)
	return nil
}

// PreBatchDataToLatest 根据 networkID 和 lastSyncedBlock 生成批次任务到最新区块
func (s *SyncService) PreBatchDataToLatest(ctx context.Context, networkID int64) error {
	// 获取最新区块号
	latestBlock, err := s.GetLatestBlockNumber(ctx, networkID)
	if err != nil {
		s.Logger.Errorf("failed to get latest block number for network %d: %v", networkID, err)
		return err
	}

	s.Logger.Infof("latest block number for network %d: %d", networkID, latestBlock)

	// 生成批次任务到最新区块
	return s.PreBatchData(ctx, networkID, latestBlock)
}

// GetSafeBlockRange 获取安全的区块范围
func (s *SyncService) GetSafeBlockRange(ctx context.Context, networkID int64, fromBlock uint64, maxRange int) (uint64, uint64, error) {
	client, err := s.EthClientManager.GetClient(networkID)
	if err != nil {
		return 0, 0, err
	}

	helper := ethclient.NewBlockNumberHelper(client)
	return helper.GetBlockRange(ctx, fromBlock, maxRange)
}
