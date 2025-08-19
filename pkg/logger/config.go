package logger

import "google.golang.org/grpc/codes"

// LogConf 定义了日志系统的配置结构。
// 使用 `mapstructure` 标签可以方便地从配置文件（如 TOML, YAML）中解析。
type LogConf struct {
	ServiceName string `mapstructure:"service_name"` // 服务名称，会作为日志的一个字段
	Mode        string `mapstructure:"mode"`         // 日志模式：console (开发环境) 或 volume (生产环境)
	Path        string `mapstructure:"path"`         // 日志文件存放路径 (仅在 volume 模式下有效)
	Level       string `mapstructure:"level"`        // 日志级别：debug, info, warn, error
	Compress    bool   `mapstructure:"compress"`     // 是否压缩旧的日志文件
	KeepDays    int    `mapstructure:"keep_days"`    // 日志文件最长保留天数
	Async       bool   `mapstructure:"async"`        // 是否启用异步日志写入（高性能场景）
	BufferSize  int    `mapstructure:"buffer_size"`  // 异步日志缓冲区大小（仅在 async=true 时生效）
}

// ErrorToCode 是一个函数类型，用于将业务错误 `error` 映射为 gRPC 的状态码。
// 这对于 gRPC 拦截器根据错误类型自动调整日志级别非常有用。
type ErrorToCode func(err error) codes.Code

// Decider 是一个决策器函数，用于判断某个 gRPC 方法的日志是否应该被记录。
// 可以用它来过滤掉不关心的日志，例如健康检查的日志。
type Decider func(methodName string, err error) bool
