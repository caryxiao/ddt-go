package ethclient

import (
	"time"
)

// Config 以太坊客户端配置
type Config struct {
	// 连接配置
	RpcURL  string `toml:"rpc_url" json:"rpc_url"`   // RPC URL
	WsURL   string `toml:"ws_url" json:"ws_url"`     // WebSocket URL
	ChainID int64  `toml:"chain_id" json:"chain_id"` // 链ID

	// 超时配置
	DialTimeout    time.Duration `toml:"dial_timeout" json:"dial_timeout"`       // 连接超时
	RequestTimeout time.Duration `toml:"request_timeout" json:"request_timeout"` // 请求超时

	// 重试配置
	MaxRetries    int           `toml:"max_retries" json:"max_retries"`       // 最大重试次数
	RetryInterval time.Duration `toml:"retry_interval" json:"retry_interval"` // 重试间隔

	// 批量查询配置
	BatchSize     int `toml:"batch_size" json:"batch_size"`           // 批量查询大小
	MaxBlockRange int `toml:"max_block_range" json:"max_block_range"` // 最大区块范围

	// 连接池配置
	MaxConnections int           `toml:"max_connections" json:"max_connections"` // 最大连接数
	IdleTimeout    time.Duration `toml:"idle_timeout" json:"idle_timeout"`       // 空闲超时
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		DialTimeout:    10 * time.Second,
		RequestTimeout: 30 * time.Second,
		MaxRetries:     3,
		RetryInterval:  time.Second,
		BatchSize:      100,
		MaxBlockRange:  1000,
		MaxConnections: 10,
		IdleTimeout:    5 * time.Minute,
	}
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.RpcURL == "" {
		return ErrInvalidRpcURL
	}

	if c.ChainID <= 0 {
		return ErrInvalidChainID
	}

	if c.MaxRetries < 0 {
		c.MaxRetries = 3
	}

	if c.BatchSize <= 0 {
		c.BatchSize = 100
	}

	if c.MaxBlockRange <= 0 {
		c.MaxBlockRange = 1000
	}

	return nil
}
