package blockchain

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/pkg/ethclient"
	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// LogParsingServiceDeps 日志解析服务依赖
type LogParsingServiceDeps struct {
	NetworkRepository            repositories.NetworkRepository
	LogParsingCfgRepository      repositories.LogParsingCfgRepository
	BatchSyncStatusRepository    repositories.BatchSyncStatusRepository
	ContractABIRepository        repositories.ContractABIRepository
	TokenBalanceLedgerRepository repositories.TokenBalanceLedgerRepository
	EthClientManager             *ethclient.Manager
	EventTimeBatchService        *EventTimeBatchService
	Logger                       logger.Logger
}

// LogParsingService 日志解析服务
type LogParsingService struct {
	NetworkRepository            repositories.NetworkRepository
	LogParsingCfgRepository      repositories.LogParsingCfgRepository
	BatchSyncStatusRepository    repositories.BatchSyncStatusRepository
	ContractABIRepository        repositories.ContractABIRepository
	TokenBalanceLedgerRepository repositories.TokenBalanceLedgerRepository
	EthClientManager             *ethclient.Manager
	EventTimeBatchService        *EventTimeBatchService
	Logger                       logger.Logger
}

// NewLogParsingService 创建日志解析服务
func NewLogParsingService(deps LogParsingServiceDeps) *LogParsingService {
	return &LogParsingService{
		NetworkRepository:            deps.NetworkRepository,
		LogParsingCfgRepository:      deps.LogParsingCfgRepository,
		BatchSyncStatusRepository:    deps.BatchSyncStatusRepository,
		ContractABIRepository:        deps.ContractABIRepository,
		TokenBalanceLedgerRepository: deps.TokenBalanceLedgerRepository,
		EthClientManager:             deps.EthClientManager,
		EventTimeBatchService:        deps.EventTimeBatchService,
		Logger:                       deps.Logger,
	}
}

// ProcessBatchTask 处理单个批处理任务
func (s *LogParsingService) ProcessBatchTask(ctx context.Context, batchTask *domain.BatchSyncStatus) error {
	s.Logger.Infof("开始处理批处理任务: NetworkID=%d, FromBlock=%d, ToBlock=%d",
		batchTask.NetworkID, batchTask.FromBlock, batchTask.ToBlock)

	// 1. 标记任务为处理中
	batchTask.Start()
	if err := s.BatchSyncStatusRepository.Update(batchTask); err != nil {
		return fmt.Errorf("failed to update batch status to processing: %w", err)
	}

	// 2. 获取网络信息和以太坊客户端
	client, err := s.getEthClient(batchTask.NetworkID)
	if err != nil {
		s.failBatchTask(ctx, batchTask, fmt.Sprintf("获取以太坊客户端失败: %v", err))
		return err
	}

	// 3. 解析过滤配置
	filterConfig, err := s.parseFilterConfig(batchTask.FilterConfig)
	if err != nil {
		s.failBatchTask(ctx, batchTask, fmt.Sprintf("解析过滤配置失败: %v", err))
		return err
	}

	// 4. 构建日志查询
	query, err := s.buildLogQueries(batchTask.FromBlock, batchTask.ToBlock, filterConfig)
	if err != nil {
		s.failBatchTask(ctx, batchTask, fmt.Sprintf("构建日志查询失败: %v", err))
		return err
	}

	// 5. 执行日志查询
	logs, err := client.GetLogs(ctx, *query)
	if err != nil {
		s.failBatchTask(ctx, batchTask, fmt.Sprintf("查询日志失败: %v", err))
		return err
	}

	// 6. 处理日志
	totalProcessedEvents, err := s.processAllLogs(ctx, logs, batchTask.NetworkID)
	if err != nil {
		s.failBatchTask(ctx, batchTask, fmt.Sprintf("处理日志失败: %v", err))
		return err
	}

	// 7. 如果没有日志，仍需要更新last_synced_block以避免重复处理相同区块范围
	if len(logs) == 0 {
		if err := s.updateLastSyncedBlockForEmptyLogs(ctx, batchTask.NetworkID, batchTask.ToBlock); err != nil {
			s.Logger.Errorf("更新空日志的last_synced_block失败: %v", err)
			// 不返回错误，因为这不是致命错误
		}
	}

	// 8. 标记任务完成
	batchTask.Complete(totalProcessedEvents)
	if err := s.BatchSyncStatusRepository.Update(batchTask); err != nil {
		s.Logger.Errorf("更新批处理状态失败: %v", err)
		return err
	}

	// 9. 触发event_time批量更新（使用WaitGroup确保任务完成）
	if s.EventTimeBatchService != nil && totalProcessedEvents > 0 {
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			// 使用父context创建带超时的子context
			updateCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			defer cancel()
			
			// 检查context是否已取消
			select {
			case <-ctx.Done():
				s.Logger.Warnf("批量更新event_time被取消: %v", ctx.Err())
				return
			default:
			}
			
			if err := s.EventTimeBatchService.ProcessEventTimeUpdates(updateCtx, batchTask.NetworkID); err != nil {
				s.Logger.Errorf("批量更新event_time失败: %v", err)
			} else {
				s.Logger.Infof("批量更新event_time完成")
			}
		}()
		
		// 等待异步任务完成或context取消
		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()
		
		select {
		case <-done:
			// 正常完成
		case <-ctx.Done():
			s.Logger.Warnf("ProcessBatchTask被取消，等待event_time更新完成")
			<-done // 仍然等待WaitGroup完成，确保资源清理
		}
	}

	s.Logger.Infof("批处理任务完成: 处理了 %d 个事件", totalProcessedEvents)
	return nil
}

