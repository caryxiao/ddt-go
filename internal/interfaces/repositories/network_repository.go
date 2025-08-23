package repositories

import "github.com/caryxiao/ddt-go/internal/domain"

// NetworkRepository defines the interface for network repository.
type NetworkRepository interface {
	BaseRepository[domain.Network]
}
