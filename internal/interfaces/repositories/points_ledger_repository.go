package repositories

import "github.com/caryxiao/ddt-go/internal/domain"

type PointsLedgerRepository interface {
	BaseRepository[domain.PointsLedger]
	
	// FindByNetworkAndAccount 根据网络ID和账户地址查找积分记录
	FindByNetworkAndAccount(networkID int64, accountAddress string) ([]*domain.PointsLedger, error)
	
	// FindLatestByNetworkAndAccount 获取指定网络和账户的最新积分记录
	FindLatestByNetworkAndAccount(networkID int64, accountAddress string) (*domain.PointsLedger, error)
	
	// FindByRelatedBalanceLedgerID 根据关联的余额账本ID查找积分记录
	FindByRelatedBalanceLedgerID(relatedBalanceLedgerID int64) (*domain.PointsLedger, error)
	
	// CreateBatch 批量创建积分记录
	CreateBatch(records []*domain.PointsLedger) error
}
