package repositories

import (
	"time"

	"github.com/caryxiao/ddt-go/internal/domain"
)

// TokenBalanceLedgerRepository 代币余额账本仓库接口
type TokenBalanceLedgerRepository interface {
	BaseRepository[domain.TokenBalanceLedger]

	// FindByAccountAndToken 根据账户地址和代币地址查找余额记录
	FindByAccountAndToken(networkID int64, accountAddress, tokenAddress string, limit int) ([]*domain.TokenBalanceLedger, error)

	// FindByTxHash 根据交易哈希查找余额记录
	FindByTxHash(txHash string) ([]*domain.TokenBalanceLedger, error)

	// GetLatestBalanceByAccountAndToken 获取指定账户和代币的最新余额
	GetLatestBalanceByAccountAndToken(networkID int64, accountAddress, tokenAddress string) (*domain.TokenBalanceLedger, error)

	// CreateBatch 批量创建余额账本记录
	CreateBatch(records []*domain.TokenBalanceLedger) error

	// BatchUpdateEventTime 批量更新事件时间
	BatchUpdateEventTime(blockTimeMap map[uint64]time.Time) error

	// FindRecordsWithoutEventTime 查找没有event_time的记录
FindRecordsWithoutEventTime(networkID int64, limit int) ([]*domain.TokenBalanceLedger, error)

// FindGroupedByNetworkAndAccount 按网络ID和账户地址分组查找余额记录
FindGroupedByNetworkAndAccount() (map[string][]*domain.TokenBalanceLedger, error)

// FindByNetworkAndAccountWithEventTime 查找指定网络和账户且event_time不为空的记录
FindByNetworkAndAccountWithEventTime(networkID int64, accountAddress string) ([]*domain.TokenBalanceLedger, error)

// CheckAccountsWithNullEventTime 检查哪些账户组合存在event_time为空的记录
CheckAccountsWithNullEventTime() (map[string]bool, error)
}
