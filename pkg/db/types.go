package db

import (
	"sync"
	"time"

	"gorm.io/gorm"
)

type Config struct {
	Driver        string        `toml:"driver" mapstructure:"driver" json:"driver"`                         // 数据库驱动
	Host          string        `toml:"host" mapstructure:"host" json:"host"`                               // 数据库主机
	Port          int           `toml:"port" mapstructure:"port" json:"port"`                               // 数据库端口
	User          string        `toml:"user" mapstructure:"user" json:"user"`                               // 数据库用户
	Password      string        `toml:"password" mapstructure:"password" json:"password"`                   // 数据库密码
	DBName        string        `toml:"db_name" mapstructure:"db_name" json:"db_name"`                      // 数据库名称
	SSLMode       string        `toml:"ssl_mode" mapstructure:"ssl_mode" json:"ssl_mode"`                   // 数据库SSL模式
	Charset       string        `toml:"charset" mapstructure:"charset" json:"charset"`                      // 数据库字符集, 默认utf8mb4
	MaxConns      int           `toml:"max_conns" mapstructure:"max_conns" json:"max_conns"`                // 数据库最大连接数
	MaxIdle       int           `toml:"max_idle" mapstructure:"max_idle" json:"max_idle"`                   // 数据库最大空闲连接数
	MaxLife       time.Duration `toml:"max_life" mapstructure:"max_life" json:"max_life"`                   // 数据库连接最大生命周期
	TablePrefix   string        `toml:"table_prefix" mapstructure:"table_prefix" json:"table_prefix"`       // 表前缀
	LoggerLevel   string        `toml:"logger_level" mapstructure:"logger_level" json:"logger_level"`       // 日志级别
	SlowThreshold time.Duration `toml:"slow_threshold" mapstructure:"slow_threshold" json:"slow_threshold"` // 慢查询阈值, 单位毫秒
	ReadOnly      bool          `toml:"read_only" mapstructure:"read_only" json:"read_only"`                // 是否只读连接, 如果为true, 则使用只读连接
}

type MultiDBConfig struct {
	Default string            `toml:"default" mapstructure:"default" json:"default"` // 默认数据库
	DBs     map[string]Config `toml:"db" mapstructure:"db" json:"db"`                // 数据库列表
}

type DBInstance struct {
	db   *gorm.DB // 数据库连接
	Conf *Config  // 数据库配置
}

type DBManager struct {
	instances map[string]*DBInstance // 数据库实例列表
	defaultDB string                 // 默认数据库
	mu        sync.RWMutex           // 互斥锁
}