// ProcessPendingBatches 处理网络中所有待处理的批次（包括可重试的失败批次）
func (s *LogParsingService) ProcessPendingBatches(ctx context.Context, networkID int64, maxBatches int) error {
	s.Logger.Infof("开始处理网络 %d 的待处理批次，最多处理 %d 个", networkID, maxBatches)

	// 获取可处理的批次（包括pending和可重试的failed任务）
	const maxRetries = 3 // 最大重试次数
	batches, err := s.BatchSyncStatusRepository.FindProcessableByNetworkID(ctx, networkID, maxRetries)
	if err != nil {
		return fmt.Errorf("获取可处理批次失败: %w", err)
	}

	if len(batches) == 0 {
		s.Logger.Infof("网络 %d 没有可处理的批次", networkID)
		return nil
	}

	// 限制处理数量
	processCount := len(batches)
	if maxBatches > 0 && processCount > maxBatches {
		processCount = maxBatches
	}

	s.Logger.Infof("找到 %d 个待处理批次，将处理前 %d 个", len(batches), processCount)

	// 逐个处理批次
	successfulBatches := 0
	for i := 0; i < processCount; i++ {
		batch := batches[i]
		s.Logger.Infof("处理批次 %d/%d: ID=%d, 区块范围=%d-%d",
			i+1, processCount, batch.ID, batch.FromBlock, batch.ToBlock)

		if err := s.ProcessBatchTask(ctx, batch); err != nil {
			s.Logger.Errorf("处理批次 %d 失败: %v", batch.ID, err)
			
			// 检查是否为网络相关错误，如果是则中断后续处理
			if s.isNetworkError(err) {
				s.Logger.Errorf("检测到网络错误，中断后续批次处理以避免连续失败")
				return fmt.Errorf("批次处理因网络错误中断: %w", err)
			}
			
			// 对于非网络错误，继续处理下一个批次
			continue
		}
		
		successfulBatches++
	}

	s.Logger.Infof("批次处理完成，成功处理 %d/%d 个批次", successfulBatches, processCount)
	return nil
}

// LogQueryWithConfig 带配置的日志查询
type LogQueryWithConfig struct {
	Query  ethclient.LogQuery
	Config *domain.LogParsingCfg
}

// LogFilterConfig 日志过滤配置
type LogFilterConfig struct {
	Addresses []string `json:"addresses"`
	Topics    []string `json:"topics"`
}

