package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/caryxiao/ddt-go/pkg/db"
	"github.com/caryxiao/ddt-go/pkg/kvstore"
	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/spf13/viper"
)

var (
	instance *Config
	cfgOnce  sync.Once
	CfgFile  string
	mu       sync.Mutex
)

type Config struct {
	App      *AppCfg           `mapstructure:"app"`      // 项目配置
	Logger   *logger.LogConf   `mapstructure:"logger"`   // 日志配置
	Database *db.MultiDBConfig `mapstructure:"database"` // 数据库配置
	KvStore  *kvstore.Config   `mapstructure:"kvstore"`  // 缓存配置
}

type AppCfg struct {
	Name    string `mapstructure:"name"`    // 应用名称
	Env     string `mapstructure:"env"`     // 环境
	Version string `mapstructure:"version"` // 版本
}

// GetEnv 获取环境
func (c *AppCfg) GetEnv() string { return c.Env }

// GetVersion 获取版本
func (c *AppCfg) GetVersion() string { return c.Version }

// IsDev 是否为开发环境
func (c *AppCfg) IsDev() bool { return c.Env == "development" }

// IsTest 是否为测试环境
func (c *AppCfg) IsTest() bool { return c.Env == "testing" }

// IsProd 是否为生产环境
func (c *AppCfg) IsProd() bool { return c.Env == "production" }

// IsLocal 是否为本地环境
func (c *AppCfg) IsLocal() bool { return c.Env == "local" }

// DefaultConfig 默认配置
func DefaultConfig() *Config { return &Config{} }

// LoadConfig 读取并解析给定路径的配置文件（不涉及单例）
func LoadConfig(path string) (*Config, error) {
	// 检查配置文件是否存在
	if stat, err := os.Stat(path); err != nil || stat.IsDir() {
		return nil, errors.New("config file not found: " + path)
	}

	// 使用独立的 viper 实例，避免全局状态污染
	v := viper.New()

	// 根据文件后缀判断配置文件类型
	ext := filepath.Ext(path)
	switch ext {
	case ".yaml", ".yml":
		v.SetConfigType("yaml")
	case ".json":
		v.SetConfigType("json")
	case ".toml":
		v.SetConfigType("toml")
	case ".ini":
		v.SetConfigType("ini")
	default:
		// 返回自定义错误， error类型
		return nil, errors.New("unsupported file extension: " + ext + " for config file: " + path)
	}

	v.SetConfigFile(path)
	v.AutomaticEnv()
	v.SetEnvPrefix("DDT")
	replacer := strings.NewReplacer(".", "_")
	v.SetEnvKeyReplacer(replacer)

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	cfg := DefaultConfig()
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// ResolveConfigPath 解析配置文件路径，优先级：
// 1) 显式传入的 paths（第一个存在的）
// 2) 环境变量 DDT_CONFIG_FILE 或 DDT_CONFIG
// 3) 默认搜索路径：configs/config.toml, config.toml, etc/config.toml
func ResolveConfigPath(paths ...string) (string, error) {
	candidates := make([]string, 0, len(paths)+5)
	for _, p := range paths {
		if p != "" {
			candidates = append(candidates, p)
		}
	}
	if env := os.Getenv("DDT_CONFIG_FILE"); env != "" {
		candidates = append(candidates, env)
	}
	if env := os.Getenv("DDT_CONFIG"); env != "" {
		candidates = append(candidates, env)
	}
	candidates = append(candidates,
		"configs/config.toml",
		"config.toml",
		"etc/config.toml",
	)
	for _, p := range candidates {
		if stat, err := os.Stat(p); err == nil && !stat.IsDir() {
			return p, nil
		}
	}
	return "", errors.New("no config file found in default locations; set DDT_CONFIG_FILE or call Init(path)")
}

// SetConfigPath 设置全局配置文件路径（线程安全）
func SetConfigPath(path string) { mu.Lock(); CfgFile = path; mu.Unlock() }

// Init 初始化配置（单例），显式传入路径
func Init(path string) (*Config, error) {
	SetConfigPath(path)
	cfg, err := LoadConfig(path)
	if err != nil {
		return nil, err
	}
	mu.Lock()
	instance = cfg
	mu.Unlock()
	return cfg, nil
}

// Get 获取单例配置：
// - 若已初始化则直接返回
// - 若未初始化则尝试通过 cfgFile 或默认搜索路径加载
func Get() (*Config, error) {
	mu.Lock()
	existing := instance
	path := CfgFile
	mu.Unlock()
	if existing != nil {
		return existing, nil
	}

	// 如果未设置 cfgFile，则按默认路径解析
	if path == "" {
		var err error
		path, err = ResolveConfigPath()
		if err != nil {
			return nil, err
		}
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		return nil, err
	}
	// 只设置一次实例
	cfgOnce.Do(func() {
		mu.Lock()
		instance = cfg
		mu.Unlock()
	})
	return instance, nil
}

// ResetForTest 仅用于测试：重置单例状态
func ResetForTest() {
	mu.Lock()
	defer mu.Unlock()
	instance = nil
	CfgFile = ""
	cfgOnce = sync.Once{}
}
