package ethclient

import (
	"context"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"

	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

// LoggingRoundTripper 实现了 http.RoundTripper 接口，用于记录HTTP请求和响应
type LoggingRoundTripper struct {
	Transport http.RoundTripper
	Logger    *zap_impl.ZapLogger
}

// RoundTrip 实现 http.RoundTripper 接口
func (l *LoggingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// 1. 记录请求信息
	start := time.Now()
	
	// 读取并记录请求体（JSON-RPC 内容）
	var requestBody []byte
	if req.Body != nil {
		requestBody, _ = io.ReadAll(req.Body)
		req.Body.Close()
		// 重新设置 Body，因为我们已经读取了它
		req.Body = io.NopCloser(strings.NewReader(string(requestBody)))
	}

	if l.Logger != nil {
		l.Logger.Debugf(">>> ETH RPC REQUEST >>>")
		l.Logger.Debugf("URL: %s", req.URL.String())
		l.Logger.Debugf("Method: %s", req.Method)
		l.Logger.Debugf("Headers: %v", req.Header)
		if len(requestBody) > 0 {
			l.Logger.Debugf("Body: %s", string(requestBody))
		}
	}

	// 2. 执行实际的请求
	resp, err := l.Transport.RoundTrip(req)
	if err != nil {
		if l.Logger != nil {
			l.Logger.Errorf("ETH RPC Request error: %v", err)
		}
		return nil, err
	}

	// 3. 记录响应信息
	var responseBody []byte
	if resp.Body != nil {
		responseBody, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
		// 重新设置 Body
		resp.Body = io.NopCloser(strings.NewReader(string(responseBody)))
	}

	if l.Logger != nil {
		l.Logger.Debugf("<<< ETH RPC RESPONSE <<<")
		l.Logger.Debugf("Status: %s", resp.Status)
		l.Logger.Debugf("Duration: %v", time.Since(start))
		l.Logger.Debugf("Headers: %v", resp.Header)
		if len(responseBody) > 0 {
			l.Logger.Debugf("Body: %s", string(responseBody))
		}
		l.Logger.Debugf("=========================================")
	}

	return resp, nil
}

// client 以太坊客户端实现
type client struct {
	config    *Config
	rpcClient *rpc.Client
	ethClient *ethclient.Client
	chainID   *big.Int
	logger    *zap_impl.ZapLogger
	mu        sync.RWMutex
	closed    bool
}

// NewClient 创建新的以太坊客户端
func NewClient(config *Config) (EthClient, error) {
	if err := config.Validate(); err != nil {
		return nil, WrapError("NewClient", err)
	}

	c := &client{
		config: config,
		logger: zap_impl.GetGlobalLogger(),
	}

	if err := c.connect(); err != nil {
		return nil, WrapError("NewClient", err)
	}

	return c, nil
}

// NewClientWithLogger 创建新的以太坊客户端，支持注入logger
func NewClientWithLogger(config *Config, logger *zap_impl.ZapLogger) (EthClient, error) {
	if err := config.Validate(); err != nil {
		return nil, WrapError("NewClientWithLogger", err)
	}

	c := &client{
		config: config,
		logger: logger,
	}

	if err := c.connect(); err != nil {
		return nil, WrapError("NewClientWithLogger", err)
	}

	return c, nil
}

// connect 建立连接
func (c *client) connect() error {
	ctx, cancel := context.WithTimeout(context.Background(), c.config.DialTimeout)
	defer cancel()

	// 创建带有日志记录的HTTP客户端
	httpClient := &http.Client{
		Transport: &LoggingRoundTripper{
			Transport: http.DefaultTransport,
			Logger:    c.logger,
		},
		Timeout: c.config.RequestTimeout,
	}

	// 建立 RPC 连接，使用自定义HTTP客户端
	rpcClient, err := rpc.DialHTTPWithClient(c.config.RpcURL, httpClient)
	if err != nil {
		return WrapError("connect", err)
	}

	c.rpcClient = rpcClient
	c.ethClient = ethclient.NewClient(rpcClient)

	// 验证链ID
	chainID, err := c.ethClient.ChainID(ctx)
	if err != nil {
		c.Close()
		return WrapError("connect", err)
	}

	if chainID.Int64() != c.config.ChainID {
		c.Close()
		return NewEthClientError("connect", ErrInvalidChainID,
			fmt.Sprintf("expected chain ID %d, got %d", c.config.ChainID, chainID.Int64()))
	}

	c.chainID = chainID
	return nil
}

// GetLatestBlockNumber 获取最新区块号
func (c *client) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return 0, ErrClientClosed
	}

	// 记录请求日志
	logger := zap_impl.GetGlobalLogger()
	if logger != nil {
		logger.Debugf("[ETH_CLIENT] GetLatestBlockNumber请求")
	}

	// 使用重试机制
	return c.withRetry(ctx, func() (uint64, error) {
		requestCtx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
		defer cancel()

		start := time.Now()
		blockNumber, err := c.ethClient.BlockNumber(requestCtx)
		duration := time.Since(start)

		if err != nil {
			if logger != nil {
				logger.Errorf("[ETH_CLIENT] BlockNumber失败 - 耗时: %v, 错误: %v", duration, err)
			}
			return 0, WrapError("GetLatestBlockNumber", err)
		}

		if logger != nil {
			logger.Infof("[ETH_CLIENT] GetLatestBlockNumber成功 - 耗时: %v, 区块号: %d", duration, blockNumber)
		}
		return blockNumber, nil
	})
}

