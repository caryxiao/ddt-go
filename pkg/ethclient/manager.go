package ethclient

import (
	"context"
	"fmt"
	"sync"
)

// Manager 以太坊客户端管理器
type Manager struct {
	clients map[int64]EthClient // 按链ID管理客户端
	configs map[int64]*Config   // 客户端配置
	mu      sync.RWMutex
}

// NewManager 创建客户端管理器
func NewManager() *Manager {
	return &Manager{
		clients: make(map[int64]EthClient),
		configs: make(map[int64]*Config),
	}
}

// AddClient 添加客户端
func (m *Manager) AddClient(config *Config) error {
	if err := config.Validate(); err != nil {
		return err
	}

	client, err := NewClient(config)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.clients[config.ChainID] = client
	m.configs[config.ChainID] = config

	return nil
}

// GetClient 获取客户端
func (m *Manager) GetClient(chainID int64) (EthClient, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	client, exists := m.clients[chainID]
	if !exists {
		return nil, fmt.Errorf("client for chain ID %d not found", chainID)
	}

	return client, nil
}

// RemoveClient 移除客户端
func (m *Manager) RemoveClient(chainID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	client, exists := m.clients[chainID]
	if !exists {
		return fmt.Errorf("client for chain ID %d not found", chainID)
	}

	if err := client.Close(); err != nil {
		return err
	}

	delete(m.clients, chainID)
	delete(m.configs, chainID)

	return nil
}

// GetAllClients 获取所有客户端
func (m *Manager) GetAllClients() map[int64]EthClient {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[int64]EthClient, len(m.clients))
	for chainID, client := range m.clients {
		result[chainID] = client
	}

	return result
}

// CheckConnections 检查所有连接状态
func (m *Manager) CheckConnections(ctx context.Context) map[int64]bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[int64]bool, len(m.clients))
	for chainID, client := range m.clients {
		result[chainID] = client.IsConnected(ctx)
	}

	return result
}

// CloseAll 关闭所有客户端
func (m *Manager) CloseAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var errors []error
	for chainID, client := range m.clients {
		if err := client.Close(); err != nil {
			errors = append(errors, fmt.Errorf("failed to close client for chain %d: %w", chainID, err))
		}
	}

	m.clients = make(map[int64]EthClient)
	m.configs = make(map[int64]*Config)

	if len(errors) > 0 {
		return fmt.Errorf("multiple errors occurred: %v", errors)
	}

	return nil
}

// GetLatestBlockNumbers 获取所有链的最新区块号
func (m *Manager) GetLatestBlockNumbers(ctx context.Context) (map[int64]uint64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[int64]uint64, len(m.clients))
	var errors []error

	for chainID, client := range m.clients {
		blockNumber, err := client.GetLatestBlockNumber(ctx)
		if err != nil {
			errors = append(errors, fmt.Errorf("failed to get latest block for chain %d: %w", chainID, err))
			continue
		}
		result[chainID] = blockNumber
	}

	if len(errors) > 0 {
		return result, fmt.Errorf("some requests failed: %v", errors)
	}

	return result, nil
}

// GetClientCount 获取已配置的客户端数量
func (m *Manager) GetClientCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.clients)
}

// 全局管理器实例
var globalManager *Manager
var managerOnce sync.Once

// GetGlobalManager 获取全局管理器
func GetGlobalManager() *Manager {
	managerOnce.Do(func() {
		globalManager = NewManager()
	})
	return globalManager
}
