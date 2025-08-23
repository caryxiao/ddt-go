package ethclient

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// BlockNumberHelper 区块号辅助工具
type BlockNumberHelper struct {
	client EthClient
}

// NewBlockNumberHelper 创建区块号辅助工具
func NewBlockNumberHelper(client EthClient) *BlockNumberHelper {
	return &BlockNumberHelper{client: client}
}

// GetCurrentMaxBlockID 获取当前最大区块ID（最新区块号）
func (h *BlockNumberHelper) GetCurrentMaxBlockID(ctx context.Context) (uint64, error) {
	return h.client.GetLatestBlockNumber(ctx)
}

// GetBlockRange 获取安全的区块范围
func (h *BlockNumberHelper) GetBlockRange(ctx context.Context, fromBlock uint64, maxRange int) (uint64, uint64, error) {
	latestBlock, err := h.client.GetLatestBlockNumber(ctx)
	if err != nil {
		return 0, 0, err
	}

	// 确保起始区块不超过最新区块
	if fromBlock > latestBlock {
		return 0, 0, fmt.Errorf("from block %d exceeds latest block %d", fromBlock, latestBlock)
	}

	// 计算结束区块
	toBlock := fromBlock + uint64(maxRange) - 1
	if toBlock > latestBlock {
		toBlock = latestBlock
	}

	return fromBlock, toBlock, nil
}

// LogQueryBuilder 日志查询构建器
type LogQueryBuilder struct {
	query *LogQuery
}

// NewLogQueryBuilder 创建日志查询构建器
func NewLogQueryBuilder() *LogQueryBuilder {
	return &LogQueryBuilder{
		query: NewLogQuery(),
	}
}

// FromJSON 从JSON配置创建查询
func (b *LogQueryBuilder) FromJSON(jsonStr string) (*LogQueryBuilder, error) {
	var config struct {
		FromBlock uint64   `json:"from_block"`
		ToBlock   uint64   `json:"to_block"`
		Addresses []string `json:"addresses"`
		Topics    []string `json:"topics"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &config); err != nil {
		return nil, err
	}

	b.query.WithBlockRange(config.FromBlock, config.ToBlock)
	b.query.WithAddresses(config.Addresses...)
	b.query.WithTopics(config.Topics...)

	return b, nil
}

// FromFilterConfig 从过滤配置创建查询
func (b *LogQueryBuilder) FromFilterConfig(filterConfig string, fromBlock, toBlock uint64) (*LogQueryBuilder, error) {
	var config struct {
		Addresses []string `json:"addresses"`
		Topics    []string `json:"topics"`
	}

	if err := json.Unmarshal([]byte(filterConfig), &config); err != nil {
		return nil, err
	}

	b.query.WithBlockRange(fromBlock, toBlock)
	b.query.WithAddresses(config.Addresses...)
	b.query.WithTopics(config.Topics...)

	return b, nil
}

// Build 构建查询
func (b *LogQueryBuilder) Build() LogQuery {
	return *b.query
}

// LogProcessor 日志处理器
type LogProcessor struct {
	client EthClient
}

// NewLogProcessor 创建日志处理器
func NewLogProcessor(client EthClient) *LogProcessor {
	return &LogProcessor{client: client}
}

// ProcessLogs 处理日志查询结果
func (p *LogProcessor) ProcessLogs(logs []types.Log) []LogResult {
	results := make([]LogResult, len(logs))
	for i, log := range logs {
		results[i] = FromEthLog(log)
	}
	return results
}

// GetLogsWithProcessing 查询并处理日志
func (p *LogProcessor) GetLogsWithProcessing(ctx context.Context, query LogQuery) ([]LogResult, error) {
	logs, err := p.client.GetLogs(ctx, query)
	if err != nil {
		return nil, err
	}
	return p.ProcessLogs(logs), nil
}

// BatchLogProcessor 批量日志处理器
type BatchLogProcessor struct {
	client EthClient
	helper *BlockNumberHelper
}

// NewBatchLogProcessor 创建批量日志处理器
func NewBatchLogProcessor(client EthClient) *BatchLogProcessor {
	return &BatchLogProcessor{
		client: client,
		helper: NewBlockNumberHelper(client),
	}
}

// ProcessInBatches 分批处理大范围区块的日志查询
func (p *BatchLogProcessor) ProcessInBatches(ctx context.Context, filterConfig string, fromBlock, toBlock uint64, batchSize int) ([]LogResult, error) {
	var allResults []LogResult

	for currentBlock := fromBlock; currentBlock <= toBlock; currentBlock += uint64(batchSize) {
		batchEndBlock := currentBlock + uint64(batchSize) - 1
		if batchEndBlock > toBlock {
			batchEndBlock = toBlock
		}

		// 构建查询
		builder := NewLogQueryBuilder()
		query, err := builder.FromFilterConfig(filterConfig, currentBlock, batchEndBlock)
		if err != nil {
			return nil, fmt.Errorf("failed to build query for blocks %d-%d: %w", currentBlock, batchEndBlock, err)
		}

		// 执行查询
		processor := NewLogProcessor(p.client)
		results, err := processor.GetLogsWithProcessing(ctx, query.Build())
		if err != nil {
			return nil, fmt.Errorf("failed to get logs for blocks %d-%d: %w", currentBlock, batchEndBlock, err)
		}

		allResults = append(allResults, results...)
	}

	return allResults, nil
}

// Utility functions

// ParseBlockNumber 解析区块号
func ParseBlockNumber(s string) (uint64, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "latest" {
		return 0, fmt.Errorf("use GetLatestBlockNumber for latest block")
	}

	if strings.HasPrefix(s, "0x") {
		// 十六进制
		i, err := strconv.ParseUint(s[2:], 16, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid hex block number: %s", s)
		}
		return i, nil
	}

	// 十进制
	i, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid decimal block number: %s", s)
	}
	return i, nil
}

// ValidateAddress 验证地址
func ValidateAddress(addr string) error {
	if !common.IsHexAddress(addr) {
		return fmt.Errorf("invalid address: %s", addr)
	}
	return nil
}

// ValidateTopicHash 验证主题哈希
func ValidateTopicHash(topic string) error {
	if len(topic) != 66 || !strings.HasPrefix(topic, "0x") {
		return fmt.Errorf("invalid topic hash: %s", topic)
	}
	return nil
}

// FormatBlockInfo 格式化区块信息
func FormatBlockInfo(block *types.Block) BlockInfo {
	return BlockInfo{
		Number:    block.NumberU64(),
		Hash:      block.Hash(),
		Timestamp: block.Time(),
		TxCount:   len(block.Transactions()),
	}
}

// SafeBigIntToUint64 安全地将 big.Int 转换为 uint64
func SafeBigIntToUint64(b *big.Int) (uint64, error) {
	if b == nil {
		return 0, fmt.Errorf("nil big.Int")
	}
	if !b.IsUint64() {
		return 0, fmt.Errorf("big.Int too large for uint64: %s", b.String())
	}
	return b.Uint64(), nil
}
