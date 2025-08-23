package metrics

import (
	"sync"
	"time"
)

// EventTimeBatchMetrics 事件时间批处理监控指标
type EventTimeBatchMetrics struct {
	mu                    sync.RWMutex
	TotalBatchesProcessed int64
	TotalRecordsProcessed int64
	FailedBatches         int64
	CircuitBreakerOpens   int64
	AverageProcessingTime time.Duration
	LastProcessingTime    time.Time
	processingTimes       []time.Duration
}

// NewEventTimeBatchMetrics 创建新的监控指标实例
func NewEventTimeBatchMetrics() *EventTimeBatchMetrics {
	return &EventTimeBatchMetrics{
		processingTimes: make([]time.Duration, 0, 100), // 保留最近100次的处理时间
	}
}

// RecordBatchProcessed 记录批次处理完成
func (m *EventTimeBatchMetrics) RecordBatchProcessed(recordCount int64, processingTime time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.TotalBatchesProcessed++
	m.TotalRecordsProcessed += recordCount
	m.LastProcessingTime = time.Now()
	
	// 记录处理时间
	m.processingTimes = append(m.processingTimes, processingTime)
	if len(m.processingTimes) > 100 {
		m.processingTimes = m.processingTimes[1:] // 保持最近100次记录
	}
	
	// 计算平均处理时间
	var total time.Duration
	for _, pt := range m.processingTimes {
		total += pt
	}
	m.AverageProcessingTime = total / time.Duration(len(m.processingTimes))
}

// RecordBatchFailed 记录批次处理失败
func (m *EventTimeBatchMetrics) RecordBatchFailed() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.FailedBatches++
}

// RecordCircuitBreakerOpen 记录熔断器开启
func (m *EventTimeBatchMetrics) RecordCircuitBreakerOpen() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.CircuitBreakerOpens++
}

// GetMetrics 获取当前指标快照
func (m *EventTimeBatchMetrics) GetMetrics() MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	return MetricsSnapshot{
		TotalBatchesProcessed: m.TotalBatchesProcessed,
		TotalRecordsProcessed: m.TotalRecordsProcessed,
		FailedBatches:         m.FailedBatches,
		CircuitBreakerOpens:   m.CircuitBreakerOpens,
		AverageProcessingTime: m.AverageProcessingTime,
		LastProcessingTime:    m.LastProcessingTime,
		SuccessRate:           m.calculateSuccessRate(),
	}
}

// calculateSuccessRate 计算成功率
func (m *EventTimeBatchMetrics) calculateSuccessRate() float64 {
	if m.TotalBatchesProcessed == 0 {
		return 0.0
	}
	successful := m.TotalBatchesProcessed - m.FailedBatches
	return float64(successful) / float64(m.TotalBatchesProcessed) * 100
}

// MetricsSnapshot 指标快照
type MetricsSnapshot struct {
	TotalBatchesProcessed int64         `json:"total_batches_processed"`
	TotalRecordsProcessed int64         `json:"total_records_processed"`
	FailedBatches         int64         `json:"failed_batches"`
	CircuitBreakerOpens   int64         `json:"circuit_breaker_opens"`
	AverageProcessingTime time.Duration `json:"average_processing_time"`
	LastProcessingTime    time.Time     `json:"last_processing_time"`
	SuccessRate           float64       `json:"success_rate"`
}

// Reset 重置所有指标
func (m *EventTimeBatchMetrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.TotalBatchesProcessed = 0
	m.TotalRecordsProcessed = 0
	m.FailedBatches = 0
	m.CircuitBreakerOpens = 0
	m.AverageProcessingTime = 0
	m.LastProcessingTime = time.Time{}
	m.processingTimes = m.processingTimes[:0]
}