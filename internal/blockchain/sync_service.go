package blockchain

import (
	"context"

	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/pkg/kvstore"
	"github.com/caryxiao/ddt-go/pkg/logger"
)

type SyncServiceDeps struct {
	LogParsingCfgRepository repositories.LogParsingCfgRepository
	NetworkRepository       repositories.NetworkRepository
	KvStore                 kvstore.Store
	Logger                  logger.Logger
}

type SyncService struct {
	LogParsingCfgRepository repositories.LogParsingCfgRepository
	NetworkRepository       repositories.NetworkRepository
	KvStore                 kvstore.Store
	Logger                  logger.Logger
}

func NewSyncService(deps SyncServiceDeps) *SyncService {
	return &SyncService{
		LogParsingCfgRepository: deps.LogParsingCfgRepository,
		NetworkRepository:       deps.NetworkRepository,
		KvStore:                 deps.KvStore,
		Logger:                  deps.Logger,
	}
}

func (s *SyncService) Sync(ctx context.Context, networkID int64) error {
	cfg, err := s.LogParsingCfgRepository.FindActiveOrderByLastSyncedBlock(networkID)
	if err != nil {
		s.Logger.Errorf("failed to find active log parsing cfg", "error", err)
		return err
	}

	for _, c := range cfg {
		s.Logger.Infof("syncing log parsing cfg: %+v", c)
	}

	return nil
}
