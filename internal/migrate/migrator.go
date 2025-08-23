package migrate

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/caryxiao/ddt-go/internal/persistence/gorm/models"
	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"gorm.io/gorm"
)

// Migrator 数据库迁移器
type Migrator struct {
	db            *gorm.DB
	logger        logger.Logger
	migrationsDir string
	migrate       *migrate.Migrate
}

// NewMigrator 创建数据库迁移器
func NewMigrator(db *gorm.DB, logger logger.Logger, migrationsDir string) (*Migrator, error) {
	migrator := &Migrator{
		db:            db,
		logger:        logger,
		migrationsDir: migrationsDir,
	}

	// 初始化golang-migrate
	if err := migrator.initMigrate(); err != nil {
		return nil, fmt.Errorf("初始化迁移器失败: %w", err)
	}

	return migrator, nil
}

// initMigrate 初始化golang-migrate实例
func (m *Migrator) initMigrate() error {
	if m.migrationsDir == "" {
		m.logger.Infof("未配置迁移目录，跳过迁移器初始化")
		return nil
	}

	// 获取底层的sql.DB
	sqlDB, err := m.db.DB()
	if err != nil {
		return fmt.Errorf("获取SQL数据库连接失败: %w", err)
	}

	// 创建MySQL驱动实例
	driver, err := mysql.WithInstance(sqlDB, &mysql.Config{})
	if err != nil {
		return fmt.Errorf("创建MySQL驱动失败: %w", err)
	}

	// 获取绝对路径
	absPath, err := filepath.Abs(m.migrationsDir)
	if err != nil {
		return fmt.Errorf("获取迁移目录绝对路径失败: %w", err)
	}

	// 创建迁移实例
	sourceURL := fmt.Sprintf("file://%s", absPath)
	m.migrate, err = migrate.NewWithDatabaseInstance(sourceURL, "mysql", driver)
	if err != nil {
		return fmt.Errorf("创建迁移实例失败: %w", err)
	}

	m.logger.Infof("golang-migrate 初始化成功，迁移目录: %s", absPath)
	return nil
}

// AutoMigrate 自动迁移模型结构（仅用于开发环境或表结构调整）
func (m *Migrator) AutoMigrate(ctx context.Context) error {
	m.logger.Infof("开始自动迁移数据库结构...")

	// 注册所有模型
	models := []interface{}{
		&models.Network{},
		&models.Token{},
		&models.LogParsingConfig{},
		&models.BatchSyncStatus{},
		&models.ContractABI{},
		&models.TokenBalanceLedger{},
		&models.PointsLedger{},
	}

	// 执行自动迁移
	for _, model := range models {
		// 检查表是否存在
		if !m.db.WithContext(ctx).Migrator().HasTable(model) {
			m.logger.Infof("跳过模型 %T，表不存在", model)
			continue
		}

		if err := m.db.WithContext(ctx).AutoMigrate(model); err != nil {
			return fmt.Errorf("自动迁移模型 %T 失败: %w", model, err)
		}
		m.logger.Infof("成功迁移模型: %T", model)
	}

	m.logger.Infof("自动迁移完成")
	return nil
}

// RunSQLMigrations 运行SQL迁移文件（使用golang-migrate）
func (m *Migrator) RunSQLMigrations(ctx context.Context) error {
	if m.migrate == nil {
		m.logger.Infof("未配置迁移目录，跳过SQL迁移")
		return nil
	}

	m.logger.Infof("开始运行SQL迁移，使用 golang-migrate")

	// 执行迁移到最新版本
	err := m.migrate.Up()
	if err != nil {
		if err == migrate.ErrNoChange {
			m.logger.Infof("没有新的迁移需要执行")
			return nil
		}
		return fmt.Errorf("执行迁移失败: %w", err)
	}

	m.logger.Infof("SQL迁移完成")
	return nil
}

// RunMigrations 运行迁移（包含SQL迁移和AutoMigrate）
func (m *Migrator) RunMigrations(ctx context.Context) error {
	// 先执行SQL迁移文件创建表结构
	if err := m.RunSQLMigrations(ctx); err != nil {
		return fmt.Errorf("SQL迁移失败: %w", err)
	}

	// 再执行自动迁移同步索引和约束
	if err := m.AutoMigrate(ctx); err != nil {
		return fmt.Errorf("自动迁移失败: %w", err)
	}

	return nil
}

// Rollback 回滚迁移（使用golang-migrate）
func (m *Migrator) Rollback(ctx context.Context, steps int) error {
	if m.migrate == nil {
		return fmt.Errorf("迁移器未初始化")
	}

	m.logger.Infof("开始回滚 %d 个迁移", steps)

	// 使用golang-migrate的Steps方法回滚指定步数
	err := m.migrate.Steps(-steps) // 负数表示回滚
	if err != nil {
		if err == migrate.ErrNoChange {
			m.logger.Infof("没有可回滚的迁移")
			return nil
		}
		return fmt.Errorf("回滚迁移失败: %w", err)
	}

	m.logger.Infof("成功回滚 %d 个迁移", steps)
	return nil
}

// RollbackToVersion 回滚到指定版本
func (m *Migrator) RollbackToVersion(ctx context.Context, version uint) error {
	if m.migrate == nil {
		return fmt.Errorf("迁移器未初始化")
	}

	m.logger.Infof("开始回滚到版本 %d", version)

	err := m.migrate.Migrate(version)
	if err != nil {
		if err == migrate.ErrNoChange {
			m.logger.Infof("已经在版本 %d，无需迁移", version)
			return nil
		}
		return fmt.Errorf("回滚到版本 %d 失败: %w", version, err)
	}

	m.logger.Infof("成功回滚到版本 %d", version)
	return nil
}

// GetCurrentVersion 获取当前迁移版本
func (m *Migrator) GetCurrentVersion() (uint, bool, error) {
	if m.migrate == nil {
		return 0, false, fmt.Errorf("迁移器未初始化")
	}

	version, dirty, err := m.migrate.Version()
	if err != nil {
		if err == migrate.ErrNilVersion {
			return 0, false, nil // 没有迁移历史
		}
		return 0, false, fmt.Errorf("获取当前版本失败: %w", err)
	}

	return version, dirty, nil
}

// Force 强制设置迁移版本（用于修复脏状态）
func (m *Migrator) Force(version int) error {
	if m.migrate == nil {
		return fmt.Errorf("迁移器未初始化")
	}

	m.logger.Infof("强制设置迁移版本为 %d", version)

	err := m.migrate.Force(version)
	if err != nil {
		return fmt.Errorf("强制设置版本失败: %w", err)
	}

	m.logger.Infof("成功强制设置版本为 %d", version)
	return nil
}

// Drop 删除所有表和迁移历史
func (m *Migrator) Drop() error {
	if m.migrate == nil {
		return fmt.Errorf("迁移器未初始化")
	}

	m.logger.Infof("开始删除所有表和迁移历史")

	err := m.migrate.Drop()
	if err != nil {
		return fmt.Errorf("删除所有表失败: %w", err)
	}

	m.logger.Infof("成功删除所有表和迁移历史")
	return nil
}

// Close 关闭迁移器
func (m *Migrator) Close() error {
	if m.migrate != nil {
		sourceErr, dbErr := m.migrate.Close()
		if sourceErr != nil {
			return fmt.Errorf("关闭source失败: %w", sourceErr)
		}
		if dbErr != nil {
			return fmt.Errorf("关闭database失败: %w", dbErr)
		}
	}
	return nil
}
