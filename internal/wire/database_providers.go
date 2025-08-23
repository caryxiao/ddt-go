package wire

import (
	"github.com/caryxiao/ddt-go/internal/migrate"
	"github.com/caryxiao/ddt-go/pkg/db"
	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/google/wire"
	"gorm.io/gorm"
)

// NewGormDB 创建 GORM 数据库连接
func NewGormDB(cfg *db.Config) (*gorm.DB, error) {
	return db.NewGormConnector(cfg)
}

// NewMigratorWithConfig 创建迁移器
func NewMigratorWithConfig(db *gorm.DB, logger logger.Logger) (*migrate.Migrator, error) {
	migrationsDir := "db/migrations"
	return migrate.NewMigrator(db, logger, migrationsDir)
}

// DatabaseProviderSet 数据库相关的 Wire provider 集合
var DatabaseProviderSet = wire.NewSet(
	NewGormDB,
	NewMigratorWithConfig,
)
