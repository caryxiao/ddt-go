# DDT-GO

DDT-GO 是一个基于 Go 语言开发的 Web3 区块链数据处理和积分计算系统，专门用于监听、解析区块链事件日志，并基于用户持仓时间计算积分奖励。

## 🏗️ 系统架构

### 整体架构设计

采用 Clean Architecture 设计模式，项目结构清晰，层次分明：

```
.
├── cmd/                           # 命令行工具
│   ├── root.go                   # 根命令
│   ├── migrate.go                # 数据库迁移工具
│   ├── preBatchTask.go           # 预处理批量任务
│   ├── processLogs.go            # 日志处理命令
│   ├── eventTimeUpdater.go       # 事件时间更新工具
│   └── calcuPoints.go            # 积分计算命令
├── configs/                      # 配置文件
│   └── config.development.toml   # 开发环境配置
├── db/migrations/                # 数据库迁移文件
├── internal/                     # 内部代码
│   ├── blockchain/              # 区块链服务层
│   │   ├── sync_service.go      # 区块链同步服务
│   │   ├── log_parsing_service.go # 日志解析服务
│   │   ├── calculation_points_service.go # 积分计算服务
│   │   ├── event_time_batch_service.go # 事件时间批处理服务
│   │   └── batch_task_generator.go # 批量任务生成器
│   ├── config/                  # 配置管理
│   ├── domain/                  # 领域层
│   │   ├── network.go           # 网络模型
│   │   ├── token.go             # 代币模型
│   │   ├── token_balance_ledger.go # 代币余额账本
│   │   ├── points_ledger.go     # 积分账本
│   │   └── ...                  # 其他业务模型
│   ├── interfaces/              # 接口层
│   │   ├── repositories/        # 数据访问接口
│   │   └── service/             # 服务接口
│   ├── persistence/             # 数据持久化层
│   │   └── gorm/               # GORM 实现
│   └── wire/                    # 依赖注入配置
├── pkg/                         # 可复用包
│   ├── db/                      # 数据库连接
│   ├── ethclient/               # 以太坊客户端
│   ├── kvstore/                 # 键值存储
│   ├── logger/                  # 日志组件
│   ├── circuitbreaker/          # 熔断器
│   ├── adaptive/                # 自适应批处理优化器
│   └── timeutil/                # 时间工具
└── main.go                      # 程序入口
```

### 核心组件

#### 1. 区块链同步服务 (SyncService)
- 负责从区块链网络同步区块数据
- 支持多链同步（Ethereum、BSC、Polygon等）
- 实现断点续传和错误重试机制

#### 2. 日志解析服务 (LogParsingService)
- 解析区块链事件日志
- 支持 ERC20 Transfer 事件解析
- 异步更新事件时间戳
- 实现 WaitGroup 同步机制和优雅关闭

#### 3. 积分计算服务 (CalculationPointsService)
- 基于用户持仓时间计算积分
- 支持持续持有积分计算
- 实现零积分记录存储（避免重复计算）

#### 4. 事件时间批处理服务 (EventTimeBatchService)
- 批量更新事件时间戳
- 智能缓存机制减少 RPC 调用
- 熔断器保护防止大量失败操作

## 🚀 功能特性

- 🔄 **多链支持**: 支持 Ethereum、BSC、Polygon 等 EVM 兼容链
- 📊 **智能解析**: 根据 ABI 自动解析合约事件
- 💾 **数据存储**: 支持 MySQL/PostgreSQL 数据库
- 🎯 **积分计算**: 基于持仓时间的智能积分计算系统
- 🔧 **灵活配置**: 支持多环境配置管理
- 📈 **监控支持**: 内置日志和性能监控
- 🏗️ **依赖注入**: 使用 Google Wire 进行依赖管理
- ⚡ **高性能**: 批量处理、异步操作、智能缓存
- 🛡️ **容错机制**: 熔断器、重试机制、优雅关闭

## 📋 环境要求

- Go 1.19+
- MySQL 5.7+ / PostgreSQL 12+
- Redis (用于缓存)
- 区块链节点 RPC 访问权限

