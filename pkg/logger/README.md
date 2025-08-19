# Logger 日志库

一个基于 [Uber Zap](https://github.com/uber-go/zap) 的高性能、生产级 Go 日志库，专为微服务架构设计，提供 gRPC 深度集成和上下文感知的日志记录功能。

## 🌟 特性

### 核心特性
- **高性能**：基于 Uber Zap，零内存分配的结构化日志
- **生产级**：支持日志轮转、压缩、分级输出
- **上下文感知**：支持全链路日志追踪，自动传递 trace_id、user_id 等字段
- **gRPC 集成**：自动记录 gRPC 调用的详细信息，包括请求耗时、状态码等
- **可配置**：支持多种输出模式和自定义行为
- **接口抽象**：业务代码与具体日志库解耦

### gRPC 特性
- 🚀 **自动化日志记录**：通过拦截器自动记录所有 gRPC 调用
- 📊 **性能监控**：自动记录请求耗时、状态码、服务信息
- 🔗 **分布式追踪**：通过 gRPC metadata 自动传递 context tags
- ⚙️ **可定制**：支持自定义日志级别映射、决策器等

## 📦 安装

```bash
go get github.com/caryxiao/ddt-go/pkg/logger
```

## 🚀 快速开始

### 1. 基本使用

```go
package main

import (
    "github.com/caryxiao/ddt-go/pkg/logger"
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

func main() {
    // 配置日志
    config := logger.LogConf{
        ServiceName: "my-service",
        Mode:        "console",  // 开发环境使用 console，生产环境使用 volume
        Level:       "info",
        Path:        "logs",     // 仅在 volume 模式下需要
        Compress:    true,       // 是否压缩旧日志文件
        KeepDays:    7,         // 日志保留天数
    }
    
    // 初始化日志器
    log, err := zap_impl.Init(config)
    if err != nil {
        panic(err)
    }
    
    // 记录日志
    log.Infof("服务启动成功，监听端口：%d", 8080)
    log.Warnf("这是一个警告消息")
    log.Errorf("这是一个错误消息")
}
```

### 2. gRPC 服务集成

```go
package main

import (
    "google.golang.org/grpc"
    "github.com/caryxiao/ddt-go/pkg/logger"
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
    grpcLogger "github.com/caryxiao/ddt-go/pkg/logger/zap_impl/grpc"
)

func main() {
    // 从配置文件读取配置（推荐方式）
    config := logger.LogConf{
        ServiceName: "grpc-service",
        Mode:        "volume",
        Level:       "info",
        Path:        "/var/log/myapp",
        Compress:    true,
        KeepDays:    7,
    }
    log := zap_impl.MustInit(config) // 启动时失败直接 panic
    
    // 创建 gRPC 服务器，集成日志拦截器
    server := grpc.NewServer(
        grpc.ChainUnaryInterceptor(
            grpcLogger.UnaryServerTagsInterceptor(),     // 提取 context tags
            grpcLogger.UnaryServerInterceptor(log),      // 记录日志
        ),
        grpc.ChainStreamInterceptor(
            grpcLogger.StreamServerTagsInterceptor(),    // 流式调用的 tags 提取
            grpcLogger.StreamServerInterceptor(log),     // 流式调用的日志记录
        ),
    )
    
    // 注册服务...
    // server.Serve(lis)
}
```

### 3. gRPC 客户端集成

```go
package main

import (
    "context"
    "google.golang.org/grpc"
    "github.com/caryxiao/ddt-go/pkg/logger"
    grpcLogger "github.com/caryxiao/ddt-go/pkg/logger/zap_impl/grpc"
)

func main() {
    // 创建 gRPC 客户端连接，集成 tags 传递拦截器
    conn, err := grpc.Dial("localhost:8080",
        grpc.WithUnaryInterceptor(grpcLogger.UnaryClientTagsInterceptor()),
        grpc.WithStreamInterceptor(grpcLogger.StreamClientTagsInterceptor()),
        grpc.WithInsecure(),
    )
    if err != nil {
        panic(err)
    }
    defer conn.Close()
    
    // 创建 context 并添加 tags
    ctx := context.Background()
    tags := logger.NewTags()
    tags.Set("trace_id", "abc-123")
    tags.Set("user_id", "user-456")
    ctx = logger.SetInContext(ctx, tags)
    
    // 调用 gRPC 服务，tags 会自动传递到服务端
    client := pb.NewMyServiceClient(conn)
    resp, err := client.GetUser(ctx, &pb.GetUserRequest{UserId: "123"})
}
```

### 4. HTTP 服务集成（标准库）

```go
package main

import (
    "net/http"
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
    httpLogger "github.com/caryxiao/ddt-go/pkg/logger/zap_impl/http"
)

func main() {
    // 推荐：从配置文件读取配置
    config := logger.LogConf{
        ServiceName: "http-service",
        Mode:        "console", // 开发环境用 console
        Level:       "debug",
    }
    log := zap_impl.MustInit(config)
    
    // 创建 HTTP 路由
    mux := http.NewServeMux()
    mux.HandleFunc("/users", getUsersHandler)
    
    // 应用中间件
    handler := httpLogger.TracingMiddleware(
        httpLogger.LoggingMiddleware(log)(mux),
    )
    
    // 启动服务器
    http.ListenAndServe(":8080", handler)
}

func getUsersHandler(w http.ResponseWriter, r *http.Request) {
    // 处理器中可以获取到自动设置的 context tags
    // 如 X-Trace-ID, X-Request-ID, X-User-ID 等头信息
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("Users data"))
}
```

### 5. Gin 框架集成

```go
package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
    httpLogger "github.com/caryxiao/ddt-go/pkg/logger/zap_impl/http"
)

func main() {
    // 从配置读取（推荐方式）
    config := logger.LogConf{
        ServiceName: "gin-service",
        Mode:        "volume",
        Level:       "info",
        Path:        "/var/log/gin",
        Compress:    true,
        KeepDays:    15,
    }
    log := zap_impl.MustInit(config)
    
    // 创建 Gin 路由（禁用默认日志）
    gin.SetMode(gin.ReleaseMode)
    router := gin.New()
    
    // 应用中间件（顺序很重要）
    router.Use(httpLogger.GinTracingMiddleware())           // 1. 提取追踪信息
    router.Use(httpLogger.GinRecoveryMiddleware(log))       // 2. 错误恢复
    router.Use(httpLogger.GinLoggingMiddleware(log))        // 3. 请求日志
    
    // 定义路由
    v1 := router.Group("/api/v1")
    {
        v1.GET("/users", getUsersHandler)
        v1.POST("/users", createUserHandler)
        v1.GET("/users/:id", getUserHandler)
    }
    
    // 启动服务器
    router.Run(":8080")
}

func getUsersHandler(c *gin.Context) {
    // 可以从 context 中获取自动设置的 tags
    tags := logger.Extract(c.Request.Context())
    
    // 业务逻辑...
    c.JSON(http.StatusOK, gin.H{
        "users":    []string{"user1", "user2"},
        "trace_id": tags.Values()["trace_id"], // 返回 trace_id 给客户端
    })
}

func createUserHandler(c *gin.Context) {
    // 添加业务相关的 tags
    ctx := zap_impl.WithUserID(c.Request.Context(), "new-user-123")
    c.Request = c.Request.WithContext(ctx)
    
    // 业务逻辑...
    c.JSON(http.StatusCreated, gin.H{"message": "User created"})
}

func getUserHandler(c *gin.Context) {
    userID := c.Param("id")
    
    // 设置用户相关的 tags
    ctx := zap_impl.WithUserID(c.Request.Context(), userID)
    c.Request = c.Request.WithContext(ctx)
    
    // 业务逻辑...
    c.JSON(http.StatusOK, gin.H{"user": "user-" + userID})
}
```

### 6. 其他 HTTP 框架集成

我们的 logger 基于标准的 `http.Handler` 接口，可以轻松集成到任何 Go HTTP 框架中：

#### Echo 框架

```go
package main

import (
    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
    httpLogger "github.com/caryxiao/ddt-go/pkg/logger/zap_impl/http"
)

func main() {
    log, _ := zap_impl.NewProductionLogger("echo-service", "/var/log/echo")
    
    e := echo.New()
    
    // 禁用 Echo 默认日志
    e.HideBanner = true
    e.HidePort = true
    
    // 使用我们的日志中间件
    e.Use(echo.WrapMiddleware(httpLogger.TracingMiddleware))
    e.Use(echo.WrapMiddleware(httpLogger.LoggingMiddleware(log)))
    
    // 定义路由
    e.GET("/users", func(c echo.Context) error {
        // 可以从 context 中获取 tags
        tags := logger.Extract(c.Request().Context())
        traceID := tags.Values()["trace_id"]
        
        return c.JSON(200, map[string]interface{}{
            "users":    []string{"user1", "user2"},
            "trace_id": traceID,
        })
    })
    
    e.Logger.Fatal(e.Start(":8080"))
}
```

#### Fiber 框架

```go
package main

import (
    "context"
    "time"
    "go.uber.org/zap"
    "github.com/gofiber/fiber/v2"
    "github.com/caryxiao/ddt-go/pkg/logger"
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

func FiberLoggingMiddleware(log *zap_impl.ZapLogger) fiber.Handler {
    return func(c *fiber.Ctx) error {
        start := time.Now()
        
        // 从 headers 中提取追踪信息
        ctx := context.Background()
        tags := logger.NewTags()
        
        if traceID := c.Get("X-Trace-ID"); traceID != "" {
            tags.Set("trace_id", traceID)
        }
        if userID := c.Get("X-User-ID"); userID != "" {
            tags.Set("user_id", userID)
        }
        
        if len(tags.Values()) > 0 {
            ctx = logger.SetInContext(ctx, tags)
            c.SetUserContext(ctx)
        }
        
        // 执行请求
        err := c.Next()
        
        // 记录日志
        duration := time.Since(start)
        fields := make([]zap.Field, 0, len(tags.Values())+8)
        
        for k, v := range tags.Values() {
            fields = append(fields, zap.Any(k, v))
        }
        
        fields = append(fields,
            zap.String("http.method", c.Method()),
            zap.String("http.path", c.Path()),
            zap.String("http.query", string(c.Context().QueryArgs().QueryString())),
            zap.Int("http.status_code", c.Response().StatusCode()),
            zap.Float64("http.duration_ms", float64(duration.Nanoseconds())/1e6),
            zap.String("http.user_agent", c.Get("User-Agent")),
            zap.String("http.remote_addr", c.IP()),
        )
        
        if err != nil {
            fields = append(fields, zap.Error(err))
        }
        
        log.GetRawLogger().Info("HTTP request completed", fields...)
        return err
    }
}

func main() {
    log, _ := zap_impl.NewDevelopmentLogger("fiber-service")
    
    app := fiber.New(fiber.Config{
        DisableStartupMessage: true,
    })
    
    // 使用自定义中间件
    app.Use(FiberLoggingMiddleware(log))
    
    app.Get("/users", func(c *fiber.Ctx) error {
        // 从 context 中获取 tags
        tags := logger.Extract(c.UserContext())
        
        return c.JSON(fiber.Map{
            "users":    []string{"user1", "user2"},
            "trace_id": tags.Values()["trace_id"],
        })
    })
    
    log.GetRawLogger().Fatal(app.Listen(":8080"))
}
```

#### Chi 路由器

```go
package main

import (
    "fmt"
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/caryxiao/ddt-go/pkg/logger"
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
    httpLogger "github.com/caryxiao/ddt-go/pkg/logger/zap_impl/http"
)

func main() {
    log, _ := zap_impl.NewProductionLogger("chi-service", "/var/log/chi")
    
    r := chi.NewRouter()
    
    // 使用我们的中间件
    r.Use(httpLogger.TracingMiddleware)
    r.Use(httpLogger.LoggingMiddleware(log))
    r.Use(middleware.Recoverer) // Chi 自带的 recovery
    
    r.Route("/api/v1", func(r chi.Router) {
        r.Get("/users", func(w http.ResponseWriter, r *http.Request) {
            // 从 context 中获取 tags
            tags := logger.Extract(r.Context())
            
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusOK)
            fmt.Fprintf(w, `{"users":["user1","user2"],"trace_id":"%v"}`, 
                tags.Values()["trace_id"])
        })
    })
    
    http.ListenAndServe(":8080", r)
}
```

#### Gorilla Mux

```go
package main

import (
    "net/http"
    "github.com/gorilla/mux"
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
    httpLogger "github.com/caryxiao/ddt-go/pkg/logger/zap_impl/http"
)

func main() {
    log, _ := zap_impl.NewDevelopmentLogger("gorilla-service")
    
    r := mux.NewRouter()
    
    // 应用中间件
    r.Use(httpLogger.TracingMiddleware)
    r.Use(httpLogger.LoggingMiddleware(log))
    
    // API 路由
    api := r.PathPrefix("/api/v1").Subrouter()
    api.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
        // 设置业务相关的 tags
        ctx := zap_impl.WithUserID(r.Context(), "current-user")
        r = r.WithContext(ctx)
        
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"users":["user1","user2"]}`))
    }).Methods("GET")
    
    http.ListenAndServe(":8080", r)
}
```

#### 标准库 ServeMux（Go 1.22+）

```go
package main

