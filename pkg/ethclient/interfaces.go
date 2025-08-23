package ethclient

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// EthClient 以太坊客户端接口
type EthClient interface {
	// 区块查询接口
	BlockNumberClient
	// 日志查询接口
	LogClient
	// 连接管理接口
	ConnectionClient
}

// BlockNumberClient 区块号查询接口
type BlockNumberClient interface {
	// GetLatestBlockNumber 获取最新区块号
	GetLatestBlockNumber(ctx context.Context) (uint64, error)

	// GetBlockByNumber 根据区块号获取区块
	GetBlockByNumber(ctx context.Context, blockNumber uint64) (*types.Block, error)

	// GetBlockByHash 根据区块哈希获取区块
	GetBlockByHash(ctx context.Context, blockHash common.Hash) (*types.Block, error)
}

// LogClient 日志查询接口
type LogClient interface {
	// GetLogs 查询日志
	GetLogs(ctx context.Context, query LogQuery) ([]types.Log, error)

	// GetLogsInBatch 批量查询日志
	GetLogsInBatch(ctx context.Context, queries []LogQuery) ([][]types.Log, error)
}

// ConnectionClient 连接管理接口
type ConnectionClient interface {
	// IsConnected 检查连接状态
	IsConnected(ctx context.Context) bool

	// GetChainID 获取链ID
	GetChainID(ctx context.Context) (*big.Int, error)

	// Close 关闭连接
	Close() error
}

// LogQuery 日志查询参数
type LogQuery struct {
	FromBlock *big.Int         `json:"from_block"` // 起始区块
	ToBlock   *big.Int         `json:"to_block"`   // 结束区块
	Addresses []common.Address `json:"addresses"`  // 合约地址列表
	Topics    [][]common.Hash  `json:"topics"`     // 主题列表
}

// NewLogQuery 创建新的日志查询
func NewLogQuery() *LogQuery {
	return &LogQuery{
		Addresses: make([]common.Address, 0),
		Topics:    make([][]common.Hash, 0),
	}
}

// WithBlockRange 设置区块范围
func (q *LogQuery) WithBlockRange(from, to uint64) *LogQuery {
	q.FromBlock = big.NewInt(int64(from))
	q.ToBlock = big.NewInt(int64(to))
	return q
}

// WithAddresses 设置合约地址
func (q *LogQuery) WithAddresses(addresses ...string) *LogQuery {
	for _, addr := range addresses {
		if common.IsHexAddress(addr) {
			q.Addresses = append(q.Addresses, common.HexToAddress(addr))
		}
	}
	return q
}

// WithTopics 设置主题 - 每次调用添加一个topic位置
// 对于需要在同一位置设置多个可选topic的情况，请使用WithTopicAlternatives
func (q *LogQuery) WithTopics(topics ...string) *LogQuery {
	for _, topic := range topics {
		if topic != "" {
			// 每个topic作为一个独立的位置添加
			q.Topics = append(q.Topics, []common.Hash{common.HexToHash(topic)})
		}
	}
	return q
}

// WithTopicAlternatives 在指定位置设置多个可选的topic
func (q *LogQuery) WithTopicAlternatives(position int, topics ...string) *LogQuery {
	if len(topics) == 0 {
		return q
	}
	
	// 确保Topics数组有足够的长度
	for len(q.Topics) <= position {
		q.Topics = append(q.Topics, []common.Hash{})
	}
	
	// 设置指定位置的topic alternatives
	topicHashes := make([]common.Hash, 0, len(topics))
	for _, topic := range topics {
		if topic != "" {
			topicHashes = append(topicHashes, common.HexToHash(topic))
		}
	}
	q.Topics[position] = topicHashes
	return q
}

// WithTopicMatrix 直接设置完整的topics矩阵
func (q *LogQuery) WithTopicMatrix(topicMatrix [][]string) *LogQuery {
	q.Topics = make([][]common.Hash, 0, len(topicMatrix))
	for _, topicRow := range topicMatrix {
		topicHashes := make([]common.Hash, 0, len(topicRow))
		for _, topic := range topicRow {
			if topic != "" {
				topicHashes = append(topicHashes, common.HexToHash(topic))
			}
		}
		q.Topics = append(q.Topics, topicHashes)
	}
	return q
}

// BlockInfo 区块信息
type BlockInfo struct {
	Number    uint64      `json:"number"`    // 区块号
	Hash      common.Hash `json:"hash"`      // 区块哈希
	Timestamp uint64      `json:"timestamp"` // 时间戳
	TxCount   int         `json:"tx_count"`  // 交易数量
}

// LogResult 日志查询结果
type LogResult struct {
	BlockNumber uint64         `json:"block_number"` // 区块号
	BlockHash   common.Hash    `json:"block_hash"`   // 区块哈希
	TxHash      common.Hash    `json:"tx_hash"`      // 交易哈希
	TxIndex     uint           `json:"tx_index"`     // 交易索引
	LogIndex    uint           `json:"log_index"`    // 日志索引
	Address     common.Address `json:"address"`      // 合约地址
	Topics      []common.Hash  `json:"topics"`       // 主题列表
	Data        []byte         `json:"data"`         // 数据
	Removed     bool           `json:"removed"`      // 是否被移除
}

// FromEthLog 从以太坊日志转换
func FromEthLog(log types.Log) LogResult {
	return LogResult{
		BlockNumber: log.BlockNumber,
		BlockHash:   log.BlockHash,
		TxHash:      log.TxHash,
		TxIndex:     log.TxIndex,
		LogIndex:    log.Index,
		Address:     log.Address,
		Topics:      log.Topics,
		Data:        log.Data,
		Removed:     log.Removed,
	}
}
