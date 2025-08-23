# Ethereum Client Package

以太坊客户端封装包，提供便捷的区块和日志查询功能。

## 功能特性

- ✅ **区块查询**: 获取最新区块号、根据区块号/哈希查询区块
- ✅ **日志查询**: 灵活的日志过滤查询，支持批量处理
- ✅ **连接管理**: 自动重连、连接池管理
- ✅ **错误处理**: 完善的错误类型和重试机制
- ✅ **批量处理**: 大范围区块的分批查询
- ✅ **配置管理**: 灵活的配置选项

## 快速开始

### 1. 基本使用

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/caryxiao/ddt-go/pkg/ethclient"
)

func main() {
    // 创建配置
    config := ethclient.DefaultConfig()
    config.RpcURL = "https://eth-mainnet.alchemyapi.io/v2/your-api-key"
    config.ChainID = 1 // 以太坊主网

    // 创建客户端
    client, err := ethclient.NewClient(config)
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    ctx := context.Background()

    // 获取最新区块号
    latestBlock, err := client.GetLatestBlockNumber(ctx)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Latest block: %d\n", latestBlock)
}
```

### 2. 获取最大区块ID

```go
// 使用便捷工具
helper := ethclient.NewBlockNumberHelper(client)
maxBlockID, err := helper.GetCurrentMaxBlockID(ctx)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Current max block ID: %d\n", maxBlockID)
```

### 3. 日志查询

```go
// 构建日志查询
query := ethclient.NewLogQuery().
    WithBlockRange(18000000, 18000100).
    WithAddresses("0xA0b86a33E6417C21C3e3f1c6FA9Ad0B7A9cCd581").
    WithTopics("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")

// 执行查询
logs, err := client.GetLogs(ctx, *query)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Found %d logs\n", len(logs))
```

### 4. 使用过滤配置

```go
// 从JSON配置创建查询
filterConfig := `{
    "addresses": ["0xA0b86a33E6417C21C3e3f1c6FA9Ad0B7A9cCd581"],
    "topics": ["0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"]
}`

builder := ethclient.NewLogQueryBuilder()
query, err := builder.FromFilterConfig(filterConfig, 18000000, 18000100)
if err != nil {
    log.Fatal(err)
}

// 查询并处理日志
processor := ethclient.NewLogProcessor(client)
results, err := processor.GetLogsWithProcessing(ctx, query.Build())
if err != nil {
    log.Fatal(err)
}

for _, result := range results {
    fmt.Printf("Block: %d, TxHash: %s\n", result.BlockNumber, result.TxHash.Hex())
}
```

### 5. 批量处理大范围查询

```go
// 分批处理大范围区块
batchProcessor := ethclient.NewBatchLogProcessor(client)
results, err := batchProcessor.ProcessInBatches(
    ctx,
    filterConfig,
    18000000, // 起始区块
    18001000, // 结束区块
    100,      // 每批处理100个区块
)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Total logs found: %d\n", len(results))
```

### 6. 多客户端管理

```go
// 创建客户端管理器
manager := ethclient.NewManager()

// 添加多个网络的客户端
ethConfig := ethclient.DefaultConfig()
ethConfig.RpcURL = "https://eth-mainnet.alchemyapi.io/v2/your-key"
ethConfig.ChainID = 1
manager.AddClient(ethConfig)

bscConfig := ethclient.DefaultConfig()
bscConfig.RpcURL = "https://bsc-dataseed.binance.org/"
bscConfig.ChainID = 56
manager.AddClient(bscConfig)

// 获取所有链的最新区块号
blockNumbers, err := manager.GetLatestBlockNumbers(ctx)
if err != nil {
    log.Fatal(err)
}

for chainID, blockNumber := range blockNumbers {
    fmt.Printf("Chain %d: Block %d\n", chainID, blockNumber)
}
```

## 配置选项

```go
config := &ethclient.Config{
    RpcURL:         "https://your-rpc-endpoint",
    ChainID:        1,
    DialTimeout:    10 * time.Second,
    RequestTimeout: 30 * time.Second,
    MaxRetries:     3,
    RetryInterval:  time.Second,
    BatchSize:      100,
    MaxBlockRange:  1000,
    MaxConnections: 10,
    IdleTimeout:    5 * time.Minute,
}
```

## 错误处理

包提供了完善的错误类型：

```go
if err != nil {
    var ethErr *ethclient.EthClientError
    if errors.As(err, &ethErr) {
        fmt.Printf("Operation: %s, Error: %s\n", ethErr.Op, ethErr.Error())
    }
}
```

## 最佳实践

1. **使用连接池**: 对于高并发场景，使用 Manager 管理多个连接
2. **分批查询**: 大范围区块查询时使用 BatchLogProcessor
3. **错误重试**: 配置合适的重试次数和间隔
4. **资源清理**: 及时调用 Close() 释放连接
5. **超时控制**: 设置合适的请求超时时间

## 集成示例

在同步服务中的使用：

```go
// 在 SyncService 中集成
type SyncService struct {
    ethClient ethclient.EthClient
    // ... 其他字段
}

func (s *SyncService) GetLatestBlock(networkID int64) (uint64, error) {
    helper := ethclient.NewBlockNumberHelper(s.ethClient)
    return helper.GetCurrentMaxBlockID(context.Background())
}
```