import (
    "fmt"
    "net/http"
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
    httpLogger "github.com/caryxiao/ddt-go/pkg/logger/zap_impl/http"
)

func main() {
    log, _ := zap_impl.NewProductionLogger("stdlib-service", "/var/log/stdlib")
    
    mux := http.NewServeMux()
    
    // 定义路由（Go 1.22+ 支持路径参数）
    mux.HandleFunc("GET /api/v1/users/{id}", func(w http.ResponseWriter, r *http.Request) {
        userID := r.PathValue("id")
        
        // 设置用户相关的 tags
        ctx := zap_impl.WithUserID(r.Context(), userID)
        r = r.WithContext(ctx)
        
        w.Header().Set("Content-Type", "application/json")
        fmt.Fprintf(w, `{"user_id":"%s"}`, userID)
    })
    
    // 应用中间件
    handler := httpLogger.TracingMiddleware(
        httpLogger.LoggingMiddleware(log)(mux),
    )
    
    http.ListenAndServe(":8080", handler)
}
```

### 框架集成对比

| 框架 | 中间件类型 | 集成难度 | 特殊功能 | 推荐度 |
|------|------------|----------|----------|--------|
| **Gin** | 原生支持 | ⭐⭐⭐ | Recovery、响应大小记录 | ⭐⭐⭐⭐⭐ |
| **Echo** | Wrapper | ⭐⭐⭐⭐ | 直接使用标准中间件 | ⭐⭐⭐⭐ |
| **Chi** | 标准接口 | ⭐⭐⭐⭐⭐ | 完美兼容 | ⭐⭐⭐⭐⭐ |
| **Gorilla Mux** | 标准接口 | ⭐⭐⭐⭐⭐ | 完美兼容 | ⭐⭐⭐⭐ |
| **Fiber** | 自定义 | ⭐⭐ | 需要自定义中间件 | ⭐⭐⭐ |
| **标准库** | 标准接口 | ⭐⭐⭐⭐⭐ | Go 1.22+ 路径参数 | ⭐⭐⭐⭐ |

### 核心优势

✅ **统一的日志格式**：所有框架都输出相同格式的结构化日志  
✅ **Context Tags 支持**：自动传递分布式追踪信息  
✅ **零性能损耗**：基于高性能的 Zap 库  
✅ **灵活配置**：支持开发和生产环境的不同配置  
✅ **标准接口**：基于 `http.Handler`，与任何框架兼容

## 📋 配置管理

### 推荐的配置方式

在实际项目中，推荐将日志配置与其他配置统一管理：

```go
// config/config.go
package config

