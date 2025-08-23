package blockchain

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/pkg/adaptive"
	"github.com/caryxiao/ddt-go/pkg/circuitbreaker"
	"github.com/caryxiao/ddt-go/pkg/ethclient"
	"github.com/caryxiao/ddt-go/pkg/kvstore"
	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/caryxiao/ddt-go/pkg/metrics"
)

type EventTimeBatchServiceDeps struct {
	Logger                       logger.Logger
	TokenBalanceLedgerRepository repositories.TokenBalanceLedgerRepository
	NetworkRepository            repositories.NetworkRepository
	EthClientManager             *ethclient.Manager
	KvStore                      kvstore.Store
	Metrics                      *metrics.EventTimeBatchMetrics
}

// EventTimeBatchService 事件时间批量更新服务
type EventTimeBatchService struct {
	logger                       logger.Logger
	tokenBalanceLedgerRepository repositories.TokenBalanceLedgerRepository
	networkRepository            repositories.NetworkRepository
	ethClientManager             *ethclient.Manager
	kvStore                      kvstore.Store // KV存储用于缓存区块时间
	batchSize                    int           // 批处理大小
	maxCacheSize                 int           // 最大缓存大小
	cacheKeyPrefix               string        // 缓存键前缀
	circuitBreaker               *circuitbreaker.CircuitBreaker
	metrics                      *metrics.EventTimeBatchMetrics
	batchOptimizer               *adaptive.BatchOptimizer
}

// NewEventTimeBatchService 创建事件时间批量更新服务
func NewEventTimeBatchService(deps *EventTimeBatchServiceDeps) *EventTimeBatchService {
	// 配置熔断器：5次失败后开启，30秒后尝试恢复
	cbConfig := circuitbreaker.Config{
		MaxFailures: 5,
		Timeout:     30 * time.Second,
		MaxRequests: 3,
	}
	
	// 配置动态批处理优化器：最小10，最大1000，目标处理时间2秒
	batchOptimizer := adaptive.NewBatchOptimizer(10, 1000, 2*time.Second)
	
	return &EventTimeBatchService{
		logger:                       deps.Logger,
		tokenBalanceLedgerRepository: deps.TokenBalanceLedgerRepository,
		networkRepository:            deps.NetworkRepository,
		ethClientManager:             deps.EthClientManager,
		kvStore:                      deps.KvStore,
		batchSize:                    1000,          // 默认批处理大小
		maxCacheSize:                 10000,         // 默认最大缓存大小
		cacheKeyPrefix:               "block_time:", // 缓存键前缀
		circuitBreaker:               circuitbreaker.New(cbConfig),
		metrics:                      deps.Metrics,
		batchOptimizer:               batchOptimizer,
	}
}

// ProcessEventTimeUpdates 处理事件时间批量更新
func (s *EventTimeBatchService) ProcessEventTimeUpdates(ctx context.Context, networkID int64) error {
	s.logger.Infof("开始处理事件时间批量更新, network_id: %d, circuit_breaker_state: %s", 
		networkID, s.circuitBreaker.GetState())

	// 检查熔断器状态
	if s.circuitBreaker.GetState() == circuitbreaker.StateOpen {
		s.logger.Warnf("熔断器开启，跳过事件时间更新, network_id: %d, failure_count: %d", 
			networkID, s.circuitBreaker.GetFailureCount())
		return fmt.Errorf("circuit breaker is open, skipping event time updates")
	}

	processedCount := 0
	for {
		// 使用熔断器保护批量处理
		hasMore := false
		err := s.circuitBreaker.Execute(func() error {
			return s.processBatch(ctx, networkID, &processedCount, &hasMore)
		})
		
		if err != nil {
			s.logger.Errorf("批量处理失败, network_id: %d, error: %v, circuit_breaker_state: %s", 
				networkID, err, s.circuitBreaker.GetState())
			
			// 记录失败指标
			s.metrics.RecordBatchFailed()
			
			// 如果是熔断器开启导致的错误，记录并返回
			if s.circuitBreaker.GetState() == circuitbreaker.StateOpen {
				s.metrics.RecordCircuitBreakerOpen()
				return fmt.Errorf("circuit breaker opened due to failures: %w", err)
			}
			
			return err
		}
		
		// 如果没有更多记录，退出循环
		if !hasMore {
			s.logger.Infof("事件时间批量更新完成, total_processed: %d", processedCount)
			break
		}

		// 检查上下文是否被取消
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// 短暂休息，避免过度占用资源
		time.Sleep(100 * time.Millisecond)
	}
	
	return nil
}

