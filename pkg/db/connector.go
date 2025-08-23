package db

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
	gormLog "github.com/caryxiao/ddt-go/pkg/logger/zap_impl/gorm"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var (
	globalManager *DBManager // 全局数据库管理器
	once          sync.Once  // 单例锁
)

// GetMysqlDSN 获取MySQL DSN
// 使用 UTC 时区确保时间一致性，这是企业级应用的标准做法
func GetMysqlDSN(c *Config) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=UTC", c.User, c.Password, c.Host, c.Port, c.DBName, c.Charset)
}

// GetPostgresDSN 获取PostgreSQL DSN
func GetPostgresDSN(c *Config) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s", c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

// GetDSN 获取DSN
func (c *Config) GetDSN() string {
	switch c.Driver {
	case "mysql":
		return GetMysqlDSN(c)
	case "postgres":
		return GetPostgresDSN(c)
	}

	return ""
}

// GetManager 返回全局的DBManager实例
func GetManager() *DBManager {
	return globalManager
}

// GetGormConfig 获取Gorm配置
func (c *Config) GetGormConfig() *gorm.Config {
	cfg := &gorm.Config{
		QueryFields: true, // 是否打印查询SQL
		PrepareStmt: true, // 是否缓存预编译SQL
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   c.TablePrefix, // 表前缀
			SingularTable: true,          // 是否使用单数表名
			NoLowerCase:   false,         // 是否使用小写表名
		},
		Logger: c.GetGormLogger(),
	}

	return cfg
}

// GetGormLoggerLevel 获取Gorm日志级别
func (c *Config) GetGormLoggerLevel() logger.LogLevel {
	switch strings.ToLower(c.LoggerLevel) {
	case "debug":
		return logger.Info
	case "info":
		return logger.Info
	case "warn":
		return logger.Warn
	case "error":
		return logger.Error
	case "silent":
		return logger.Silent
	}

	return logger.Warn
}

// GetGormLogger 获取Gorm日志
func (c *Config) GetGormLogger() logger.Interface {
	// 如果zap logger已经初始化，则使用zap logger
	if zap_impl.IsInitialized() {
		zapLogger := zap_impl.GetGlobalLogger()
		zapLogger.Infof("gormLogger initialized for zap logger")
		return gormLog.NewGormLogger(zapLogger, gormLog.Config{
			LogLevel:      c.GetGormLoggerLevel(),
			SlowThreshold: c.SlowThreshold,
		})
	}

	// 如果zap logger未初始化，则使用默认logger
	return logger.Default.LogMode(c.GetGormLoggerLevel())
}

// GetGormDriver 获取Gorm驱动
func (c *Config) GetGormDriver() gorm.Dialector {
	switch c.Driver {
	case "mysql":
		return mysql.Open(GetMysqlDSN(c))
	case "postgres":
		return postgres.Open(GetPostgresDSN(c))
	}

	return nil
}

// NewGormConnector 创建一个新的Gorm数据库连接实例
// 这是用于依赖注入的工厂函数
func NewGormConnector(conf *Config) (*gorm.DB, error) {
	db, err := gorm.Open(conf.GetGormDriver(), conf.GetGormConfig())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	// 设置连接池最大连接数
	sqlDB.SetMaxOpenConns(conf.MaxConns)
	// 设置连接池最大空闲连接数
	sqlDB.SetMaxIdleConns(conf.MaxIdle)
	// 设置连接池连接最大生命周期
	sqlDB.SetConnMaxLifetime(conf.MaxLife)

	return db, nil
}

// InitMultiDB 初始化多数据库
func InitMultiDB(cfg *MultiDBConfig) *DBManager {
	once.Do(func() {
		globalManager = &DBManager{
			instances: make(map[string]*DBInstance),
			defaultDB: cfg.Default,
		}

		globalManager.mu.Lock()
		defer globalManager.mu.Unlock()

		for name, conf := range cfg.DBs {
			// 在循环内部创建一个新的变量
			currentConf := conf
			globalManager.instances[name] = &DBInstance{
				db:   createDBConnection(&currentConf),
				Conf: &currentConf,
			}
		}
	})
	return globalManager
}

// createDBConnection 创建数据库连接, 并设置连接池
func createDBConnection(conf *Config) *gorm.DB {
	db, err := gorm.Open(conf.GetGormDriver(), conf.GetGormConfig())
	if err != nil {
		panic(fmt.Sprintf("failed to open database: %v", err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(fmt.Sprintf("failed to get sql.DB: %v", err))
	}

	// 设置连接池最大连接数
	sqlDB.SetMaxOpenConns(conf.MaxConns)
	// 设置连接池最大空闲连接数
	sqlDB.SetMaxIdleConns(conf.MaxIdle)
	// 设置连接池连接最大生命周期
	sqlDB.SetConnMaxLifetime(conf.MaxLife)

	return db
}

func GetDB(name string) *gorm.DB {
	manager := GetManager()
	if manager == nil {
		return nil
	}
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	instance, ok := manager.instances[name]
	if !ok {
		return nil
	}
	return instance.db
}

// GetDefault 获取默认数据库连接
func GetDefault() *gorm.DB {
	manager := GetManager()
	if manager == nil {
		return nil
	}
	return GetDB(manager.defaultDB)
}

// Transaction 在指定的数据库上执行事务
// fn 是一个包含事务操作的函数。如果 fn 返回错误，事务将回滚。否则，事务将提交。
func Transaction(ctx context.Context, dbName string, fn func(tx *gorm.DB) error) error {
	db := GetDB(dbName)
	if db == nil {
		return fmt.Errorf("database instance '%s' not found", dbName)
	}

	return db.WithContext(ctx).Transaction(fn)
}

// PingAll 检查所有数据库连接是否正常
func PingAll() map[string]error {
	manager := GetManager()
	if manager == nil {
		return map[string]error{"error": fmt.Errorf("DBManager not initialized")}
	}
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	results := make(map[string]error)
	for name, instance := range manager.instances {
		sqlDB, err := instance.db.DB()
		if err != nil {
			results[name] = fmt.Errorf("failed to get sql.DB: %w", err)
			continue
		}
		err = sqlDB.Ping()
		results[name] = err
	}
	return results
}

// CloseAll 关闭所有数据库连接
func CloseAll() map[string]error {
	manager := GetManager()
	if manager == nil {
		return nil // 未初始化，无需关闭
	}
	manager.mu.Lock()
	defer manager.mu.Unlock()

	errors := make(map[string]error)
	for name, instance := range manager.instances {
		sqlDB, err := instance.db.DB()
		if err != nil {
			errors[name] = fmt.Errorf("failed to get sql.DB: %w", err)
			continue
		}
		if err := sqlDB.Close(); err != nil {
			errors[name] = err
		}
	}
	return errors
}

// SetManager (For testing purposes only) 设置全局管理器
func SetManager(m *DBManager) {
	globalManager = m
}

// SetInstances (For testing purposes only) 设置实例
func (m *DBManager) SetInstances(instances map[string]*DBInstance) {
	m.instances = instances
}

// SetDefaultDB (For testing purposes only) 设置默认数据库
func (m *DBManager) SetDefaultDB(name string) {
	m.defaultDB = name
}

// DB 返回数据库实例
func (m *DBInstance) DB() *gorm.DB {
	return m.db
}

// NewDBInstance 创建一个新的DBInstance
func NewDBInstance(db *gorm.DB, conf *Config) *DBInstance {
	return &DBInstance{
		db:   db,
		Conf: conf,
	}
}