import (
    "github.com/caryxiao/ddt-go/pkg/logger"
)

type Config struct {
    Server ServerConfig `mapstructure:"server"`
    Logger logger.LogConf `mapstructure:"logger"`
    Database DatabaseConfig `mapstructure:"database"`
}

type ServerConfig struct {
    Port string `mapstructure:"port"`
    Host string `mapstructure:"host"`
}

type DatabaseConfig struct {
    DSN string `mapstructure:"dsn"`
}

// LoadConfig 从配置文件加载配置
func LoadConfig() (*Config, error) {
    // 使用 viper 或其他配置库加载
    return &Config{
        Logger: logger.LogConf{
            ServiceName: "my-service",
            Mode:        "volume",
            Level:       "info", 
            Path:        "/var/log/myapp",
            Compress:    true,
            KeepDays:    7,
        },
    }, nil
}
```

```yaml
# config.yaml
logger:
  service_name: "my-service"
  mode: "volume"
  level: "info"
  path: "/var/log/myapp"
  compress: true
  keep_days: 7
```

```go
// main.go
package main

import (
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
    "your-project/config"
)

func main() {
    // 加载配置
    cfg, err := config.LoadConfig()
    if err != nil {
        panic(err)
    }
    
    // 初始化日志器
    log := zap_impl.MustInit(cfg.Logger)
    
    // 后续可以在任何地方获取日志器
    log = zap_impl.GetLogger()
    log.Infof("应用启动成功")
}
```

### LogConf 配置结构

```go
type LogConf struct {
    ServiceName string  // 服务名称，会作为日志字段
    Mode        string  // 输出模式：console | volume
    Path        string  // 日志文件路径（volume 模式必需）
    Level       string  // 日志级别：debug | info | warn | error
    Compress    bool    // 是否压缩旧日志文件
    KeepDays    int     // 日志文件保留天数
}
```

### 输出模式

| 模式 | 说明 | 适用场景 |
|------|------|----------|
| `console` | 输出到控制台，带颜色，易读格式 | 开发环境、调试 |
| `volume` | 输出到文件，JSON 格式，支持轮转 | 生产环境 |

### 日志级别

- `debug`：调试信息，最详细
- `info`：一般信息（默认）
- `warn`：警告信息
- `error`：错误信息，最简洁

## 🚀 Gin 框架特性

### Gin 中间件特点

我们的 Gin 集成提供了以下特性：

- **🔗 GinTracingMiddleware**: 自动从 HTTP 头和 URL 参数中提取追踪信息
- **📊 GinLoggingMiddleware**: 记录请求的详细信息，包括响应大小、错误信息
- **🛡️ GinRecoveryMiddleware**: 捕获 panic 并记录详细的错误信息
- **⚡ 高性能**: 基于 Gin 的高性能特性，最小化性能影响

### Gin 日志输出示例

```json
{
  "level": "info",
  "ts": "2023-08-19T15:04:05.123+08:00",
  "msg": "HTTP request completed",
  "service": "gin-service",
  "http.method": "POST",
  "http.path": "/api/v1/users",
  "http.query": "",
  "http.status_code": 201,
  "http.duration_ms": 12.34,
  "http.user_agent": "curl/7.68.0",
  "http.remote_addr": "127.0.0.1",
  "http.response_size": 156,
  "trace_id": "abc-123",
  "user_id": "user-456"
}
```

## 🏷️ Context Tags 使用

Context Tags 是实现分布式链路追踪的核心功能：

### 设置 Tags

```go
import "github.com/caryxiao/ddt-go/pkg/logger"

