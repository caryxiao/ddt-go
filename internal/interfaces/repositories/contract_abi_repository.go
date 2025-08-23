package repositories

import "github.com/caryxiao/ddt-go/internal/domain"

// ContractABIRepository 合约ABI仓库接口
type ContractABIRepository interface {
	BaseRepository[domain.ContractABI]

	// FindByNetworkAndAddress 根据网络ID和合约地址查找ABI
	FindByNetworkAndAddress(networkID int64, contractAddress string) (*domain.ContractABI, error)

	// FindByNetworkID 根据网络ID查找所有ABI
	FindByNetworkID(networkID int64) ([]*domain.ContractABI, error)

	// ExistsByNetworkAndAddress 检查指定网络和地址的ABI是否存在
	ExistsByNetworkAndAddress(networkID int64, contractAddress string) (bool, error)
}