// getEthClient 获取以太坊客户端
func (s *LogParsingService) getEthClient(networkID int64) (ethclient.EthClient, error) {
	// 获取网络信息
	network, err := s.NetworkRepository.GetByID(uint(networkID))
	if err != nil {
		return nil, fmt.Errorf("failed to get network %d: %w", networkID, err)
	}

	// 解析链ID
	chainID, err := strconv.ParseInt(network.NativeChainID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid chain ID for network %d: %s", networkID, network.NativeChainID)
	}

	// 获取以太坊客户端
	client, err := s.EthClientManager.GetClient(chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to get eth client for chain %d: %w", chainID, err)
	}

	return client, nil
}

// parseFilterConfig 解析过滤配置
func (s *LogParsingService) parseFilterConfig(filterConfigStr string) (*LogFilterConfig, error) {
	if filterConfigStr == "" {
		return &LogFilterConfig{}, nil
	}

	var config LogFilterConfig
	if err := json.Unmarshal([]byte(filterConfigStr), &config); err != nil {
		return nil, fmt.Errorf("invalid filter config JSON: %w", err)
	}

	return &config, nil
}

// buildLogQueries 构建日志查询
func (s *LogParsingService) buildLogQueries(fromBlock, toBlock uint64, filterConfig *LogFilterConfig) (*ethclient.LogQuery, error) {
	// 创建日志查询
	query := ethclient.NewLogQuery().WithBlockRange(fromBlock, toBlock)

	// 使用过滤配置中的地址
	if len(filterConfig.Addresses) > 0 {
		query.WithAddresses(filterConfig.Addresses...)
	}

	// 使用过滤配置中的主题（在位置0设置多个可选的topics）
	if len(filterConfig.Topics) > 0 {
		query.WithTopicAlternatives(0, filterConfig.Topics...)
	}

	return query, nil
}

// processAllLogs 处理所有日志
// ConfigProcessingResult 记录每个配置的处理结果
type ConfigProcessingResult struct {
	Config              *domain.LogParsingCfg
	ProcessedCount      int
	LastSuccessfulBlock uint64
	HasFailures         bool
}

func (s *LogParsingService) processAllLogs(ctx context.Context, logs []types.Log, networkID int64) (int, error) {
	if len(logs) == 0 {
		return 0, nil
	}

	s.Logger.Infof("开始处理 %d 个日志", len(logs))

	// 获取所有活跃的日志解析配置
	configs, err := s.LogParsingCfgRepository.FindActiveOrderByLastSyncedBlock(networkID)
	if err != nil {
		return 0, fmt.Errorf("获取日志解析配置失败: %w", err)
	}

	if len(configs) == 0 {
		s.Logger.Warnf("网络 %d 没有活跃的日志解析配置", networkID)
		return 0, nil
	}

	// 按配置分组处理日志，记录详细的处理结果
	configResults := make(map[string]*ConfigProcessingResult)
	totalProcessedEvents := 0

	for _, config := range configs {
		// 检查配置是否可以处理（非错误状态）
		if !config.CanProcess() {
			s.Logger.Warnf("跳过配置 %s，状态: %s，错误信息: %s", 
				config.ConfigName, config.ErrorState, config.ErrorMessage)
			continue
		}

		// 过滤匹配当前配置的日志
		matchedLogs := s.filterLogsForConfig(logs, config)
		if len(matchedLogs) == 0 {
			continue
		}

		// 处理匹配的日志，返回详细的处理结果
		result := s.processLogsWithErrorHandling(ctx, matchedLogs, config)
		configResults[config.ConfigName] = result
		totalProcessedEvents += result.ProcessedCount
		s.Logger.Infof("配置 %s 处理了 %d 个事件，最后成功区块: %d，有失败: %v", 
			config.ConfigName, result.ProcessedCount, result.LastSuccessfulBlock, result.HasFailures)
	}

	// 处理配置结果：更新同步区块和错误状态
	for _, result := range configResults {
		if result.HasFailures {
			// 标记配置为错误状态
			errorMsg := fmt.Sprintf("处理日志时发生错误，已处理 %d 个事件，最后成功区块: %d", 
				result.ProcessedCount, result.LastSuccessfulBlock)
			result.Config.MarkError(errorMsg)
			
			// 保存错误状态到数据库
			if err := s.LogParsingCfgRepository.Update(result.Config); err != nil {
				s.Logger.Errorf("保存配置 %s 错误状态失败: %v", result.Config.ConfigName, err)
			}
			s.Logger.Errorf("配置 %s 已标记为错误状态: %s", result.Config.ConfigName, errorMsg)
		} else if result.ProcessedCount > 0 {
			// 清除之前的错误状态（如果有）
			if result.Config.IsInErrorState() {
				result.Config.ClearError()
				if err := s.LogParsingCfgRepository.Update(result.Config); err != nil {
					s.Logger.Errorf("清除配置 %s 错误状态失败: %v", result.Config.ConfigName, err)
				} else {
					s.Logger.Infof("配置 %s 错误状态已清除", result.Config.ConfigName)
				}
			}
		}

		// 更新最后同步区块（只有成功处理且有最后成功区块时）
		if result.ProcessedCount > 0 && result.LastSuccessfulBlock > 0 {
			if err := s.updateLastSyncedBlocks(ctx, []*domain.LogParsingCfg{result.Config}, result.LastSuccessfulBlock); err != nil {
				s.Logger.Errorf("更新配置 %s 的最后同步区块失败: %v", result.Config.ConfigName, err)
			}
		}
	}

	return totalProcessedEvents, nil
}