// GetBlockByNumber 根据区块号获取区块
func (c *client) GetBlockByNumber(ctx context.Context, blockNumber uint64) (*types.Block, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrClientClosed
	}

	// 记录请求日志
	logger := zap_impl.GetGlobalLogger()
	if logger != nil {
		logger.Debugf("[ETH_CLIENT] GetBlockByNumber请求 - 区块号: %d", blockNumber)
	}

	return c.withRetryBlock(ctx, func() (*types.Block, error) {
		requestCtx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
		defer cancel()

		start := time.Now()
		
		// 对于Base网络，先尝试使用标准方法，如果失败则使用原始RPC调用
		block, err := c.ethClient.BlockByNumber(requestCtx, big.NewInt(int64(blockNumber)))
		if err != nil {
			// 如果是"transaction type not supported"错误，使用原始RPC调用
			if strings.Contains(err.Error(), "transaction type not supported") {
				if logger != nil {
					logger.Debugf("[ETH_CLIENT] BlockByNumber遇到交易类型不支持错误，切换到原始RPC调用 - 区块号: %d", blockNumber)
				}
				
				// 使用原始RPC调用获取区块头信息
				var blockHeader map[string]interface{}
				err = c.rpcClient.CallContext(requestCtx, &blockHeader, "eth_getBlockByNumber", hexutil.EncodeBig(big.NewInt(int64(blockNumber))), false)
				if err != nil {
					duration := time.Since(start)
					if logger != nil {
						logger.Errorf("[ETH_CLIENT] eth_getBlockByNumber RPC调用失败 - 区块号: %d, 耗时: %v, 错误: %v", blockNumber, duration, err)
					}
					return nil, WrapError("GetBlockByNumber", err)
				}
				
				// 从区块头信息中提取时间戳
				timestampHex, ok := blockHeader["timestamp"].(string)
				if !ok {
					duration := time.Since(start)
					if logger != nil {
						logger.Errorf("[ETH_CLIENT] 无法从区块头获取时间戳 - 区块号: %d, 耗时: %v", blockNumber, duration)
					}
					return nil, WrapError("GetBlockByNumber", fmt.Errorf("failed to get timestamp from block header"))
				}
				
				// 解析时间戳
				timestamp, err := hexutil.DecodeUint64(timestampHex)
				if err != nil {
					duration := time.Since(start)
					if logger != nil {
						logger.Errorf("[ETH_CLIENT] 解析时间戳失败 - 区块号: %d, 耗时: %v, 错误: %v", blockNumber, duration, err)
					}
					return nil, WrapError("GetBlockByNumber", fmt.Errorf("failed to decode timestamp: %v", err))
				}
				
				// 创建一个简化的Block对象，只包含必要的字段
				header := &types.Header{
					Number: big.NewInt(int64(blockNumber)),
					Time:   timestamp,
				}
				block = types.NewBlockWithHeader(header)
				
				duration := time.Since(start)
				if logger != nil {
					logger.Infof("[ETH_CLIENT] GetBlockByNumber成功(原始RPC) - 区块号: %d, 耗时: %v, 时间戳: %d", blockNumber, duration, timestamp)
				}
				return block, nil
			} else {
				// 其他错误直接返回
				duration := time.Since(start)
				if logger != nil {
					logger.Errorf("[ETH_CLIENT] BlockByNumber失败 - 区块号: %d, 耗时: %v, 错误: %v", blockNumber, duration, err)
				}
				return nil, WrapError("GetBlockByNumber", err)
			}
		}
		
		duration := time.Since(start)
		if logger != nil {
			logger.Infof("[ETH_CLIENT] GetBlockByNumber成功 - 区块号: %d, 耗时: %v, 交易数: %d", blockNumber, duration, len(block.Transactions()))
		}
		return block, nil
	})
}

