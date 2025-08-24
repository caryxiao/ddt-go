package wire

import (
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	gormRepos "github.com/caryxiao/ddt-go/internal/persistence/gorm/repositories"
	"github.com/google/wire"
	"gorm.io/gorm"
)

// NewNetworkRepositoryImpl 创建网络仓库实现
func NewNetworkRepositoryImpl(db *gorm.DB) repositories.NetworkRepository {
	return gormRepos.NewNetworkRepository(db)
}

// NewTokenRepositoryImpl 创建代币仓库实现
func NewTokenRepositoryImpl(db *gorm.DB) repositories.TokenRepository {
	return gormRepos.NewTokenRepository(db)
}

func NewLogParsingCfgRepositoryImpl(db *gorm.DB) repositories.LogParsingCfgRepository {
	return gormRepos.NewLogParsingCfgRepository(db)
}

func NewBatchSyncStatusRepositoryImpl(db *gorm.DB) repositories.BatchSyncStatusRepository {
	return gormRepos.NewBatchSyncStatusRepository(db)
}

// NewContractABIRepositoryImpl 创建合约ABI仓库实现
func NewContractABIRepositoryImpl(db *gorm.DB) repositories.ContractABIRepository {
	return gormRepos.NewContractABIRepository(db)
}

// NewTokenBalanceLedgerRepositoryImpl 创建代币余额账本仓库实现
func NewTokenBalanceLedgerRepositoryImpl(db *gorm.DB) repositories.TokenBalanceLedgerRepository {
	return gormRepos.NewTokenBalanceLedgerRepository(db)
}

func NewPointsLedgerRepositoryImpl(db *gorm.DB) repositories.PointsLedgerRepository {
	return gormRepos.NewPointsLedgerRepository(db)
}

// RepositoryProviderSet 仓库相关的 Wire provider 集合
var RepositoryProviderSet = wire.NewSet(
	NewNetworkRepositoryImpl,
	NewTokenRepositoryImpl,
	NewLogParsingCfgRepositoryImpl,
	NewBatchSyncStatusRepositoryImpl,
	NewContractABIRepositoryImpl,
	NewTokenBalanceLedgerRepositoryImpl,
	NewPointsLedgerRepositoryImpl,
)
