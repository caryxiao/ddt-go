package domain

// TokenType 代币类型
type TokenType string

const (
	TokenTypeERC20   TokenType = "ERC20"
	TokenTypeERC721  TokenType = "ERC721"
	TokenTypeERC1155 TokenType = "ERC1155"
)

// Token 代表一个代币实体
type Token struct {
	BaseEntity
	NetworkID   int64     `json:"network_id"`   // 网络ID
	TokenName   string    `json:"token_name"`   // 代币名称
	TokenSymbol string    `json:"token_symbol"` // 代币符号
	Address     string    `json:"address"`      // 代币合约地址
	Decimals    int       `json:"decimals"`     // 小数位数
	TotalSupply string    `json:"total_supply"` // 总供应量
	TokenType   TokenType `json:"token_type"`   // 代币类型
	IsActive    bool      `json:"is_active"`    // 是否激活
	LogoURL     string    `json:"logo_url"`     // 代币Logo URL
	Description string    `json:"description"`  // 描述
}

// NewToken 创建新的代币实体
func NewToken(networkID int64, address, tokenName, tokenSymbol string, decimals int) *Token {
	return &Token{
		NetworkID:   networkID,
		Address:     address,
		TokenName:   tokenName,
		TokenSymbol: tokenSymbol,
		Decimals:    decimals,
		TokenType:   TokenTypeERC20, // 默认ERC20
		IsActive:    true,
	}
}

// Activate 激活代币
func (t *Token) Activate() {
	t.IsActive = true
}

// Deactivate 停用代币
func (t *Token) Deactivate() {
	t.IsActive = false
}

// SetLogo 设置代币Logo
func (t *Token) SetLogo(logoURL string) {
	t.LogoURL = logoURL
}

// SetDescription 设置代币描述
func (t *Token) SetDescription(description string) {
	t.Description = description
}

// IsERC20 检查是否为ERC20代币
func (t *Token) IsERC20() bool {
	return t.TokenType == TokenTypeERC20
}

// IsERC721 检查是否为ERC721代币
func (t *Token) IsERC721() bool {
	return t.TokenType == TokenTypeERC721
}

// IsERC1155 检查是否为ERC1155代币
func (t *Token) IsERC1155() bool {
	return t.TokenType == TokenTypeERC1155
}
