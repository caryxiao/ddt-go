package repositories

import "github.com/caryxiao/ddt-go/internal/domain"

type LogParsingCfgRepository interface {
	BaseRepository[domain.LogParsingCfg]
	FindByNetworkID(networkID int64) ([]*domain.LogParsingCfg, error)
	FindActiveOrderByLastSyncedBlock(networkID int64) ([]*domain.LogParsingCfg, error)
}
