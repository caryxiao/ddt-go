package ethclient

import (
	"context"
	"fmt"
	"log"
)

// ExampleBasicUsage 基本使用示例
func ExampleBasicUsage() {
	// 创建以太坊主网客户端
	config := CreateEthereumMainnetConfig("https://eth.llamarpc.com")
	client, err := NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 获取最新区块号
	latestBlock, err := client.GetLatestBlockNumber(ctx)
	if err != nil {
		log.Fatalf("Failed to get latest block: %v", err)
	}

	fmt.Printf("Latest block: %d\n", latestBlock)
}

// ExampleGetMaxBlockID 获取最大区块ID示例
func ExampleGetMaxBlockID() {
	config := CreateEthereumMainnetConfig("https://eth.llamarpc.com")
	client, err := NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 使用便捷工具获取最大区块ID
	helper := NewBlockNumberHelper(client)
	maxBlockID, err := helper.GetCurrentMaxBlockID(ctx)
	if err != nil {
		log.Fatalf("Failed to get max block ID: %v", err)
	}

	fmt.Printf("Current max block ID: %d\n", maxBlockID)

	// 获取安全的区块范围
	fromBlock := maxBlockID - 1000
	from, to, err := helper.GetBlockRange(ctx, fromBlock, 100)
	if err != nil {
		log.Fatalf("Failed to get block range: %v", err)
	}

	fmt.Printf("Safe block range: %d - %d\n", from, to)
}

// ExampleLogQuery 日志查询示例
func ExampleLogQuery() {
	config := CreateEthereumMainnetConfig("https://eth.llamarpc.com")
	client, err := NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 构建日志查询 - USDT 转账事件
	query := NewLogQuery().
		WithBlockRange(18000000, 18000100).
		WithAddresses("0xdAC17F958D2ee523a2206206994597C13D831ec7").                     // USDT 合约地址
		WithTopics("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef") // Transfer 事件签名

	// 执行查询
	logs, err := client.GetLogs(ctx, *query)
	if err != nil {
		log.Fatalf("Failed to get logs: %v", err)
	}

	fmt.Printf("Found %d USDT transfer logs\n", len(logs))

	// 处理日志结果
	processor := NewLogProcessor(client)
	results := processor.ProcessLogs(logs)

	for i, result := range results[:5] { // 只显示前5个
		fmt.Printf("Log %d: Block=%d, TxHash=%s\n",
			i+1, result.BlockNumber, result.TxHash.Hex())
	}
}

// ExampleMultiClientManager 多客户端管理示例
func ExampleMultiClientManager() {
	manager := NewManager()

	// 添加以太坊主网客户端
	ethConfig := CreateEthereumMainnetConfig("https://eth.llamarpc.com")
	if err := manager.AddClient(ethConfig); err != nil {
		log.Fatalf("Failed to add Ethereum client: %v", err)
	}

	// 添加 BSC 主网客户端
	bscConfig := CreateBSCMainnetConfig("https://bsc-dataseed.binance.org/")
	if err := manager.AddClient(bscConfig); err != nil {
		log.Fatalf("Failed to add BSC client: %v", err)
	}

	ctx := context.Background()

	// 获取所有链的最新区块号
	blockNumbers, err := manager.GetLatestBlockNumbers(ctx)
	if err != nil {
		log.Printf("Some requests failed: %v", err)
	}

	for chainID, blockNumber := range blockNumbers {
		fmt.Printf("Chain %d: Latest block %d\n", chainID, blockNumber)
	}

	// 检查所有连接状态
	connections := manager.CheckConnections(ctx)
	for chainID, connected := range connections {
		status := "disconnected"
		if connected {
			status = "connected"
		}
		fmt.Printf("Chain %d: %s\n", chainID, status)
	}

	// 关闭所有客户端
	manager.CloseAll()
}

// ExampleBatchLogProcessing 批量日志处理示例
func ExampleBatchLogProcessing() {
	config := CreateEthereumMainnetConfig("https://eth.llamarpc.com")
	client, err := NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 过滤配置 - 监听多个合约的转账事件
	filterConfig := `{
		"addresses": [
			"0xdAC17F958D2ee523a2206206994597C13D831ec7",
			"0xA0b86a33E6417C21C3e3f1c6FA9Ad0B7A9cCd581"
		],
		"topics": [
			"0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
		]
	}`

	// 分批处理大范围区块
	batchProcessor := NewBatchLogProcessor(client)
	results, err := batchProcessor.ProcessInBatches(
		ctx,
		filterConfig,
		18000000, // 起始区块
		18001000, // 结束区块
		100,      // 每批处理100个区块
	)
	if err != nil {
		log.Fatalf("Failed to process logs in batches: %v", err)
	}

	fmt.Printf("Total logs found in range: %d\n", len(results))

	// 统计每个合约的事件数量
	contractCounts := make(map[string]int)
	for _, result := range results {
		contractCounts[result.Address.Hex()]++
	}

	for addr, count := range contractCounts {
		fmt.Printf("Contract %s: %d events\n", addr, count)
	}
}

// ExampleForSyncService 在同步服务中的使用示例
func ExampleForSyncService() {
	// 这是在同步服务中如何使用的示例

	// 1. 创建客户端管理器
	manager := NewManager()

	// 2. 添加网络客户端
	ethConfig := CreateEthereumMainnetConfig("https://eth.llamarpc.com")
	manager.AddClient(ethConfig)

	// 3. 在同步服务中使用
	ctx := context.Background()
	networkID := int64(1) // 以太坊主网

	// 获取客户端
	client, err := manager.GetClient(networkID)
	if err != nil {
		log.Fatalf("Failed to get client for network %d: %v", networkID, err)
	}

	// 获取最新区块号（作为 target block）
	helper := NewBlockNumberHelper(client)
	targetBlock, err := helper.GetCurrentMaxBlockID(ctx)
	if err != nil {
		log.Fatalf("Failed to get target block: %v", err)
	}

	fmt.Printf("Target block for network %d: %d\n", networkID, targetBlock)

	// 这个 targetBlock 可以传递给 PreBatchData 方法
	// syncService.PreBatchData(ctx, networkID, targetBlock)
}