// filterLogsForConfig 过滤匹配指定配置的日志
func (s *LogParsingService) filterLogsForConfig(logs []types.Log, config *domain.LogParsingCfg) []types.Log {
	var matchedLogs []types.Log

	for _, log := range logs {
		if s.validateLog(log, config) {
			matchedLogs = append(matchedLogs, log)
		}
	}

	return matchedLogs
}

// processLogs 处理日志
func (s *LogParsingService) processLogs(ctx context.Context, logs []types.Log, config *domain.LogParsingCfg) (int, error) {
	if len(logs) == 0 {
		return 0, nil
	}

	s.Logger.Infof("处理配置 %s 的 %d 个日志", config.ConfigName, len(logs))

	// 这里可以根据不同的事件类型进行不同的处理
	// 目前先记录日志，后续可以扩展为保存到特定的业务表
	processedCount := 0

	for _, log := range logs {
		// 处理具体的日志
		if err := s.processSpecificLog(ctx, log, config); err != nil {
			s.Logger.Errorf("处理日志失败: Block=%d, TxHash=%s, Error=%v",
				log.BlockNumber, log.TxHash.Hex(), err)
			continue
		}

		processedCount++
	}

	return processedCount, nil
}

// processLogsWithErrorHandling 处理日志并返回详细的处理结果
// 采用按区块分组的策略：只有整个区块的所有事件都成功处理，才认为该区块处理成功
func (s *LogParsingService) processLogsWithErrorHandling(ctx context.Context, logs []types.Log, config *domain.LogParsingCfg) *ConfigProcessingResult {
	result := &ConfigProcessingResult{
		Config:              config,
		ProcessedCount:      0,
		LastSuccessfulBlock: 0,
		HasFailures:         false,
	}

	if len(logs) == 0 {
		return result
	}

	s.Logger.Infof("处理配置 %s 的 %d 个日志", config.ConfigName, len(logs))

	// 按区块号分组日志
	logsByBlock := make(map[uint64][]types.Log)
	for _, log := range logs {
		logsByBlock[log.BlockNumber] = append(logsByBlock[log.BlockNumber], log)
	}

	// 按区块号顺序处理（确保顺序性）
	blockNumbers := make([]uint64, 0, len(logsByBlock))
	for blockNum := range logsByBlock {
		blockNumbers = append(blockNumbers, blockNum)
	}
	// 简单排序
	for i := 0; i < len(blockNumbers); i++ {
		for j := i + 1; j < len(blockNumbers); j++ {
			if blockNumbers[i] > blockNumbers[j] {
				blockNumbers[i], blockNumbers[j] = blockNumbers[j], blockNumbers[i]
			}
		}
	}

	// 按区块顺序处理
	for _, blockNum := range blockNumbers {
		blockLogs := logsByBlock[blockNum]
		blockSuccess := true
		blockProcessedCount := 0

		s.Logger.Debugf("处理区块 %d 的 %d 个事件", blockNum, len(blockLogs))

		// 处理该区块的所有日志
		for _, log := range blockLogs {
			if err := s.processSpecificLog(ctx, log, config); err != nil {
				s.Logger.Errorf("处理日志失败: Block=%d, TxHash=%s, Error=%v",
					log.BlockNumber, log.TxHash.Hex(), err)
				blockSuccess = false
				result.HasFailures = true
				// 不要break，继续处理该区块的其他事件以便记录所有错误
			} else {
				blockProcessedCount++
			}
		}

		// 只有整个区块都成功处理，才更新last_synced_block
		if blockSuccess && blockProcessedCount > 0 {
			result.ProcessedCount += blockProcessedCount
			result.LastSuccessfulBlock = blockNum
			s.Logger.Debugf("区块 %d 处理成功，处理了 %d 个事件", blockNum, blockProcessedCount)
		} else {
			s.Logger.Warnf("区块 %d 处理失败或部分失败，不更新last_synced_block。成功: %v, 处理数量: %d", 
				blockNum, blockSuccess, blockProcessedCount)
			// 如果当前区块处理失败，停止处理后续区块，确保last_synced_block的连续性
			break
		}
	}

	return result
}

