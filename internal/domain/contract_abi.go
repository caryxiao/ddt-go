package domain

// ContractABI 合约ABI领域实体
type ContractABI struct {
	BaseEntity
	NetworkID             int64  `json:"network_id"`             // 网络ID
	ContractName          string `json:"contract_name"`          // 合约名称
	ContractAddress       string `json:"contract_address"`       // 合约地址
	ImplementationAddress string `json:"implementation_address"` // 实现合约地址
	ABI                   string `json:"abi"`                    // ABI (JSON string)
}

// NewContractABI 创建新的合约ABI实体
func NewContractABI(networkID int64, contractName, contractAddress, abi string) *ContractABI {
	return &ContractABI{
		NetworkID:       networkID,
		ContractName:    contractName,
		ContractAddress: contractAddress,
		ABI:             abi,
	}
}

// SetProxy 设置为代理合约
func (c *ContractABI) SetProxy(implementationAddress string) {
	c.ImplementationAddress = implementationAddress
}

// IsProxyContract 检查是否为代理合约
// 如果contract_address等于implementation_address或者只有contract_address，则不是代理合约
// 反之则是代理合约
func (c *ContractABI) IsProxyContract() bool {
	// 如果没有实现地址或者合约地址和实现地址相同，则不是代理合约
	if c.ImplementationAddress == "" || c.ContractAddress == c.ImplementationAddress {
		return false
	}
	// 否则是代理合约
	return true
}

// GetEffectiveAddress 获取有效的合约地址（代理合约返回实现地址，否则返回合约地址）
func (c *ContractABI) GetEffectiveAddress() string {
	if c.IsProxyContract() {
		return c.ImplementationAddress
	}
	return c.ContractAddress
}
