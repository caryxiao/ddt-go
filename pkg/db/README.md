# Database Manager (`pkg/db`)

`pkg/db` 是一个强大且灵活的数据库连接管理包，基于 GORM 构建。它旨在简化Go应用程序中对多个数据库（如MySQL, PostgreSQL）的管理，并提供统一的API来处理连接、事务和健康检查。

## ✨ 主要特性

- **多数据库支持**: 在单个应用程序中轻松管理多个数据库连接（例如，主库、从库、不同业务的数据库）。
- **单例模式**: 采用线程安全的单例模式来管理数据库连接池，确保全局只有一个管理器实例。
- **GORM集成**: 完全基于 GORM，享受其强大的 ORM 功能。
- **自定义日志**: 自动集成 `pkg/logger`，提供结构化、上下文感知的SQL日志。
- **连接池管理**: 简化了对底层 `sql.DB` 连接池的配置 (`MaxOpenConns`, `MaxIdleConns`, `ConnMaxLifetime`)。
- **事务支持**: 提供便捷的事务处理方法，支持自动提交和回滚。
- **健康检查**: 内置 `Ping` 方法，可一次性检查所有数据库连接的状态。
- **安全关闭**: 提供 `Close` 方法，确保在应用程序退出时安全地关闭所有连接。
- **可测试性**: 提供了测试辅助函数，便于在单元测试中进行模拟(mock)。

## 📁 目录结构

```
pkg/db/
├── connector.go         # 数据库连接、初始化和核心管理逻辑
├── connector_test.go    # 单元测试文件
├── types.go             # 数据库配置和管理器相关的结构体定义
└── README.md            # 本文档
```

## 🚀 快速开始

### 1. 配置

在您的 `config.toml` 文件中，按以下结构配置您的数据库。您可以定义多个数据库实例，并指定一个默认实例。

```toml
[database]
# 指定默认使用的数据库连接
default = "master"

# 'db' table 下可以定义多个数据库实例
[database.dbs.master]
driver = "mysql"
host = "127.0.0.1"
port = 3306
user = "root"
password = "your_password"
db_name = "my_app_db"
charset = "utf8mb4"
max_conns = 100
max_idle = 20
max_life = "1h" # 连接最大生命周期
logger_level = "info" # 日志级别 (debug, info, warn, error, silent)
slow_threshold = "200ms" # 慢查询阈值

[database.dbs.slave]
driver = "mysql"
host = "127.0.0.1"
port = 3307
user = "readonly_user"
password = "your_password"
db_name = "my_app_db"
charset = "utf8mb4"
max_conns = 50
max_idle = 10
max_life = "1h"
logger_level = "warn"
slow_threshold = "500ms"
```

### 2. Go结构体定义

确保您的配置结构体能够正确映射TOML配置。

```go
// internal/config/config.go

import (
    "github.com/caryxiao/ddt-go/pkg/db"
    // ...其他包
)

type Config struct {
    // ...
    Database *db.MultiDBConfig `mapstructure:"database"`
    // ...
}
```

### 3. 初始化

在您的应用程序启动时，调用 `InitMultiDB` 来初始化数据库管理器。这个操作是线程安全的，并且只会执行一次。

```go
package main

import (
    "log"
    "github.com/your_project/internal/config"
    "github.com/caryxiao/ddt-go/pkg/db"
)

func main() {
    // 1. 加载您的配置
    appConfig, err := config.LoadConfig("./configs/config.toml")
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // 2. 初始化数据库管理器
    db.InitMultiDB(appConfig.Database)

    // (可选) 在程序退出时安全关闭连接
    defer func() {
        if errs := db.CloseAll(); len(errs) > 0 {
            log.Printf("Failed to close some database connections: %v", errs)
        }
    }()

    // ... 启动您的应用程序 ...
}
```

## 📖 使用方法

### 获取数据库连接

您可以按名称获取特定的数据库连接，或者直接获取默认连接。

```go
// 获取默认数据库连接 (在配置中指定的 'default')
defaultDB := db.GetDefault()
if defaultDB != nil {
    // 使用 defaultDB 进行 GORM 操作
    var user User
    defaultDB.First(&user, 1)
}

// 按名称获取特定的数据库连接
slaveDB := db.GetDB("slave")
if slaveDB != nil {
    // 使用 slaveDB 进行只读操作
    var users []User
    slaveDB.Find(&users)
}
```

### 执行事务

使用 `Transaction` 方法可以轻松地执行事务操作。它会自动处理 `commit` 和 `rollback`。

```go
import (
    "context"
    "fmt"
    "github.com/caryxiao/ddt-go/pkg/db"
)

func updateUserBalance(ctx context.Context, userID int64, amount int) error {
    // 在 "master" 数据库上执行事务
    err := db.Transaction(ctx, "master", func(tx *gorm.DB) error {
        // 在这个函数内的所有数据库操作都在同一个事务中

        var user User
        if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, userID).Error; err != nil {
            // 返回错误，事务将自动回滚
            return err
        }

        user.Balance += amount
        if err := tx.Save(&user).Error; err != nil {
            return err
        }

        // 记录交易日志
        log := TransactionLog{UserID: userID, Amount: amount}
        if err := tx.Create(&log).Error; err != nil {
            return err
        }

        // 函数正常返回，事务将自动提交
        return nil
    })

    if err != nil {
        return fmt.Errorf("transaction failed: %w", err)
    }
    return nil
}
```

### 健康检查

您可以检查所有已配置数据库的连接状态，这在实现应用的健康检查端点时非常有用。

```go
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
    status := db.PingAll()
    hasError := false
    
    for name, err := range status {
        if err != nil {
            log.Printf("Database '%s' is down: %v", name, err)
            hasError = true
        }
    }

    if hasError {
        http.Error(w, "Database connection error", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusOK)
    w.Write([]byte("All database connections are healthy."))
}
```

## 🧪 单元测试

该包支持通过 `go-sqlmock` 进行单元测试。您可以通过注入一个模拟的 `DBManager` 来测试您的业务逻辑，而无需连接到真实的数据库。

```go
import (
    "testing"
    "github.com/DATA-DOG/go-sqlmock"
    "github.com/stretchr/testify/require"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "github.com/caryxiao/ddt-go/pkg/db"
)

// 创建一个模拟的 GORM DB 实例
func newMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
    sqlDB, mock, err := sqlmock.New()
    require.NoError(t, err)

    gormDB, err := gorm.Open(mysql.New(mysql.Config{
        Conn:                      sqlDB,
        SkipInitializeWithVersion: true,
    }), &gorm.Config{})
    require.NoError(t, err)
    return gormDB, mock
}

// 设置模拟的 DBManager
func setupMockManager(t *testing.T) sqlmock.Sqlmock {
    mockDB, mock := newMockDB(t)

    // 使用测试辅助函数注入模拟的管理器
    manager := &db.DBManager{}
    manager.SetInstances(map[string]*db.DBInstance{
        "master": db.NewDBInstance(mockDB, &db.Config{}),
    })
    manager.SetDefaultDB("master")
    db.SetManager(manager)

    return mock
}

func TestMyService(t *testing.T) {
    mock := setupMockManager(t)

    // 设置您的期望
    mock.ExpectBegin()
    mock.ExpectExec("UPDATE `users`").WillReturnResult(sqlmock.NewResult(1, 1))
    mock.ExpectCommit()

    // 调用您的业务逻辑
    err := MyDatabaseService()
    require.NoError(t, err)

    // 验证所有期望是否都已满足
    require.NoError(t, mock.ExpectationsWereMet())
}
```

## 🤝 贡献

欢迎通过提交Issue和Pull Request来改进此包。