// GetMetrics 获取监控指标
func (s *EventTimeBatchService) GetMetrics() metrics.MetricsSnapshot {
	return s.metrics.GetMetrics()
}

// ResetMetrics 重置监控指标
func (s *EventTimeBatchService) ResetMetrics() {
	s.metrics.Reset()
}

// GetOptimizerStats 获取批处理优化器统计信息
func (s *EventTimeBatchService) GetOptimizerStats() adaptive.OptimizerStats {
	return s.batchOptimizer.GetStats()
}

// ResetOptimizer 重置批处理优化器
func (s *EventTimeBatchService) ResetOptimizer() {
	s.batchOptimizer.Reset()
}

// processBatch 处理单个批次
func (s *EventTimeBatchService) processBatch(ctx context.Context, networkID int64, processedCount *int, hasMore *bool) error {
	startTime := time.Now()
	
	// 获取动态调整的批次大小
	optimalBatchSize := s.batchOptimizer.GetOptimalBatchSize()
	
	// 查找没有event_time的记录
	records, err := s.tokenBalanceLedgerRepository.FindRecordsWithoutEventTime(networkID, optimalBatchSize)
	if err != nil {
		return fmt.Errorf("查找记录失败: %w", err)
	}

	if len(records) == 0 {
		s.logger.Infof("没有需要更新event_time的记录, processed_count: %d", *processedCount)
		*hasMore = false
		return nil // 正常结束，不是错误
	}
	
	*hasMore = true
	recordCount := int64(len(records))

	// 收集所有需要查询的区块号
	blockNumbers := s.collectUniqueBlockNumbers(records)
	s.logger.Infof("收集到需要查询的区块, block_count: %d, record_count: %d", len(blockNumbers), len(records))

	// 批量查询区块时间
	blockTimeMap, err := s.batchQueryBlockTimes(ctx, networkID, blockNumbers)
	if err != nil {
		return fmt.Errorf("批量查询区块时间失败: %w", err)
	}

	// 批量更新event_time
	err = s.tokenBalanceLedgerRepository.BatchUpdateEventTime(blockTimeMap)
	if err != nil {
		return fmt.Errorf("批量更新event_time失败: %w", err)
	}

	*processedCount += len(records)
	processingTime := time.Since(startTime)
	
	// 记录成功处理的指标
	s.metrics.RecordBatchProcessed(recordCount, processingTime)
	
	// 记录处理时间到批处理优化器
	s.batchOptimizer.RecordProcessingTime(processingTime, len(records))
	
	s.logger.Infof("成功更新 %d 条记录的event_time, total_processed: %d, processing_time: %v, optimal_batch_size: %d", 
		len(records), *processedCount, processingTime, optimalBatchSize)
	return nil
}

// collectUniqueBlockNumbers 收集唯一的区块号
func (s *EventTimeBatchService) collectUniqueBlockNumbers(records []*domain.TokenBalanceLedger) []uint64 {
	blockNumberSet := make(map[uint64]bool)
	for _, record := range records {
		blockNumberSet[record.BlockNumber] = true
	}

	blockNumbers := make([]uint64, 0, len(blockNumberSet))
	for blockNumber := range blockNumberSet {
		blockNumbers = append(blockNumbers, blockNumber)
	}

	return blockNumbers
}

