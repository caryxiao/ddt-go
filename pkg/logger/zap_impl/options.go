package zap_impl

import (
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/caryxiao/ddt-go/pkg/logger"
)

// Options 结构体用于存储所有可配置的日志行为。
type Options struct {
	ShouldLog    logger.Decider
	CodeFunc     logger.ErrorToCode
	LevelFunc    CodeToLevel
	DurationFunc DurationToField
}

// Option 是一个函数类型，用于应用一个或多个配置到 Options 实例上。
// 这是 Go 中常用的“功能选项模式” (Functional Options Pattern)。
type Option func(*Options)

// NewOptions 创建一个带有默认值的 Options 实例，并应用所有用户提供的自定义选项。
func NewOptions(opts ...Option) *Options {
	// 创建默认配置
	opt := &Options{
		LevelFunc:    DefaultCodeToLevel,
		ShouldLog:    func(string, error) bool { return true }, // 默认记录所有日志
		CodeFunc:     DefaultErrorToCode,
		DurationFunc: DefaultDurationToField,
	}
	// 应用用户自定义配置
	for _, o := range opts {
		o(opt)
	}
	return opt
}

// WithDecider 创建一个 Option，用于设置自定义的日志决策器。
func WithDecider(f logger.Decider) Option {
	return func(o *Options) {
		o.ShouldLog = f
	}
}

// WithLevels 创建一个 Option，用于设置 gRPC 状态码到日志级别的映射关系。
func WithLevels(f CodeToLevel) Option {
	return func(o *Options) {
		o.LevelFunc = f
	}
}

// WithCodes 创建一个 Option，用于设置 error 到 gRPC 状态码的转换逻辑。
func WithCodes(f logger.ErrorToCode) Option {
	return func(o *Options) {
		o.CodeFunc = f
	}
}

// WithDurationField 创建一个 Option，用于自定义请求耗时的记录格式。
func WithDurationField(f DurationToField) Option {
	return func(o *Options) {
		o.DurationFunc = f
	}
}

// CodeToLevel 是一个函数类型，定义了 gRPC 状态码到 zap 日志级别的映射规则。
type CodeToLevel func(code codes.Code) zapcore.Level

// DefaultCodeToLevel 提供了 gRPC 状态码到 zap 日志级别的默认映射。
// 例如，OK 和 NotFound 被认为是 Info 级别，而 Internal 和 Unknown 是 Error 级别。
func DefaultCodeToLevel(code codes.Code) zapcore.Level {
	switch code {
	case codes.OK, codes.Canceled, codes.InvalidArgument, codes.NotFound, codes.AlreadyExists, codes.Unauthenticated:
		return zap.InfoLevel
	case codes.DeadlineExceeded, codes.PermissionDenied, codes.ResourceExhausted, codes.FailedPrecondition, codes.Aborted, codes.OutOfRange, codes.Unavailable:
		return zap.WarnLevel
	case codes.Unknown, codes.Unimplemented, codes.Internal, codes.DataLoss:
		return zap.ErrorLevel
	default:
		return zap.ErrorLevel
	}
}

// DefaultErrorToCode 是 error 到 gRPC 状态码的默认转换函数。
func DefaultErrorToCode(err error) codes.Code {
	if err == nil {
		return codes.OK
	}
	// 尝试从 error 中提取 gRPC status
	if s, ok := status.FromError(err); ok {
		return s.Code()
	}
	// 如果无法提取，则返回未知错误
	return codes.Unknown
}

// DurationToField 是一个函数类型，用于将请求耗时转换为一个 zap.Field。
type DurationToField func(duration time.Duration) zapcore.Field

// DefaultDurationToField 是默认的耗时转换函数，将耗时记录为浮点型的毫秒数。
func DefaultDurationToField(duration time.Duration) zapcore.Field {
	return zap.Float32("grpc.duration_ms", float32(duration.Nanoseconds())/1e6)
}
