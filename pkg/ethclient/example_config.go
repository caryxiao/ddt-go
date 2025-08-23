package ethclient

import "time"

// ExampleConfigs 示例配置
var ExampleConfigs = map[string]*Config{
	"ethereum_mainnet": {
		RpcURL:         "https://eth.llamarpc.com",
		ChainID:        1,
		DialTimeout:    10 * time.Second,
		RequestTimeout: 30 * time.Second,
		MaxRetries:     3,
		RetryInterval:  time.Second,
		BatchSize:      100,
		MaxBlockRange:  1000,
		MaxConnections: 10,
		IdleTimeout:    5 * time.Minute,
	},
	"bsc_mainnet": {
		RpcURL:         "https://bsc-dataseed.binance.org/",
		ChainID:        56,
		DialTimeout:    10 * time.Second,
		RequestTimeout: 30 * time.Second,
		MaxRetries:     3,
		RetryInterval:  time.Second,
		BatchSize:      100,
		MaxBlockRange:  1000,
		MaxConnections: 10,
		IdleTimeout:    5 * time.Minute,
	},
	"polygon_mainnet": {
		RpcURL:         "https://polygon-rpc.com",
		ChainID:        137,
		DialTimeout:    10 * time.Second,
		RequestTimeout: 30 * time.Second,
		MaxRetries:     3,
		RetryInterval:  time.Second,
		BatchSize:      100,
		MaxBlockRange:  1000,
		MaxConnections: 10,
		IdleTimeout:    5 * time.Minute,
	},
}

// GetExampleConfig 获取示例配置
func GetExampleConfig(network string) *Config {
	if config, exists := ExampleConfigs[network]; exists {
		// 返回配置的副本
		configCopy := *config
		return &configCopy
	}
	return DefaultConfig()
}

// CreateEthereumMainnetConfig 创建以太坊主网配置
func CreateEthereumMainnetConfig(rpcURL string) *Config {
	config := GetExampleConfig("ethereum_mainnet")
	if rpcURL != "" {
		config.RpcURL = rpcURL
	}
	return config
}

// CreateBSCMainnetConfig 创建 BSC 主网配置
func CreateBSCMainnetConfig(rpcURL string) *Config {
	config := GetExampleConfig("bsc_mainnet")
	if rpcURL != "" {
		config.RpcURL = rpcURL
	}
	return config
}

// CreatePolygonMainnetConfig 创建 Polygon 主网配置
func CreatePolygonMainnetConfig(rpcURL string) *Config {
	config := GetExampleConfig("polygon_mainnet")
	if rpcURL != "" {
		config.RpcURL = rpcURL
	}
	return config
}
