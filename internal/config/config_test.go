package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	cfgpkg "github.com/caryxiao/ddt-go/internal/config"
)

const sampleToml = `
[app]
name = "ddt-go"
env = "development"
version = "0.0.1"

[logger]
service_name = "ddt-go"
mode = "console"
path = "logs"
level = "debug"
compress = false
keep_days = 30

[database]
default = "default"
[database.db.default]
driver = "mysql"
host = "localhost"
port = 3306
user = "root"
password = "123456"
db_name = "test"
logger_level = "debug"
table_prefix = ""
read_only = false
slow_threshold = 100
charset = "utf8mb4"
max_conns = 100
max_idle = 10
max_life = "1h"

[kvstore]
type = "redis"
[kvstore.redis]
addrs = ["localhost:6379"]
password = ""
db = 0
pool_size = 10
min_idle_conns = 3
max_retries = 3
dial_timeout = "5s"
read_timeout = "3s"
write_timeout = "3s"
idle_timeout = "1m"
cluster = false
`

// writeTempConfig writes a TOML config to the given directory and returns the full path
func writeTempConfig(t *testing.T, dir, rel string) string {
	t.Helper()
	full := filepath.Join(dir, rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, []byte(sampleToml), 0o644))
	return full
}

func TestLoadConfig_WithExplicitPath(t *testing.T) {
	cfgpkg.ResetForTest()
	dir := t.TempDir()
	cfgPath := writeTempConfig(t, dir, "my/config.toml")

	cfg, err := cfgpkg.LoadConfig(cfgPath)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	require.Equal(t, "ddt-go", cfg.App.Name)
	require.Equal(t, "development", cfg.App.Env)
	require.Equal(t, "default", cfg.Database.Default)
}

func TestResolveConfigPath_FromEnv(t *testing.T) {
	cfgpkg.ResetForTest()
	dir := t.TempDir()
	cfgPath := writeTempConfig(t, dir, "env/config.toml")

	require.NoError(t, os.Setenv("DDT_CONFIG_FILE", cfgPath))
	defer os.Unsetenv("DDT_CONFIG_FILE")

	path, err := cfgpkg.ResolveConfigPath()
	require.NoError(t, err)
	require.Equal(t, cfgPath, path)
}

func TestResolveConfigPath_DefaultSearch(t *testing.T) {
	cfgpkg.ResetForTest()
	dir := t.TempDir()
	cwd, _ := os.Getwd()
	defer os.Chdir(cwd)
	require.NoError(t, os.Chdir(dir))

	cfgPath := writeTempConfig(t, dir, filepath.Join("configs", "config.toml"))

	path, err := cfgpkg.ResolveConfigPath()
	require.NoError(t, err)
	require.Equal(t, cfgPath, filepath.Join(dir, path))
}

func TestGet_WithSetConfigPath(t *testing.T) {
	cfgpkg.ResetForTest()
	dir := t.TempDir()
	cfgPath := writeTempConfig(t, dir, "configs/config.toml")
	cfgpkg.SetConfigPath(cfgPath)

	cfg, err := cfgpkg.Get()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	require.Equal(t, "ddt-go", cfg.App.Name)
}

func TestGet_DefaultResolve(t *testing.T) {
	cfgpkg.ResetForTest()
	dir := t.TempDir()
	cwd, _ := os.Getwd()
	defer os.Chdir(cwd)
	require.NoError(t, os.Chdir(dir))
	_ = writeTempConfig(t, dir, filepath.Join("configs", "config.toml"))

	cfg, err := cfgpkg.Get()
	require.NoError(t, err)
	require.Equal(t, "ddt-go", cfg.App.Name)
}

func TestInit(t *testing.T) {
	cfgpkg.ResetForTest()
	dir := t.TempDir()
	cfgPath := writeTempConfig(t, dir, "app.toml")
	cfg, err := cfgpkg.Init(cfgPath)
	require.NoError(t, err)
	require.Equal(t, "ddt-go", cfg.App.Name)

	// subsequent Get uses the initialized instance
	got, err := cfgpkg.Get()
	require.NoError(t, err)
	require.Equal(t, cfg, got)
}

func TestGet_NotFound(t *testing.T) {
	cfgpkg.ResetForTest()
	_, err := cfgpkg.Get()
	require.Error(t, err)
}
