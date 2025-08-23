package adaptive

import (
	"sync"
	"time"
)

// BatchOptimizer 动态批处理优化器
type BatchOptimizer struct {
	mu                    sync.RWMutex
	minBatchSize          int
	maxBatchSize          int
	currentBatchSize      int
	targetProcessingTime  time.Duration
	recentProcessingTimes []time.Duration
	adjustmentFactor      float64
}

// NewBatchOptimizer 创建新的批处理优化器
func NewBatchOptimizer(minSize, maxSize int, targetTime time.Duration) *BatchOptimizer {
	return &BatchOptimizer{
		minBatchSize:          minSize,
		maxBatchSize:          maxSize,
		currentBatchSize:      minSize,
		targetProcessingTime:  targetTime,
		recentProcessingTimes: make([]time.Duration, 0, 10),
		adjustmentFactor:      0.1, // 10%的调整幅度
	}
}

// GetOptimalBatchSize 获取当前最优批次大小
func (bo *BatchOptimizer) GetOptimalBatchSize() int {
	bo.mu.RLock()
	defer bo.mu.RUnlock()
	return bo.currentBatchSize
}

// RecordProcessingTime 记录处理时间并调整批次大小
func (bo *BatchOptimizer) RecordProcessingTime(processingTime time.Duration, recordCount int) {
	bo.mu.Lock()
	defer bo.mu.Unlock()
	
	// 记录最近的处理时间
	bo.recentProcessingTimes = append(bo.recentProcessingTimes, processingTime)
	if len(bo.recentProcessingTimes) > 10 {
		bo.recentProcessingTimes = bo.recentProcessingTimes[1:]
	}
	
	// 如果有足够的数据点，进行调整
	if len(bo.recentProcessingTimes) >= 3 {
		bo.adjustBatchSize()
	}
}

// adjustBatchSize 根据最近的处理时间调整批次大小
func (bo *BatchOptimizer) adjustBatchSize() {
	// 计算平均处理时间
	var totalTime time.Duration
	for _, pt := range bo.recentProcessingTimes {
		totalTime += pt
	}
	avgTime := totalTime / time.Duration(len(bo.recentProcessingTimes))
	
	// 根据平均时间与目标时间的比较调整批次大小
	if avgTime > bo.targetProcessingTime {
		// 处理时间过长，减少批次大小
		reduction := float64(bo.currentBatchSize) * bo.adjustmentFactor
		newSize := bo.currentBatchSize - int(reduction)
		if newSize < bo.minBatchSize {
			newSize = bo.minBatchSize
		}
		bo.currentBatchSize = newSize
	} else if avgTime < bo.targetProcessingTime/2 {
		// 处理时间过短，增加批次大小
		increase := float64(bo.currentBatchSize) * bo.adjustmentFactor
		newSize := bo.currentBatchSize + int(increase)
		if newSize > bo.maxBatchSize {
			newSize = bo.maxBatchSize
		}
		bo.currentBatchSize = newSize
	}
}

// GetStats 获取优化器统计信息
func (bo *BatchOptimizer) GetStats() OptimizerStats {
	bo.mu.RLock()
	defer bo.mu.RUnlock()
	
	var avgTime time.Duration
	if len(bo.recentProcessingTimes) > 0 {
		var total time.Duration
		for _, pt := range bo.recentProcessingTimes {
			total += pt
		}
		avgTime = total / time.Duration(len(bo.recentProcessingTimes))
	}
	
	return OptimizerStats{
		CurrentBatchSize:      bo.currentBatchSize,
		MinBatchSize:          bo.minBatchSize,
		MaxBatchSize:          bo.maxBatchSize,
		TargetProcessingTime:  bo.targetProcessingTime,
		AverageProcessingTime: avgTime,
		SampleCount:           len(bo.recentProcessingTimes),
	}
}

// OptimizerStats 优化器统计信息
type OptimizerStats struct {
	CurrentBatchSize      int           `json:"current_batch_size"`
	MinBatchSize          int           `json:"min_batch_size"`
	MaxBatchSize          int           `json:"max_batch_size"`
	TargetProcessingTime  time.Duration `json:"target_processing_time"`
	AverageProcessingTime time.Duration `json:"average_processing_time"`
	SampleCount           int           `json:"sample_count"`
}

// Reset 重置优化器状态
func (bo *BatchOptimizer) Reset() {
	bo.mu.Lock()
	defer bo.mu.Unlock()
	
	bo.currentBatchSize = bo.minBatchSize
	bo.recentProcessingTimes = bo.recentProcessingTimes[:0]
}