// 创建 tags
tags := logger.NewTags()
tags.Set("trace_id", "abc-123")
tags.Set("user_id", "user-456")
tags.Set("request_id", "req-789")

// 将 tags 注入到 context
ctx := logger.SetInContext(context.Background(), tags)
```

### 提取 Tags

```go
// 从 context 中提取 tags
tags := logger.Extract(ctx)

// 检查是否存在某个 tag
if tags.Has("trace_id") {
    traceID := tags.Values()["trace_id"]
    fmt.Printf("Trace ID: %v\n", traceID)
}

// 遍历所有 tags
for key, value := range tags.Values() {
    fmt.Printf("%s: %v\n", key, value)
}
```

### 便捷函数

我们提供了一些便捷函数来简化常见的 tags 设置：

```go
import "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"

// 设置 trace ID
ctx = zap_impl.WithTraceID(ctx, "trace-123")

// 设置 user ID
ctx = zap_impl.WithUserID(ctx, "user-456")

// 设置 request ID
ctx = zap_impl.WithRequestID(ctx, "req-789")

// 链式调用
ctx = zap_impl.WithTraceID(
    zap_impl.WithUserID(ctx, "user-456"),
    "trace-123",
)
```

### 在 gRPC 中自动传递

当使用我们提供的 gRPC 拦截器时，context tags 会自动通过 gRPC metadata 在客户端和服务端之间传递：

```go
// 客户端设置 tags
ctx := zap_impl.WithTraceID(ctx, "abc-123")
client.SomeMethod(ctx, request)  // tags 自动传递到服务端

