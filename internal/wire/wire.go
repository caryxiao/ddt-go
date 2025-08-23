//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/caryxiao/ddt-go/internal/blockchain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/internal/migrate"
	"github.com/caryxiao/ddt-go/pkg/kvstore"
	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/google/wire"
	"gorm.io/gorm"
)

// ApplicationContainer 应用容器，包含所有初始化的服务
type ApplicationContainer struct {
	// 基础设施层
	DB                    *gorm.DB
	KVStore               kvstore.Store
	Logger                logger.Logger
	NetworkRepository     repositories.NetworkRepository
	TokenRepository       repositories.TokenRepository
	Migrator              *migrate.Migrator
	BlockChainSyncService *blockchain.SyncService
}

// NewApplicationContainer 创建应用容器
func NewApplicationContainer(
	db *gorm.DB,
	kvStore kvstore.Store,
	logger logger.Logger,
	networkRepository repositories.NetworkRepository,
	tokenRepository repositories.TokenRepository,
	migrator *migrate.Migrator,
	blockChainSyncService *blockchain.SyncService,
) *ApplicationContainer {
	return &ApplicationContainer{
		DB:                    db,
		KVStore:               kvStore,
		Logger:                logger,
		NetworkRepository:     networkRepository,
		TokenRepository:       tokenRepository,
		Migrator:              migrator,
		BlockChainSyncService: blockChainSyncService,
	}
}

// AllProviderSets 所有Provider集合的超集
var AllProviderSets = wire.NewSet(
	ConfigProviderSet,
	LoggerProviderSet,
	DatabaseProviderSet,
	KVStoreProviderSet,
	RepositoryProviderSet,
	ServiceProviderSet,
	NewApplicationContainer,
)

// BuildApplicationContainer 构建应用容器
// 这是Wire的注入器函数，Wire会生成具体的实现
func BuildApplicationContainer(configPath string) (*ApplicationContainer, func(), error) {
	wire.Build(AllProviderSets)
	return nil, nil, nil
}

// BuildApplicationContainerForTesting 为测试构建应用容器
// 测试时可能需要不同的配置或模拟对象
func BuildApplicationContainerForTesting(configPath string) (*ApplicationContainer, func(), error) {
	wire.Build(
		ConfigProviderSet,
		LoggerProviderSet,
		DatabaseProviderSet,
		KVStoreProviderSet,
		RepositoryProviderSet,
		ServiceProviderSet,
		NewApplicationContainer,
	)
	return nil, nil, nil
}