// validateLog 验证日志是否匹配配置
func (s *LogParsingService) validateLog(log types.Log, config *domain.LogParsingCfg) bool {
	// 验证合约地址
	if config.ContractAddress != "" {
		expectedAddr := common.HexToAddress(config.ContractAddress)
		if log.Address != expectedAddr {
			return false
		}
	}

	// 验证事件签名
	if config.EventSignature != "" && len(log.Topics) > 0 {
		expectedTopic := common.HexToHash(config.EventSignature)
		if log.Topics[0] != expectedTopic {
			return false
		}
	}

	return true
}

// processSpecificLog 处理具体的日志
func (s *LogParsingService) processSpecificLog(ctx context.Context, log types.Log, config *domain.LogParsingCfg) error {
	// 记录日志信息
	s.Logger.Debugf("处理事件: %s, 区块=%d, 交易=%s, 合约=%s",
		config.EventName, log.BlockNumber, log.TxHash.Hex(), log.Address.Hex())

	// TODO: 根据不同的事件类型，将日志数据保存到对应的业务表
	// 例如：Transfer 事件 -> token_balance_ledger 表
	//      Burn 事件 -> 销毁记录表
	//      等等

	switch config.EventName {
	case "Transfer":
		return s.processTransferEvent(ctx, log, config)
	case "Burn":
		return s.processBurnEvent(ctx, log, config)
	default:
		// 对于未知事件，只记录日志
		s.Logger.Infof("未知事件类型: %s, 仅记录", config.EventName)
	}

	return nil
}

// processTransferEvent 处理转账事件
func (s *LogParsingService) processTransferEvent(ctx context.Context, log types.Log, config *domain.LogParsingCfg) error {
	s.Logger.Debugf("处理转账事件: Block=%d, TxHash=%s", log.BlockNumber, log.TxHash.Hex())

	// 1. 获取合约ABI
	contractABI, err := s.getContractABI(config.NetworkID, log.Address.Hex())
	if err != nil {
		return fmt.Errorf("failed to get contract ABI: %w", err)
	}

	// 2. 解析Transfer事件
	transferData, err := s.parseTransferEvent(log, contractABI)
	if err != nil {
		return fmt.Errorf("failed to parse transfer event: %w", err)
	}

	// 3. 创建余额账本记录
	ledgerRecords, err := s.createBalanceLedgerRecords(ctx, transferData, config.NetworkID, log)
	if err != nil {
		return fmt.Errorf("failed to create balance ledger records: %w", err)
	}

	// 5. 批量保存账本记录
	if len(ledgerRecords) > 0 {
		if err := s.TokenBalanceLedgerRepository.CreateBatch(ledgerRecords); err != nil {
			return fmt.Errorf("failed to save balance ledger records: %w", err)
		}
		s.Logger.Infof("已保存 %d 条余额账本记录", len(ledgerRecords))
	}

	return nil
}