// 服务端自动接收到 tags，并在日志中输出
func (s *server) SomeMethod(ctx context.Context, req *pb.Request) (*pb.Response, error) {
    // 这里的 ctx 已经包含了客户端传递的 tags
    // 拦截器会自动将 tags 添加到日志中
    return &pb.Response{}, nil
}
```

## ⚙️ 高级配置

### 自定义日志行为

```go
import (
    "github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
    "google.golang.org/grpc/codes"
)

// 自定义日志决策器（决定哪些调用需要记录日志）
decider := func(methodName string, err error) bool {
    // 跳过健康检查的日志
    if strings.Contains(methodName, "Health") {
        return false
    }
    return true
}

// 自定义错误码映射
errorToCode := func(err error) codes.Code {
    // 自定义业务错误到 gRPC 状态码的映射
    if businessErr, ok := err.(*MyBusinessError); ok {
        return codes.Code(businessErr.GRPCCode())
    }
    return codes.Unknown
}

// 自定义日志级别映射
levelMapping := func(code codes.Code) zapcore.Level {
    switch code {
    case codes.OK:
        return zap.DebugLevel  // 成功调用记录为 debug 级别
    case codes.NotFound:
        return zap.InfoLevel   // 资源未找到记录为 info 级别
    default:
        return zap.ErrorLevel
    }
}

