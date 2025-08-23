package blockchain

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/pkg/logger"
)

// BatchTaskGenerator 批次任务生成器

type BatchTaskGeneratorDeps struct {
	NetworkRepository         repositories.NetworkRepository
	LogParsingCfgRepository   repositories.LogParsingCfgRepository
	BatchSyncStatusRepository repositories.BatchSyncStatusRepository
	Logger                    logger.Logger
}

type BatchTaskGenerator struct {
	NetworkRepository         repositories.NetworkRepository
	LogParsingCfgRepository   repositories.LogParsingCfgRepository
	BatchSyncStatusRepository repositories.BatchSyncStatusRepository
	Logger                    logger.Logger
}

// NewBatchTaskGenerator 创建批次任务生成器
func NewBatchTaskGenerator(
	deps BatchTaskGeneratorDeps,
) *BatchTaskGenerator {
	return &BatchTaskGenerator{
		NetworkRepository:         deps.NetworkRepository,
		LogParsingCfgRepository:   deps.LogParsingCfgRepository,
		BatchSyncStatusRepository: deps.BatchSyncStatusRepository,
		Logger:                    deps.Logger,
	}
}

// FilterConfig 过滤配置结构
type FilterConfig struct {
	Addresses []string `json:"addresses"` // 合约地址列表
	Topics    []string `json:"topics"`    // 事件主题列表
}

// GenerateBatchTasks 根据 networkID 和 lastSyncedBlock 生成批次同步任务
func (g *BatchTaskGenerator) GenerateBatchTasks(ctx context.Context, networkID int64, targetBlock uint64) ([]*domain.BatchSyncStatus, error) {
	// 1. 获取网络信息
	network, err := g.NetworkRepository.GetByID(uint(networkID))
	if err != nil {
		return nil, fmt.Errorf("failed to find network %d: %w", networkID, err)
	}
	if network == nil {
		return nil, fmt.Errorf("network %d not found", networkID)
	}

	// 2. 获取活跃的日志解析配置
	configs, err := g.LogParsingCfgRepository.FindActiveOrderByLastSyncedBlock(networkID)
	if err != nil {
		return nil, fmt.Errorf("failed to find log parsing configs for network %d: %w", networkID, err)
	}
	if len(configs) == 0 {
		g.Logger.Warnf("no active log parsing configs found for network %d", networkID)
		return []*domain.BatchSyncStatus{}, nil
	}

	// 3. 计算同步起始点（使用最小的 lastSyncedBlock）
	startBlock := configs[0].LastSyncedBlock
	for _, config := range configs {
		if config.LastSyncedBlock < startBlock {
			startBlock = config.LastSyncedBlock
		}
	}

	g.Logger.Infof("generating batch tasks for network %d from block %d to %d", networkID, startBlock, targetBlock)

	// 4. 生成过滤配置
	filterConfig, err := g.createFilterConfig(configs)
	if err != nil {
		return nil, fmt.Errorf("failed to create filter config: %w", err)
	}

	// 5. 根据网络的最大区块范围分批
	maxBlockRange := uint64(network.MaxBlockRange)
	if maxBlockRange == 0 {
		maxBlockRange = 1000 // 默认值
	}

	var batches []*domain.BatchSyncStatus
	currentBlock := startBlock

	for currentBlock < targetBlock {
		// 计算批次的结束区块
		batchEndBlock := currentBlock + maxBlockRange - 1
		if batchEndBlock > targetBlock {
			batchEndBlock = targetBlock
		}

		// 检查是否已存在此区块范围的任务
		existing, err := g.BatchSyncStatusRepository.FindByNetworkIDAndBlockRange(ctx, networkID, currentBlock, batchEndBlock)
		if err != nil {
			return nil, fmt.Errorf("failed to check existing batch tasks: %w", err)
		}

		// 如果不存在，创建新的批次任务
		if len(existing) == 0 {
			batch := domain.NewBatchSyncStatus(networkID, currentBlock, batchEndBlock, filterConfig)
			batches = append(batches, batch)

			g.Logger.Debugf("created batch task: network_id=%d, from_block=%d, to_block=%d, batch_size=%d",
				networkID, currentBlock, batchEndBlock, batch.BatchSize)
		} else {
			g.Logger.Debugf("batch task already exists for blocks %d-%d", currentBlock, batchEndBlock)
		}

		currentBlock = batchEndBlock + 1
	}

	g.Logger.Infof("generated %d new batch tasks for network %d", len(batches), networkID)
	return batches, nil
}

// createFilterConfig 创建过滤配置
func (g *BatchTaskGenerator) createFilterConfig(configs []*domain.LogParsingCfg) (string, error) {
	filter := FilterConfig{
		Addresses: make([]string, 0, len(configs)),
		Topics:    make([]string, 0, len(configs)),
	}

	// 收集所有唯一的合约地址和事件签名
	addressSet := make(map[string]bool)
	topicSet := make(map[string]bool)

	for _, config := range configs {
		// 添加合约地址
		if !addressSet[config.ContractAddress] {
			filter.Addresses = append(filter.Addresses, config.ContractAddress)
			addressSet[config.ContractAddress] = true
		}

		// 添加事件签名作为主题
		if !topicSet[config.EventSignature] {
			filter.Topics = append(filter.Topics, config.EventSignature)
			topicSet[config.EventSignature] = true
		}
	}

	// 转换为 JSON
	filterJSON, err := json.Marshal(filter)
	if err != nil {
		return "", fmt.Errorf("failed to marshal filter config: %w", err)
	}

	return string(filterJSON), nil
}

// SaveBatchTasks 保存批次任务到数据库
func (g *BatchTaskGenerator) SaveBatchTasks(ctx context.Context, batches []*domain.BatchSyncStatus) error {
	if len(batches) == 0 {
		return nil
	}

	err := g.BatchSyncStatusRepository.CreateBatch(ctx, batches)
	if err != nil {
		return fmt.Errorf("failed to save batch tasks: %w", err)
	}

	g.Logger.Infof("saved %d batch tasks to database", len(batches))
	return nil
}

// GenerateAndSaveBatchTasks 生成并保存批次任务（组合操作）
func (g *BatchTaskGenerator) GenerateAndSaveBatchTasks(ctx context.Context, networkID int64, targetBlock uint64) error {
	batches, err := g.GenerateBatchTasks(ctx, networkID, targetBlock)
	if err != nil {
		return err
	}

	return g.SaveBatchTasks(ctx, batches)
}