// processBurnEvent 处理销毁事件
func (s *LogParsingService) processBurnEvent(ctx context.Context, log types.Log, config *domain.LogParsingCfg) error {
	s.Logger.Debugf("处理销毁事件: Block=%d, TxHash=%s", log.BlockNumber, log.TxHash.Hex())

	// 1. 获取合约ABI
	contractABI, err := s.getContractABI(config.NetworkID, log.Address.Hex())
	if err != nil {
		return fmt.Errorf("failed to get contract ABI: %w", err)
	}

	// 2. 解析Burn事件
	burnData, err := s.parseBurnEvent(log, contractABI)
	if err != nil {
		return fmt.Errorf("failed to parse burn event: %w", err)
	}

	// 3. 创建余额账本记录（销毁事件只需要创建减少记录）
	ledgerRecord, err := s.createDecreaseLedgerRecord(
		ctx,
		config.NetworkID,
		log.Address.Hex(),
		burnData.From.Hex(),
		burnData.Amount,
		log,
	)
	if err != nil {
		return fmt.Errorf("failed to create burn ledger record: %w", err)
	}

	// 5. 保存账本记录
	if err := s.TokenBalanceLedgerRepository.CreateBatch([]*domain.TokenBalanceLedger{ledgerRecord}); err != nil {
		return fmt.Errorf("failed to save burn ledger record: %w", err)
	}

	s.Logger.Infof("已保存销毁事件余额账本记录: from=%s, amount=%s", burnData.From.Hex(), burnData.Amount.String())
	return nil
}

// updateLastSyncedBlocks 更新配置的最后同步区块
func (s *LogParsingService) updateLastSyncedBlocks(ctx context.Context, configs []*domain.LogParsingCfg, lastBlock uint64) error {
	for _, config := range configs {
		if config.LastSyncedBlock < lastBlock {
			config.LastSyncedBlock = lastBlock
			if err := s.LogParsingCfgRepository.Update(config); err != nil {
				s.Logger.Errorf("更新配置 %s 的最后同步区块失败: %v", config.ConfigName, err)
				return err
			}
		}
	}
	return nil
}

// updateLastSyncedBlockForEmptyLogs 当日志为空时更新所有配置的last_synced_block
func (s *LogParsingService) updateLastSyncedBlockForEmptyLogs(ctx context.Context, networkID int64, toBlock uint64) error {
	// 获取该网络的所有日志解析配置
	configs, err := s.LogParsingCfgRepository.FindByNetworkID(networkID)
	if err != nil {
		return fmt.Errorf("failed to get log parsing configs for network %d: %w", networkID, err)
	}

	// 更新所有配置的last_synced_block
	for _, config := range configs {
		// 只有当配置可以处理时才更新
		if config.CanProcess() {
			config.LastSyncedBlock = toBlock
			if err := s.LogParsingCfgRepository.Update(config); err != nil {
				s.Logger.Errorf("更新配置 %d 的last_synced_block失败: %v", config.ID, err)
				// 继续处理其他配置，不中断整个流程
			}
		}
	}

	s.Logger.Infof("已更新网络 %d 的所有可处理配置的last_synced_block到区块 %d", networkID, toBlock)
	return nil
}

// failBatchTask 标记批处理任务失败
func (s *LogParsingService) failBatchTask(ctx context.Context, batchTask *domain.BatchSyncStatus, errorMessage string) {
	s.Logger.Errorf("批处理任务失败: %s", errorMessage)
	batchTask.Fail(errorMessage)
	if err := s.BatchSyncStatusRepository.Update(batchTask); err != nil {
		s.Logger.Errorf("更新失败状态失败: %v", err)
	}
}

// isNetworkError 检查是否有错误（任何错误都会中断处理）
func (s *LogParsingService) isNetworkError(err error) bool {
	return err != nil
}