// 使用自定义配置初始化
log, err := zap_impl.Init(config,
    zap_impl.WithDecider(decider),
    zap_impl.WithCodes(errorToCode),
    zap_impl.WithLevels(levelMapping),
)
```

## 📊 日志格式

### Console 模式输出

```
2023-08-19 15:04:05.123  INFO    myapp/main.go:42    服务启动成功，监听端口：8080
2023-08-19 15:04:05.124  INFO    grpc/interceptors.go:51    finished unary server call    {"grpc.service": "user.UserService", "grpc.method": "GetUser", "grpc.code": "OK", "grpc.duration_ms": 1.23, "trace_id": "abc-123", "user_id": "user-456"}
```

### Volume 模式输出（JSON）

```json
{
  "level": "info",
  "ts": "2023-08-19T15:04:05.123+08:00",
  "caller": "myapp/main.go:42",
  "msg": "服务启动成功，监听端口：8080",
  "service": "myapp"
}

{
  "level": "info",
  "ts": "2023-08-19T15:04:05.124+08:00",
  "caller": "grpc/interceptors.go:51",
  "msg": "finished unary server call",
  "service": "myapp",
  "grpc.system": "server",
  "grpc.service": "user.UserService",
  "grpc.method": "GetUser",
  "grpc.code": "OK",
  "grpc.duration_ms": 1.23,
  "trace_id": "abc-123",
  "user_id": "user-456"
}
```

## 📁 日志文件管理

在 `volume` 模式下，日志会被自动分离到不同文件：

```
logs/
├── access.log      # INFO 级别日志
├── access.log.1    # 轮转的历史文件
├── error.log       # WARN 及以上级别日志
└── error.log.1     # 轮转的历史文件
```

### 日志轮转配置

- **MaxSize**: 每个日志文件最大 100MB
- **MaxBackups**: 最多保留 5 个备份文件
- **MaxAge**: 根据 `KeepDays` 配置保留天数（默认 7 天）
- **Compress**: 根据配置决定是否压缩旧文件

## 🔧 最佳实践

### 1. 服务启动时初始化

```go
// 在 main 函数开始处初始化日志
func main() {
    log, err := zap_impl.Init(loadLogConfig())
    if err != nil {
        panic(fmt.Sprintf("初始化日志失败: %v", err))
    }
    
    // 其他初始化代码...
}
```

### 2. 统一错误处理

```go
func handleError(ctx context.Context, err error, message string) {
    log := zap_impl.GetGlobalLogger()
    
    // 从 context 中提取的 tags 会自动包含在日志中
    if err != nil {
        log.Errorf("%s: %v", message, err)
    }
}
```

### 3. 在中间件中设置 Tags

```go
func TracingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 生成或提取 trace ID
        traceID := r.Header.Get("X-Trace-ID")
        if traceID == "" {
            traceID = generateTraceID()
        }
        
        // 设置 tags
        tags := logger.NewTags()
        tags.Set("trace_id", traceID)
        tags.Set("method", r.Method)
        tags.Set("path", r.URL.Path)
        
        ctx := logger.SetInContext(r.Context(), tags)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