// GetBlockByHash 根据区块哈希获取区块
func (c *client) GetBlockByHash(ctx context.Context, blockHash common.Hash) (*types.Block, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrClientClosed
	}

	return c.withRetryBlock(ctx, func() (*types.Block, error) {
		requestCtx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
		defer cancel()

		block, err := c.ethClient.BlockByHash(requestCtx, blockHash)
		if err != nil {
			return nil, WrapError("GetBlockByHash", err)
		}

		return block, nil
	})
}

// GetLogs 查询日志
func (c *client) GetLogs(ctx context.Context, query LogQuery) ([]types.Log, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrClientClosed
	}

	// 验证区块范围
	if err := c.validateBlockRange(query); err != nil {
		return nil, err
	}

	// 记录请求日志
	logger := zap_impl.GetGlobalLogger()
	if logger != nil {
		// 打印原始请求query数据（16进制格式）
		fromBlockHex := "0x" + query.FromBlock.Text(16)
		toBlockHex := "0x" + query.ToBlock.Text(16)

		logger.Infof("[ETH_CLIENT] 原始请求Query - FromBlock: %s (%d), ToBlock: %s (%d), Addresses: %v, Topics: %v",
			fromBlockHex, query.FromBlock.Uint64(), toBlockHex, query.ToBlock.Uint64(), query.Addresses, query.Topics)
	}

	return c.withRetryLogs(ctx, func() ([]types.Log, error) {
		requestCtx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
		defer cancel()

		ethQuery := c.convertToEthQuery(query)

		// 记录实际的以太坊查询参数
		if logger != nil {
			fromBlockHex := "0x" + query.FromBlock.Text(16)
			toBlockHex := "0x" + query.ToBlock.Text(16)
			logger.Debugf("[ETH_CLIENT] 执行FilterLogs - FromBlock: %s, ToBlock: %s, Addresses: %v, Topics: %v",
				fromBlockHex, toBlockHex, ethQuery.Addresses, ethQuery.Topics)
		}

		start := time.Now()
		logs, err := c.ethClient.FilterLogs(requestCtx, ethQuery)
		duration := time.Since(start)

		if err != nil {
			if logger != nil {
				logger.Errorf("[ETH_CLIENT] FilterLogs失败 - 耗时: %v, 错误: %v", duration, err)
			}
			return nil, WrapError("GetLogs", err)
		}

		if logger != nil {
			logger.Infof("[ETH_CLIENT] FilterLogs成功 - 耗时: %v, 返回日志数: %d", duration, len(logs))

			// 打印原始返回数据
			for i, log := range logs {
				logger.Infof("[ETH_CLIENT] 原始日志[%d] - Address: %s, Topics: %v, Data: %x, BlockNumber: %d, TxHash: %s, TxIndex: %d, BlockHash: %s, Index: %d, Removed: %t",
					i, log.Address.Hex(), log.Topics, log.Data, log.BlockNumber, log.TxHash.Hex(), log.TxIndex, log.BlockHash.Hex(), log.Index, log.Removed)
			}
		}

		return logs, nil
	})
}

