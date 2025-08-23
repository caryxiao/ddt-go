package ethclient

import (
	"context"
	"testing"
	"time"
)

func TestClientBasic(t *testing.T) {
	// 测试配置验证
	config := DefaultConfig()
	config.RpcURL = "https://eth.llamarpc.com" // 免费的以太坊 RPC
	config.ChainID = 1

	err := config.Validate()
	if err != nil {
		t.Fatalf("Config validation failed: %v", err)
	}

	// 测试客户端创建
	client, err := NewClient(config)
	if err != nil {
		t.Skipf("Failed to create client (network issue): %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 测试连接状态
	if !client.IsConnected(ctx) {
		t.Skip("Client not connected (network issue)")
	}

	// 测试获取最新区块号
	blockNumber, err := client.GetLatestBlockNumber(ctx)
	if err != nil {
		t.Errorf("Failed to get latest block number: %v", err)
	}

	if blockNumber == 0 {
		t.Error("Block number should not be 0")
	}

	t.Logf("Latest block number: %d", blockNumber)
}

func TestBlockNumberHelper(t *testing.T) {
	config := DefaultConfig()
	config.RpcURL = "https://eth.llamarpc.com"
	config.ChainID = 1

	client, err := NewClient(config)
	if err != nil {
		t.Skipf("Failed to create client: %v", err)
	}
	defer client.Close()

	helper := NewBlockNumberHelper(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 测试获取当前最大区块ID
	maxBlockID, err := helper.GetCurrentMaxBlockID(ctx)
	if err != nil {
		t.Skipf("Failed to get max block ID: %v", err)
	}

	if maxBlockID == 0 {
		t.Error("Max block ID should not be 0")
	}

	t.Logf("Current max block ID: %d", maxBlockID)

	// 测试区块范围计算
	fromBlock := maxBlockID - 100
	from, to, err := helper.GetBlockRange(ctx, fromBlock, 50)
	if err != nil {
		t.Errorf("Failed to get block range: %v", err)
	}

	if from != fromBlock {
		t.Errorf("Expected from block %d, got %d", fromBlock, from)
	}

	if to != fromBlock+49 {
		t.Errorf("Expected to block %d, got %d", fromBlock+49, to)
	}

	t.Logf("Block range: %d - %d", from, to)
}

func TestLogQueryBuilder(t *testing.T) {
	// 测试日志查询构建器
	builder := NewLogQueryBuilder()

	// 从 JSON 配置创建查询
	jsonConfig := `{
		"from_block": 18000000,
		"to_block": 18000100,
		"addresses": ["0xA0b86a33E6417C21C3e3f1c6FA9Ad0B7A9cCd581"],
		"topics": ["0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"]
	}`

	query, err := builder.FromJSON(jsonConfig)
	if err != nil {
		t.Fatalf("Failed to build query from JSON: %v", err)
	}

	builtQuery := query.Build()

	if builtQuery.FromBlock.Uint64() != 18000000 {
		t.Errorf("Expected from block 18000000, got %d", builtQuery.FromBlock.Uint64())
	}

	if builtQuery.ToBlock.Uint64() != 18000100 {
		t.Errorf("Expected to block 18000100, got %d", builtQuery.ToBlock.Uint64())
	}

	if len(builtQuery.Addresses) != 1 {
		t.Errorf("Expected 1 address, got %d", len(builtQuery.Addresses))
	}

	if len(builtQuery.Topics) != 1 {
		t.Errorf("Expected 1 topic group, got %d", len(builtQuery.Topics))
	}

	t.Logf("Query built successfully: from=%d, to=%d, addresses=%d, topics=%d",
		builtQuery.FromBlock.Uint64(), builtQuery.ToBlock.Uint64(),
		len(builtQuery.Addresses), len(builtQuery.Topics))
}

func TestParseBlockNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected uint64
		wantErr  bool
	}{
		{"123456", 123456, false},
		{"0x1e240", 123456, false},
		{"0x0", 0, false},
		{"latest", 0, true},
		{"", 0, true},
		{"invalid", 0, true},
	}

	for _, tt := range tests {
		result, err := ParseBlockNumber(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseBlockNumber(%s): expected error, got nil", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("ParseBlockNumber(%s): unexpected error: %v", tt.input, err)
			}
			if result != tt.expected {
				t.Errorf("ParseBlockNumber(%s): expected %d, got %d", tt.input, tt.expected, result)
			}
		}
	}
}

func TestValidateAddress(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
	}{
		{"0xA0b86a33E6417C21C3e3f1c6FA9Ad0B7A9cCd581", false},
		{"0x0000000000000000000000000000000000000000", false},
		{"invalid", true},
		{"0xTEST", true},
		{"", true},
	}

	for _, tt := range tests {
		err := ValidateAddress(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ValidateAddress(%s): expected error, got nil", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("ValidateAddress(%s): unexpected error: %v", tt.input, err)
			}
		}
	}
}
