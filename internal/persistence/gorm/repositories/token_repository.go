package repositories

import (
	"gorm.io/gorm"

	"github.com/caryxiao/ddt-go/internal/domain"
	"github.com/caryxiao/ddt-go/internal/interfaces/repositories"
	"github.com/caryxiao/ddt-go/internal/persistence/gorm/models"
)

// TokenRepository 代币仓库实现
type TokenRepository struct {
	baseRepository[models.Token, domain.Token]
}

// NewTokenRepository 创建代币仓库实例
func NewTokenRepository(db *gorm.DB) repositories.TokenRepository {
	return &TokenRepository{
		baseRepository: newBaseRepository[models.Token, domain.Token](db),
	}
}

// Create 创建代币
func (r *TokenRepository) Create(entity *domain.Token) error {
	model := models.Token{
		NetworkID:        entity.NetworkID,
		TokenName:        entity.TokenName,
		TokenSymbol:      entity.TokenSymbol,
		TokenAddress:     entity.Address,
		TokenDecimals:    entity.Decimals,
		TokenType:        string(entity.TokenType),
		TokenLogo:        entity.LogoURL,
		TokenDescription: entity.Description,
		IsActive:         entity.IsActive,
	}

	if err := r.db.Create(&model).Error; err != nil {
		return err
	}

	// 更新实体ID
	entity.ID = model.ID
	return nil
}

// GetByID 根据ID获取代币
func (r *TokenRepository) GetByID(id uint) (*domain.Token, error) {
	var model models.Token
	if err := r.db.First(&model, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return model.ToEntity(), nil
}

// Update 更新代币
func (r *TokenRepository) Update(entity *domain.Token) error {
	model := models.Token{
		BaseModel: models.BaseModel{
			ID: entity.ID,
		},
		NetworkID:        entity.NetworkID,
		TokenName:        entity.TokenName,
		TokenSymbol:      entity.TokenSymbol,
		TokenAddress:     entity.Address,
		TokenDecimals:    entity.Decimals,
		TokenType:        string(entity.TokenType),
		TokenLogo:        entity.LogoURL,
		TokenDescription: entity.Description,
		IsActive:         entity.IsActive,
	}

	return r.db.Save(&model).Error
}

// Delete 删除代币
func (r *TokenRepository) Delete(id uint) error {
	return r.db.Delete(&models.Token{}, id).Error
}

// List 获取代币列表
func (r *TokenRepository) List(opts ...repositories.ListOption) ([]*domain.Token, error) {
	var models []models.Token
	query := r.db

	// 应用查询选项
	if len(opts) > 0 {
		opt := opts[0]
		query = r.applyListOptions(query, &opt)
	}

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	entities := make([]*domain.Token, len(models))
	for i, model := range models {
		entities[i] = model.ToEntity()
	}

	return entities, nil
}

// Count 获取代币总数
func (r *TokenRepository) Count(opts ...repositories.ListOption) (int64, error) {
	var count int64
	query := r.db.Model(&models.Token{})

	// 应用过滤条件
	if len(opts) > 0 {
		opt := opts[0]
		query = r.applyFilters(query, &opt)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

// FindByNetworkID 根据网络ID查找代币
func (r *TokenRepository) FindByNetworkID(networkID int64) ([]*domain.Token, error) {
	var tokens []*models.Token
	err := r.db.Where("network_id = ?", networkID).Find(&tokens).Error
	if err != nil {
		return nil, err
	}

	var result []*domain.Token
	for _, t := range tokens {
		result = append(result, t.ToEntity())
	}
	return result, nil
}

// FindBySymbol 根据符号查找代币
func (r *TokenRepository) FindBySymbol(symbol string) (*domain.Token, error) {
	var token models.Token
	err := r.db.Where("token_symbol = ?", symbol).First(&token).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return token.ToEntity(), nil
}

// FindByName 根据名称查找代币
func (r *TokenRepository) FindByName(name string) (*domain.Token, error) {
	var token models.Token
	err := r.db.Where("token_name = ?", name).First(&token).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return token.ToEntity(), nil
}

// applyListOptions 应用列表查询选项
func (r *TokenRepository) applyListOptions(query *gorm.DB, opt *repositories.ListOption) *gorm.DB {
	// 应用过滤条件
	query = r.applyFilters(query, opt)

	// 应用排序
	if opt.SortBy != "" {
		orderClause := opt.SortBy + " " + opt.Order
		query = query.Order(orderClause)
	}

	// 应用分页
	if opt.Limit > 0 {
		query = query.Limit(opt.Limit)
	}
	if opt.Offset > 0 {
		query = query.Offset(opt.Offset)
	}

	return query
}

// applyFilters 应用过滤条件
func (r *TokenRepository) applyFilters(query *gorm.DB, opt *repositories.ListOption) *gorm.DB {
	for key, value := range opt.Filter {
		query = query.Where(key+" = ?", value)
	}
	return query
}
