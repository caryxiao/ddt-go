package gorm

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"

	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

// GormLogger GORM 日志记录器，实现 gorm.io/gorm/logger.Interface
type GormLogger struct {
	zapLogger     *zap_impl.ZapLogger
	logLevel      gormLogger.LogLevel
	slowThreshold time.Duration
}

// NewGormLogger 创建新的 GORM 日志记录器
func NewGormLogger(zapLogger *zap_impl.ZapLogger, config Config) *GormLogger {
	return &GormLogger{
		zapLogger:     zapLogger,
		logLevel:      config.LogLevel,
		slowThreshold: config.SlowThreshold,
	}
}

// Config GORM Logger 配置
type Config struct {
	LogLevel      gormLogger.LogLevel // GORM 日志级别
	SlowThreshold time.Duration       // 慢查询阈值
}

// DefaultConfig 默认配置
func DefaultConfig() Config {
	return Config{
		LogLevel:      gormLogger.Info,
		SlowThreshold: 200 * time.Millisecond,
	}
}

// LogMode 实现 gorm logger.Interface
func (l *GormLogger) LogMode(level gormLogger.LogLevel) gormLogger.Interface {
	newLogger := *l
	newLogger.logLevel = level
	return &newLogger
}

// Info 实现 gorm logger.Interface
func (l *GormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.logLevel >= gormLogger.Info {
		// 从 context 中提取 tags
		tags := logger.Extract(ctx)
		fields := l.buildFields(tags, nil)
		fields = append(fields,
			zap.String("component", "gorm"),
			zap.String("level", "info"),
			zap.String("message", fmt.Sprintf(msg, data...)),
		)

		l.zapLogger.GetRawLogger().Info("Database Info", fields...)
	}
}

// Warn 实现 gorm logger.Interface
func (l *GormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.logLevel >= gormLogger.Warn {
		tags := logger.Extract(ctx)
		fields := l.buildFields(tags, nil)
		fields = append(fields,
			zap.String("component", "gorm"),
			zap.String("level", "warn"),
			zap.String("message", fmt.Sprintf(msg, data...)),
		)

		l.zapLogger.GetRawLogger().Warn("Database Warning", fields...)
	}
}

// Error 实现 gorm logger.Interface
func (l *GormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.logLevel >= gormLogger.Error {
		tags := logger.Extract(ctx)
		fields := l.buildFields(tags, nil)
		fields = append(fields,
			zap.String("component", "gorm"),
			zap.String("level", "error"),
			zap.String("message", fmt.Sprintf(msg, data...)),
		)

		l.zapLogger.GetRawLogger().Error("Database Error", fields...)
	}
}

// Trace 实现 gorm logger.Interface - 这是最重要的方法
func (l *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.logLevel <= gormLogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	// 从 context 中提取 tags
	tags := logger.Extract(ctx)

	// 基础字段
	fields := l.buildFields(tags, map[string]interface{}{
		"component":     "gorm",
		"sql":           sql,
		"duration_ms":   float64(elapsed.Nanoseconds()) / 1e6,
		"rows_affected": rows,
		"caller":        l.getCaller(),
	})

	switch {
	case err != nil && l.logLevel >= gormLogger.Error:
		// 数据库错误
		fields = append(fields, zap.Error(err))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Record not found 不记录为错误，记录为 info
			l.zapLogger.GetRawLogger().Info("Database query completed - record not found", fields...)
		} else {
			l.zapLogger.GetRawLogger().Error("Database error occurred", fields...)
		}

	case elapsed > l.slowThreshold && l.slowThreshold != 0 && l.logLevel >= gormLogger.Warn:
		// 慢查询警告
		fields = append(fields,
			zap.String("slow_query", "true"),
			zap.Duration("threshold", l.slowThreshold),
		)
		l.zapLogger.GetRawLogger().Warn("Slow database query detected", fields...)

	case l.logLevel == gormLogger.Info:
		// 正常查询记录
		l.zapLogger.GetRawLogger().Info("Database query completed", fields...)
	}
}

// buildFields 构建日志字段
func (l *GormLogger) buildFields(tags logger.Tags, extraFields map[string]interface{}) []zap.Field {
	tagValues := tags.Values()
	fields := make([]zap.Field, 0, len(tagValues)+len(extraFields)+5)

	// 添加 context tags
	for k, v := range tagValues {
		fields = append(fields, zap.Any(k, v))
	}

	// 添加额外字段
	for k, v := range extraFields {
		fields = append(fields, zap.Any(k, v))
	}

	return fields
}

// getCaller 获取调用者信息，跳过 GORM 内部调用
func (l *GormLogger) getCaller() string {
	// 获取调用栈
	var pcs [10]uintptr
	n := runtime.Callers(4, pcs[:]) // 跳过当前函数和一些 GORM 内部调用

	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()

		// 跳过 GORM 内部文件
		if !strings.Contains(frame.File, "gorm.io/") &&
			!strings.Contains(frame.File, "database/sql") {
			return fmt.Sprintf("%s:%d", frame.File, frame.Line)
		}

		if !more {
			break
		}
	}

	return "unknown"
}

// SetupGormDB 为 GORM DB 设置我们的日志器
func SetupGormDB(db *gorm.DB, zapLogger *zap_impl.ZapLogger, config ...Config) *gorm.DB {
	var cfg Config
	if len(config) > 0 {
		cfg = config[0]
	} else {
		cfg = DefaultConfig()
	}

	gormLogger := NewGormLogger(zapLogger, cfg)
	return db.Session(&gorm.Session{Logger: gormLogger})
}
