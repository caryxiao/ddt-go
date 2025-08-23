package repositories

import (
	"github.com/caryxiao/ddt-go/internal/domain"
)

// TokenRepository defines the interface for token repository.
type TokenRepository interface {
	BaseRepository[domain.Token]
	FindByNetworkID(networkID int64) ([]*domain.Token, error)
	FindBySymbol(symbol string) (*domain.Token, error)
	FindByName(name string) (*domain.Token, error)
}