// TransferEventData Transfer事件数据结构
type TransferEventData struct {
	From   common.Address `json:"from"`
	To     common.Address `json:"to"`
	Amount *big.Int       `json:"amount"`
}

// BurnEventData Burn事件数据结构
type BurnEventData struct {
	From   common.Address `json:"from"`
	Amount *big.Int       `json:"amount"`
}

// getContractABI 获取合约ABI
func (s *LogParsingService) getContractABI(networkID int64, contractAddress string) (*abi.ABI, error) {
	// 从数据库获取合约ABI
	contractABIEntity, err := s.ContractABIRepository.FindByNetworkAndAddress(networkID, contractAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to find contract ABI: %w", err)
	}

	if contractABIEntity == nil {
		return nil, fmt.Errorf("contract ABI not found for address %s on network %d", contractAddress, networkID)
	}

	// 解析ABI JSON
	contractABI, err := abi.JSON(strings.NewReader(contractABIEntity.ABI))
	if err != nil {
		return nil, fmt.Errorf("failed to parse ABI JSON: %w", err)
	}

	return &contractABI, nil
}

// parseTransferEvent 解析Transfer事件
func (s *LogParsingService) parseTransferEvent(log types.Log, contractABI *abi.ABI) (*TransferEventData, error) {
	// 检查是否有足够的topics
	if len(log.Topics) < 3 {
		return nil, fmt.Errorf("insufficient topics for Transfer event, expected at least 3, got %d", len(log.Topics))
	}

	// Transfer事件的标准格式：
	// topic0: event signature (Transfer(address,address,uint256))
	// topic1: indexed from address
	// topic2: indexed to address
	// data: amount (非indexed)

	// 解析from和to地址（从topics中获取）
	from := common.BytesToAddress(log.Topics[1].Bytes())
	to := common.BytesToAddress(log.Topics[2].Bytes())

	// 解析amount（从data中获取）
	var amount *big.Int
	if len(log.Data) > 0 {
		// 尝试通过ABI解析data部分
		transferEvent, exists := contractABI.Events["Transfer"]
		if !exists {
			// 如果ABI中没有Transfer事件，使用默认解析
			amount = new(big.Int).SetBytes(log.Data)
		} else {
			// 使用ABI解析
			unpacked, err := transferEvent.Inputs.NonIndexed().Unpack(log.Data)
			if err != nil {
				return nil, fmt.Errorf("failed to unpack transfer event data: %w", err)
			}
			if len(unpacked) > 0 {
				if val, ok := unpacked[0].(*big.Int); ok {
					amount = val
				} else {
					return nil, fmt.Errorf("invalid amount type in transfer event")
				}
			}
		}
	}

	if amount == nil {
		amount = big.NewInt(0)
	}

	return &TransferEventData{
		From:   from,
		To:     to,
		Amount: amount,
	}, nil
}

// parseBurnEvent 解析Burn事件
func (s *LogParsingService) parseBurnEvent(log types.Log, contractABI *abi.ABI) (*BurnEventData, error) {
	// 检查是否有足够的topics
	if len(log.Topics) < 2 {
		return nil, fmt.Errorf("insufficient topics for Burn event, expected at least 2, got %d", len(log.Topics))
	}

	// Burn事件的标准格式：
	// topic0: event signature (Burn(address,uint256))
	// topic1: indexed from address
	// data: amount (非indexed)

	// 解析from地址（从topics中获取）
	from := common.BytesToAddress(log.Topics[1].Bytes())

	// 解析amount（从data中获取）
	var amount *big.Int
	if len(log.Data) > 0 {
		// 尝试通过ABI解析data部分
		burnEvent, exists := contractABI.Events["Burn"]
		if !exists {
			// 如果ABI中没有Burn事件，使用默认解析
			amount = new(big.Int).SetBytes(log.Data)
		} else {
			// 使用ABI解析
			unpacked, err := burnEvent.Inputs.NonIndexed().Unpack(log.Data)
			if err != nil {
				return nil, fmt.Errorf("failed to unpack burn event data: %w", err)
			}
			if len(unpacked) > 0 {
				if val, ok := unpacked[0].(*big.Int); ok {
					amount = val
				} else {
					return nil, fmt.Errorf("invalid amount type in burn event")
				}
			}
		}
	}

	if amount == nil {
		amount = big.NewInt(0)
	}

	return &BurnEventData{
		From:   from,
		Amount: amount,
	}, nil
}



