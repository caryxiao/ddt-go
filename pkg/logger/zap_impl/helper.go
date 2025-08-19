package zap_impl

import (
	"context"

	"github.com/caryxiao/ddt-go/pkg/logger"
)

// MustInit 初始化日志器，如果失败则 panic
// 适用于应用启动时，日志初始化失败应该直接终止程序的场景
func MustInit(config logger.LogConf) *ZapLogger {
	log, err := Init(config)
	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	return log
}

// GetLogger 获取全局日志器的便捷方法
// 如果全局日志器未初始化，返回 nil
func GetLogger() *ZapLogger {
	return GetGlobalLogger()
}

// IsInitialized 检查全局日志器是否已初始化
func IsInitialized() bool {
	return GetGlobalLogger() != nil
}

// WithTraceID 是一个便捷函数，用于在 context 中设置 trace_id
func WithTraceID(ctx context.Context, traceID string) context.Context {
	tags := logger.Extract(ctx)
	if len(tags.Values()) == 0 {
		tags = logger.NewTags()
	}
	tags.Set("trace_id", traceID)
	return logger.SetInContext(ctx, tags)
}

// WithUserID 是一个便捷函数，用于在 context 中设置 user_id
func WithUserID(ctx context.Context, userID string) context.Context {
	tags := logger.Extract(ctx)
	if len(tags.Values()) == 0 {
		tags = logger.NewTags()
	}
	tags.Set("user_id", userID)
	return logger.SetInContext(ctx, tags)
}

// WithRequestID 是一个便捷函数，用于在 context 中设置 request_id
func WithRequestID(ctx context.Context, requestID string) context.Context {
	tags := logger.Extract(ctx)
	if len(tags.Values()) == 0 {
		tags = logger.NewTags()
	}
	tags.Set("request_id", requestID)
	return logger.SetInContext(ctx, tags)
}