## 🔧 安装与配置

### 1. 克隆项目

```bash
git clone https://github.com/caryxiao/ddt-go.git
cd ddt-go
go mod download
```

### 2. 配置文件

复制并修改配置文件：

```bash
cp configs/config.development.toml configs/config.production.toml
```

配置示例：

```toml
[app]
name = "ddt-go"
env = "development"
version = "0.0.1"

[logger]
service_name = "ddt-go"
mode = "console"  # console 或 file
level = "debug"   # debug, info, warn, error
path = "logs"
keep_days = 30

[database]
default = "default"
[database.db.default]
driver = "mysql"
host = "localhost"
port = 3306
user = "root"
password = "your_password"
db_name = "web3_ddt"
max_conns = 100
max_idle = 10
max_life = "1h"

[kvstore]
type = "redis"  # memory 或 redis
[kvstore.redis]
addrs = ["localhost:6379"]
password = ""
db = 0
pool_size = 10
```

### 3. 数据库初始化

```bash
# 执行数据库迁移
go run main.go migrate up --config configs/config.development.toml

# 查看迁移状态
go run main.go migrate status --config configs/config.development.toml
```

## 📖 命令使用指南

### 基础命令

```bash
# 查看帮助
go run main.go --help

# 查看版本信息
go run main.go --version
```

### 数据库迁移命令

```bash
# 向上迁移（创建/更新表结构）
go run main.go migrate up --config configs/config.development.toml

# 回滚迁移
go run main.go migrate down --steps 1 --config configs/config.development.toml

# 查看迁移状态
go run main.go migrate status --config configs/config.development.toml

# 强制设置迁移版本
go run main.go migrate force --version 8 --config configs/config.development.toml

# 迁移到指定版本
go run main.go migrate goto --version 5 --config configs/config.development.toml

# 删除所有表（危险操作）
go run main.go migrate drop --config configs/config.development.toml
```

### 区块链数据处理命令

```bash
# 预处理生成批量任务
go run main.go preBatchTask --networkID=1 --config configs/config.development.toml

# 处理区块链日志
go run main.go processLogs --networkID=1 --maxBatches=10 --config configs/config.development.toml

# 批量更新事件时间
go run main.go event-time-updater --network=1 --batch-size=1000 --max-cache=10000 --timeout=30m --config configs/config.development.toml
```

### 积分计算命令

```bash
# 执行积分计算
go run main.go calcuPoints --config configs/config.development.toml
```

## 🧮 积分计算逻辑

### 核心算法

积分计算基于用户的代币持仓时间，采用以下公式：

```
积分 = 余额 × 持仓时间（小时）× 积分系数
```

### 计算流程

#### 1. 数据准备阶段

- **账户分组**: 按网络ID和账户地址对余额记录进行分组
- **有效性过滤**: 排除 `event_time` 为空的记录（确保数据完整性）
- **去重处理**: 获取已计算的积分记录ID，避免重复计算

#### 2. 积分计算阶段

**2.1 期间积分计算**

对于每个余额变动期间：

```go
// 计算持仓时间（小时）
holdingHours := (nextEventTime - currentEventTime) / 3600

// 计算积分
if holdingHours >= 1.0/60 { // 至少1分钟
    points := balance × holdingHours × 1.0
} else {
    points := 0 // 持仓时间过短，积分为0
}
```

**2.2 持续持有积分计算**

当没有新的余额记录时，基于最后一个积分记录计算持续持有积分：

```go
// 检查距离上次计算的时间
timeSinceLastCalculation := currentTime - lastCalculationEndTime

if timeSinceLastCalculation >= 1小时 {
    // 计算持续持有积分
    continuousPoints := lastBalance × timeSinceLastCalculation × 1.0
}
```

#### 3. 记录存储阶段

- **完整记录**: 即使积分为0（持仓时间过短），也会创建记录
- **避免重复**: 通过记录ID跟踪，防止重复计算
- **批量操作**: 使用批量插入提高性能

### 积分计算特性

#### ✅ 数据完整性
- 所有余额变动都有对应的积分记录
- 持仓时间过短的记录也会保存（积分为0）
- 避免数据丢失和重复计算