### 4. Gin 框架最佳实践

```go
// 在业务处理器中使用 logger
func CreateUserHandler(c *gin.Context) {
    // 获取全局 logger
    log := zap_impl.GetGlobalLogger()
    
    // 从请求中提取数据
    var user User
    if err := c.ShouldBindJSON(&user); err != nil {
        log.Errorf("绑定用户数据失败: %v", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
        return
    }
    
    // 设置业务相关的 tags
    ctx := zap_impl.WithUserID(c.Request.Context(), user.Email)
    c.Request = c.Request.WithContext(ctx)
    
    // 业务逻辑处理
    if err := userService.CreateUser(ctx, &user); err != nil {
        log.Errorf("创建用户失败: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Create user failed"})
        return
    }
    
    log.Infof("用户创建成功: %s", user.Email)
    c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
}

// 在服务层中使用 context tags
func (s *UserService) CreateUser(ctx context.Context, user *User) error {
    log := zap_impl.GetGlobalLogger()
    
    // 这里的日志会自动包含 trace_id, user_id 等信息
    log.Infof("开始创建用户: %s", user.Email)
    
    // 数据库操作...
    if err := s.repo.Save(ctx, user); err != nil {
        log.Errorf("保存用户到数据库失败: %v", err)
        return err
    }
    
    // 发送邮件等异步操作...
    go s.sendWelcomeEmail(ctx, user)
    
    return nil
}
```

### 5. 微服务间调用

```go
// 服务 A 调用服务 B
func callServiceB(ctx context.Context, userID string) {
    // 在 context 中设置当前服务的 tags
    tags := logger.Extract(ctx)  // 继承已有的 tags
    tags.Set("source_service", "service-a")
    tags.Set("target_service", "service-b")
    ctx = logger.SetInContext(ctx, tags)
    
    // 调用服务 B，tags 会自动传递
    client.CallServiceB(ctx, &pb.Request{UserID: userID})
}
```

## 🧪 测试

项目包含完整的单元测试：

```bash
# 运行所有测试
go test ./pkg/logger/... -v

# 运行特定模块测试
go test ./pkg/logger/zap_impl/grpc -v

# 查看测试覆盖率
go test ./pkg/logger/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## 🚨 性能考虑

### 1. 日志级别
- 生产环境建议使用 `info` 级别，避免 `debug` 日志影响性能
- 使用结构化日志字段而不是字符串拼接

### 2. 异步写入
- Zap 底层使用了高效的缓冲和批量写入
- 避免在高频调用中记录大量日志

### 3. Context Tags
- Tags 会通过 gRPC metadata 传递，适量使用
- 避免在 tags 中存储大对象

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

本项目采用 MIT 许可证。