// GetLogsInBatch 批量查询日志
func (c *client) GetLogsInBatch(ctx context.Context, queries []LogQuery) ([][]types.Log, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrClientClosed
	}

	// 记录批量请求日志
	logger := zap_impl.GetGlobalLogger()
	if logger != nil {
		logger.Infof("[ETH_CLIENT] GetLogsInBatch请求 - 查询数量: %d, 批次大小: %d", len(queries), c.config.BatchSize)
	}

	results := make([][]types.Log, len(queries))
	totalLogs := 0
	start := time.Now()

	// 分批处理
	for i := 0; i < len(queries); i += c.config.BatchSize {
		end := i + c.config.BatchSize
		if end > len(queries) {
			end = len(queries)
		}

		batch := queries[i:end]
		if logger != nil {
			logger.Debugf("[ETH_CLIENT] 处理批次 %d-%d (共%d个查询)", i, end-1, len(batch))
		}

		batchResults, err := c.processBatch(ctx, batch)
		if err != nil {
			if logger != nil {
				logger.Errorf("[ETH_CLIENT] 批次处理失败 - 批次: %d-%d, 错误: %v", i, end-1, err)
			}
			return nil, err
		}

		// 统计日志数量
		for _, logs := range batchResults {
			totalLogs += len(logs)
		}

		copy(results[i:end], batchResults)
	}

	duration := time.Since(start)
	if logger != nil {
		logger.Infof("[ETH_CLIENT] GetLogsInBatch完成 - 总耗时: %v, 总查询数: %d, 总日志数: %d", duration, len(queries), totalLogs)
	}

	return results, nil
}

// processBatch 处理批量查询
func (c *client) processBatch(ctx context.Context, batch []LogQuery) ([][]types.Log, error) {
	results := make([][]types.Log, len(batch))

	for i, query := range batch {
		logs, err := c.GetLogs(ctx, query)
		if err != nil {
			return nil, fmt.Errorf("batch query %d failed: %w", i, err)
		}
		results[i] = logs
	}

	return results, nil
}

// IsConnected 检查连接状态
func (c *client) IsConnected(ctx context.Context) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed || c.ethClient == nil {
		return false
	}

	// 尝试获取链ID来测试连接
	testCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := c.ethClient.ChainID(testCtx)
	return err == nil
}

// GetChainID 获取链ID
func (c *client) GetChainID(ctx context.Context) (*big.Int, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrClientClosed
	}

	return new(big.Int).Set(c.chainID), nil
}

// Close 关闭连接
func (c *client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}

	c.closed = true

	if c.rpcClient != nil {
		c.rpcClient.Close()
	}

	return nil
}

// validateBlockRange 验证区块范围
func (c *client) validateBlockRange(query LogQuery) error {
	if query.FromBlock == nil || query.ToBlock == nil {
		return nil
	}

	if query.FromBlock.Cmp(query.ToBlock) > 0 {
		return ErrInvalidBlockNumber
	}

	blockRange := new(big.Int).Sub(query.ToBlock, query.FromBlock).Uint64()
	if blockRange > uint64(c.config.MaxBlockRange) {
		return ErrBlockRangeTooLarge
	}

	return nil
}

// convertToEthQuery 转换为以太坊查询
func (c *client) convertToEthQuery(query LogQuery) ethereum.FilterQuery {
	return ethereum.FilterQuery{
		FromBlock: query.FromBlock,
		ToBlock:   query.ToBlock,
		Addresses: query.Addresses,
		Topics:    query.Topics,
	}
}

// withRetry 带重试的执行
func (c *client) withRetry(ctx context.Context, fn func() (uint64, error)) (uint64, error) {
	var lastErr error

	for i := 0; i <= c.config.MaxRetries; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return 0, ctx.Err()
			case <-time.After(c.config.RetryInterval):
			}
		}

		result, err := fn()
		if err == nil {
			return result, nil
		}

		lastErr = err
	}

	return 0, NewEthClientError("withRetry", ErrMaxRetriesExceeded, lastErr.Error())
}

// withRetryBlock 带重试的区块查询
func (c *client) withRetryBlock(ctx context.Context, fn func() (*types.Block, error)) (*types.Block, error) {
	var lastErr error

	for i := 0; i <= c.config.MaxRetries; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(c.config.RetryInterval):
			}
		}

		result, err := fn()
		if err == nil {
			return result, nil
		}

		lastErr = err
	}

	return nil, NewEthClientError("withRetryBlock", ErrMaxRetriesExceeded, lastErr.Error())
}

// withRetryLogs 带重试的日志查询
func (c *client) withRetryLogs(ctx context.Context, fn func() ([]types.Log, error)) ([]types.Log, error) {
	var lastErr error

	for i := 0; i <= c.config.MaxRetries; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(c.config.RetryInterval):
			}
		}

		result, err := fn()
		if err == nil {
			return result, nil
		}

		lastErr = err
	}

	return nil, NewEthClientError("withRetryLogs", ErrMaxRetriesExceeded, lastErr.Error())
}
