package repositories

import (
	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/internal/persistence/gorm/models"
	"gorm.io/gorm"
)

type LogParsingCfgRepository struct {
	baseRepository[models.LogParsingConfig, domain.LogParsingCfg]
}

func NewLogParsingCfgRepository(db *gorm.DB) repositories.LogParsingCfgRepository {
	return &LogParsingCfgRepository{
		baseRepository: newBaseRepository[models.LogParsingConfig, domain.LogParsingCfg](db),
	}
}

func (r *LogParsingCfgRepository) FindByNetworkID(networkID int64) ([]*domain.LogParsingCfg, error) {
	var models []*models.LogParsingConfig
	if err := r.db.Where("network_id = ?", networkID).Find(&models).Error; err != nil {
		return nil, err
	}
	entities := make([]*domain.LogParsingCfg, len(models))
	for i, model := range models {
		entities[i] = model.ToEntity()
	}
	return entities, nil
}

func (r *LogParsingCfgRepository) FindActiveOrderByLastSyncedBlock(networkID int64) ([]*domain.LogParsingCfg, error) {
	var models []*models.LogParsingConfig
	if err := r.db.Where("network_id = ?", networkID).Where("is_active = ?", true).Order("last_synced_block asc").Find(&models).Error; err != nil {
		return nil, err
	}
	entities := make([]*domain.LogParsingCfg, len(models))
	for i, model := range models {
		entities[i] = model.ToEntity()
	}
	return entities, nil
}