#### ⚡ 计算效率
- 智能跳过已计算的记录
- 批量处理提高性能
- 仅在必要时进行持续积分计算

#### 💰 持续收益
- 支持长期持仓的持续积分计算
- 基于最后积分记录的时间点继续计算
- 自动处理跨时间段的积分累积

#### ⏰ 时间控制
- 最小持仓时间：1分钟
- 持续积分计算间隔：1小时
- 精确到秒的时间计算

### 积分记录结构

```sql
CREATE TABLE points_ledger (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    network_id BIGINT NOT NULL,
    account_address VARCHAR(42) NOT NULL,
    token_address VARCHAR(42) NOT NULL,
    balance_start DECIMAL(65,0) NOT NULL,
    balance_end DECIMAL(65,0) NOT NULL,
    calculation_start_time TIMESTAMP NOT NULL,
    calculation_end_time TIMESTAMP NOT NULL,
    holding_hours DECIMAL(10,2) NOT NULL,
    change_points DECIMAL(20,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

## 🔄 系统工作流程

### 1. 数据同步流程

```mermaid
graph TD
    A[启动预处理任务] --> B[生成批量同步任务]
    B --> C[同步区块数据]
    C --> D[解析事件日志]
    D --> E[存储余额变动记录]
    E --> F[异步更新事件时间]
```

### 2. 积分计算流程

```mermaid
graph TD
    A[启动积分计算] --> B[获取账户分组]
    B --> C[过滤有效账户]
    C --> D[检查已计算记录]
    D --> E[计算期间积分]
    E --> F[计算持续积分]
    F --> G[批量存储积分记录]
```

## 🛠️ 开发指南

### 添加新功能

1. 在 `internal/domain/` 中定义实体模型
2. 在 `internal/interfaces/repositories/` 中定义接口
3. 在 `internal/persistence/gorm/` 中实现数据访问
4. 在 `internal/blockchain/` 中实现业务逻辑
5. 在 `internal/wire/` 中配置依赖注入
6. 在 `cmd/` 中添加命令行接口

### 运行测试

```bash
go test ./...
```

### 构建项目

```bash
# 开发环境构建
go build -o bin/ddt-go main.go

# 生产环境构建
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/ddt-go main.go
```

### Wire 依赖注入

```bash
# 安装 wire 工具
go install github.com/google/wire/cmd/wire@latest

# 生成依赖注入代码
wire gen ./internal/wire
```

## 🐳 部署

### Docker 部署

```dockerfile
FROM golang:1.19-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o ddt-go main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=builder /app/ddt-go .
COPY --from=builder /app/configs ./configs
COPY --from=builder /app/db ./db
CMD ["./ddt-go"]
```

### 生产环境

1. 设置环境变量 `DDT_ENV=production`
2. 配置生产数据库和Redis
3. 启动应用：`./ddt-go --config configs/config.production.toml`

## 📊 监控与日志

### 日志级别
- `debug`: 详细调试信息
- `info`: 一般信息
- `warn`: 警告信息
- `error`: 错误信息

### 关键指标
- 处理的账户数量
- 计算的积分记录数
- 处理时间和性能指标
- 错误率和重试次数

## 🤝 贡献

欢迎贡献代码！请遵循以下步骤：

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

## 📄 许可证

本项目采用 MIT 许可证。详见 [LICENSE](LICENSE) 文件。

## 🔗 技术栈

- **语言**: Go 1.19+
- **框架**: Cobra CLI
- **数据库**: GORM ORM
- **依赖注入**: Google Wire
- **配置管理**: Viper
- **日志**: Zap
- **缓存**: Redis
- **区块链**: go-ethereum
- **测试**: Testify

## 📞 联系方式

如有问题或建议，请通过以下方式联系：

- GitHub Issues: [https://github.com/caryxiao/ddt-go/issues](https://github.com/caryxiao/ddt-go/issues)
- Email: caryxiao1989@gmail.com

---

**DDT-GO** - 让 Web3 数据处理和积分计算变得简单高效！