// createBalanceLedgerRecords 创建余额账本记录
func (s *LogParsingService) createBalanceLedgerRecords(
	ctx context.Context,
	transferData *TransferEventData,
	networkID int64,
	log types.Log,
) ([]*domain.TokenBalanceLedger, error) {
	var records []*domain.TokenBalanceLedger
	tokenAddress := log.Address.Hex()

	// 零地址表示铸造或销毁
	zeroAddress := common.Address{}

	// 处理发送方（如果不是零地址，表示减少余额）
	if transferData.From != zeroAddress {
		fromRecord, err := s.createDecreaseLedgerRecord(
			ctx, networkID, tokenAddress, transferData.From.Hex(),
			transferData.Amount, log,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create from record: %w", err)
		}
		if fromRecord != nil {
			records = append(records, fromRecord)
		}
	}

	// 处理接收方（如果不是零地址，表示增加余额）
	if transferData.To != zeroAddress {
		toRecord, err := s.createIncreaseLedgerRecord(
			ctx, networkID, tokenAddress, transferData.To.Hex(),
			transferData.Amount, log,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create to record: %w", err)
		}
		if toRecord != nil {
			records = append(records, toRecord)
		}
	}

	return records, nil
}

// createDecreaseLedgerRecord 创建减少余额记录
func (s *LogParsingService) createDecreaseLedgerRecord(
	ctx context.Context,
	networkID int64,
	tokenAddress, accountAddress string,
	amount *big.Int,
	log types.Log,
) (*domain.TokenBalanceLedger, error) {
	// 获取当前余额
	currentBalance, err := s.getCurrentBalance(ctx, networkID, accountAddress, tokenAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get current balance: %w", err)
	}

	// 计算新余额
	newBalance := new(big.Int).Sub(currentBalance, amount)

	// 创建账本记录
	record := domain.NewTokenBalanceLedger(networkID, tokenAddress, accountAddress)
	record.SetDecrease(amount.String(), newBalance.String())
	record.SetTransactionInfo(log.TxHash.Hex(), int64(log.Index), log.BlockNumber)

	return record, nil
}

// createIncreaseLedgerRecord 创建增加余额记录
func (s *LogParsingService) createIncreaseLedgerRecord(
	ctx context.Context,
	networkID int64,
	tokenAddress, accountAddress string,
	amount *big.Int,
	log types.Log,
) (*domain.TokenBalanceLedger, error) {
	// 获取当前余额
	currentBalance, err := s.getCurrentBalance(ctx, networkID, accountAddress, tokenAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get current balance: %w", err)
	}

	// 计算新余额
	newBalance := new(big.Int).Add(currentBalance, amount)

	// 创建账本记录
	record := domain.NewTokenBalanceLedger(networkID, tokenAddress, accountAddress)
	record.SetIncrease(amount.String(), newBalance.String())
	record.SetTransactionInfo(log.TxHash.Hex(), int64(log.Index), log.BlockNumber)

	return record, nil
}

// getCurrentBalance 获取当前余额
func (s *LogParsingService) getCurrentBalance(ctx context.Context, networkID int64, accountAddress, tokenAddress string) (*big.Int, error) {
	// 获取最新的余额记录
	latestRecord, err := s.TokenBalanceLedgerRepository.GetLatestBalanceByAccountAndToken(networkID, accountAddress, tokenAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest balance record: %w", err)
	}

	if latestRecord == nil {
		// 如果没有记录，初始余额为0
		return big.NewInt(0), nil
	}

	// 解析余额字符串
	balance, ok := new(big.Int).SetString(latestRecord.BalanceAfter, 10)
	if !ok {
		s.Logger.Warnf("无法解析余额字符串: %s, 使用0作为默认值", latestRecord.BalanceAfter)
		return big.NewInt(0), nil
	}

	return balance, nil
}