// batchQueryBlockTimes 批量查询区块时间
func (s *EventTimeBatchService) batchQueryBlockTimes(ctx context.Context, networkID int64, blockNumbers []uint64) (map[uint64]time.Time, error) {
	// 获取网络信息（带缓存）
	network, err := s.getNetworkWithCache(ctx, networkID)
	if err != nil {
		return nil, fmt.Errorf("获取网络信息失败, networkID: %d, error: %v", networkID, err)
	}

	// 将 NativeChainID 从 string 转换为 int64
	chainID, err := strconv.ParseInt(network.NativeChainID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("网络 %s 的链ID格式无效: %s, error: %v", network.Name, network.NativeChainID, err)
	}

	// 使用 NativeChainID 获取以太坊客户端
	ethClient, err := s.ethClientManager.GetClient(chainID)
	if err != nil {
		return nil, fmt.Errorf("网络 %s (ChainID: %d) 的以太坊客户端不存在", network.Name, chainID)
	}

	blockTimeMap := make(map[uint64]time.Time)
	var missingBlocks []uint64

	// 首先检查kvstore缓存
	for _, blockNumber := range blockNumbers {
		cacheKey := s.cacheKeyPrefix + strconv.FormatUint(blockNumber, 10)
		var blockTime time.Time
		found, err := s.kvStore.Read(ctx, cacheKey, &blockTime)
		if err == nil && found {
			blockTimeMap[blockNumber] = blockTime
		} else {
			missingBlocks = append(missingBlocks, blockNumber)
		}
	}

	s.logger.Infof("缓存命中情况, cached_blocks: %d, missing_blocks: %d", len(blockNumbers)-len(missingBlocks), len(missingBlocks))

	// 批量查询缺失的区块时间
	if len(missingBlocks) > 0 {
		newBlockTimes, err := s.queryBlockTimesFromChain(ctx, ethClient, missingBlocks)
		if err != nil {
			return nil, err
		}

		// 更新缓存和结果
		for blockNumber, blockTime := range newBlockTimes {
			blockTimeMap[blockNumber] = blockTime
			cacheKey := s.cacheKeyPrefix + strconv.FormatUint(blockNumber, 10)
			// 设置24小时TTL
			if err := s.kvStore.Write(ctx, cacheKey, blockTime, 24*time.Hour); err != nil {
				s.logger.Warnf("缓存区块时间失败, block: %d, error: %v", blockNumber, err)
			}
		}
	}

	return blockTimeMap, nil
}

// queryBlockTimesFromChain 从区块链查询区块时间
func (s *EventTimeBatchService) queryBlockTimesFromChain(ctx context.Context, ethClient ethclient.EthClient, blockNumbers []uint64) (map[uint64]time.Time, error) {
	blockTimeMap := make(map[uint64]time.Time)
	errorCount := 0
	maxErrors := 10 // 最大允许错误数

	for _, blockNumber := range blockNumbers {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		block, err := ethClient.GetBlockByNumber(ctx, blockNumber)
		if err != nil {
			errorCount++
			s.logger.Errorf("查询区块失败, block_number: %d, error: %v", blockNumber, err)
			if errorCount >= maxErrors {
				return nil, fmt.Errorf("查询区块时间失败次数过多，已达到最大错误数 %d", maxErrors)
			}
			continue
		}

		blockTimeMap[blockNumber] = time.Unix(int64(block.Time()), 0)

		// 添加小延迟，避免过于频繁的请求
		time.Sleep(10 * time.Millisecond)
	}

	s.logger.Infof("从区块链查询区块时间完成, success_count: %d, error_count: %d", len(blockTimeMap), errorCount)
	return blockTimeMap, nil
}

// getNetworkWithCache 获取网络信息（带缓存）
func (s *EventTimeBatchService) getNetworkWithCache(ctx context.Context, networkID int64) (*domain.Network, error) {
	// 构建网络缓存键
	networkCacheKey := fmt.Sprintf("network:%d", networkID)

	// 尝试从缓存获取
	var network domain.Network
	found, err := s.kvStore.Read(ctx, networkCacheKey, &network)
	if err == nil && found {
		s.logger.Debugf("网络信息缓存命中, networkID: %d", networkID)
		return &network, nil
	}

	// 缓存未命中，从数据库查询
	networkPtr, err := s.networkRepository.GetByID(uint(networkID))
	if err != nil {
		return nil, fmt.Errorf("查询网络信息失败, networkID: %d, error: %v", networkID, err)
	}
	if networkPtr == nil {
		return nil, fmt.Errorf("网络不存在, networkID: %d", networkID)
	}

	// 写入缓存，设置1小时TTL（网络配置变更频率较低）
	if err := s.kvStore.Write(ctx, networkCacheKey, *networkPtr, time.Hour); err != nil {
		s.logger.Warnf("缓存网络信息失败, networkID: %d, error: %v", networkID, err)
	}

	s.logger.Debugf("网络信息从数据库查询并缓存, networkID: %d, name: %s, chainID: %s", networkID, networkPtr.Name, networkPtr.NativeChainID)
	return networkPtr, nil
}

// GetCacheStats 获取缓存统计信息
func (s *EventTimeBatchService) GetCacheStats() map[string]interface{} {
	return map[string]interface{}{
		"batch_size":       s.batchSize,
		"max_cache_size":   s.maxCacheSize,
		"cache_key_prefix": s.cacheKeyPrefix,
	}
}
