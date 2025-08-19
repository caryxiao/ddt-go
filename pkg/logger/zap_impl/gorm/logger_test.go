package gorm

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"

	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

func TestGormLogger(t *testing.T) {
	// 设置日志捕获
	var logBuf bytes.Buffer
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	encoder := zapcore.NewJSONEncoder(encoderConfig)
	writer := zapcore.AddSync(&logBuf)
	core := zapcore.NewCore(encoder, writer, zap.InfoLevel)

	// 初始化测试用的 logger
	zap_impl.ResetGlobalForTest()
	conf := logger.LogConf{ServiceName: "gorm-test"}
	testLogger, err := zap_impl.Init(conf)
	require.NoError(t, err)

	// 使用捕获核心替换
	wrappedLogger := testLogger.WithOptions(zap.WrapCore(func(zapcore.Core) zapcore.Core {
		return core
	}))
	testLogger = &zap_impl.ZapLogger{
		Logger: wrappedLogger,
		Opts:   testLogger.Opts,
	}

	// 创建 GORM logger
	config := Config{
		LogLevel:      gormLogger.Info,
		SlowThreshold: 100 * time.Millisecond,
	}
	gormLog := NewGormLogger(testLogger, config)

	// 测试 Info 日志
	t.Run("Info Log", func(t *testing.T) {
		logBuf.Reset()
		ctx := logger.SetInContext(context.Background(), logger.NewTags().Set("trace_id", "trace-123"))

		gormLog.Info(ctx, "test info message %s", "param1")

		logOutput := logBuf.String()
		require.NotEmpty(t, logOutput)

		var logEntry map[string]interface{}
		err = json.Unmarshal([]byte(logOutput), &logEntry)
		require.NoError(t, err)

		assert.Equal(t, "info", logEntry["level"])
		assert.Equal(t, "Database Info", logEntry["msg"])
		assert.Equal(t, "gorm", logEntry["component"])
		assert.Equal(t, "trace-123", logEntry["trace_id"])
		assert.Contains(t, logEntry["message"], "test info message param1")
	})

	// 测试 Trace 日志（正常查询）
	t.Run("Trace Normal Query", func(t *testing.T) {
		logBuf.Reset()
		ctx := logger.SetInContext(context.Background(), logger.NewTags().Set("user_id", "user-456"))

		begin := time.Now()
		time.Sleep(10 * time.Millisecond) // 模拟查询时间

		gormLog.Trace(ctx, begin, func() (string, int64) {
			return "SELECT * FROM users WHERE id = ?", 1
		}, nil)

		logOutput := logBuf.String()
		require.NotEmpty(t, logOutput)

		var logEntry map[string]interface{}
		err = json.Unmarshal([]byte(logOutput), &logEntry)
		require.NoError(t, err)

		assert.Equal(t, "info", logEntry["level"])
		assert.Equal(t, "Database query completed", logEntry["msg"])
		assert.Equal(t, "gorm", logEntry["component"])
		assert.Equal(t, "user-456", logEntry["user_id"])
		assert.Equal(t, "SELECT * FROM users WHERE id = ?", logEntry["sql"])
		assert.Equal(t, float64(1), logEntry["rows_affected"])
		assert.Contains(t, logEntry, "duration_ms")
		assert.Contains(t, logEntry, "caller")
	})

	// 测试慢查询
	t.Run("Slow Query Warning", func(t *testing.T) {
		logBuf.Reset()
		ctx := context.Background()

		begin := time.Now().Add(-200 * time.Millisecond) // 模拟慢查询

		gormLog.Trace(ctx, begin, func() (string, int64) {
			return "SELECT * FROM large_table WHERE complex_condition = ?", 100
		}, nil)

		logOutput := logBuf.String()
		require.NotEmpty(t, logOutput)

		var logEntry map[string]interface{}
		err = json.Unmarshal([]byte(logOutput), &logEntry)
		require.NoError(t, err)

		assert.Equal(t, "warn", logEntry["level"])
		assert.Equal(t, "Slow database query detected", logEntry["msg"])
		assert.Equal(t, "true", logEntry["slow_query"])
		assert.Contains(t, logEntry, "threshold")
	})

	// 测试错误查询
	t.Run("Error Query", func(t *testing.T) {
		logBuf.Reset()
		ctx := context.Background()

		begin := time.Now()
		dbErr := gorm.ErrInvalidTransaction

		gormLog.Trace(ctx, begin, func() (string, int64) {
			return "INVALID SQL SYNTAX", -1
		}, dbErr)

		logOutput := logBuf.String()
		require.NotEmpty(t, logOutput)

		var logEntry map[string]interface{}
		err = json.Unmarshal([]byte(logOutput), &logEntry)
		require.NoError(t, err)

		assert.Equal(t, "error", logEntry["level"])
		assert.Equal(t, "Database error occurred", logEntry["msg"])
		assert.Contains(t, logEntry, "error")
	})

	// 测试 Record Not Found（不作为错误处理）
	t.Run("Record Not Found", func(t *testing.T) {
		logBuf.Reset()
		ctx := context.Background()

		begin := time.Now()

		gormLog.Trace(ctx, begin, func() (string, int64) {
			return "SELECT * FROM users WHERE id = ?", 0
		}, gorm.ErrRecordNotFound)

		logOutput := logBuf.String()
		require.NotEmpty(t, logOutput)

		var logEntry map[string]interface{}
		err = json.Unmarshal([]byte(logOutput), &logEntry)
		require.NoError(t, err)

		// Record not found 应该记录为 info 级别，而不是 error
		assert.Equal(t, "info", logEntry["level"])
		assert.Equal(t, "Database query completed - record not found", logEntry["msg"])
	})
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	assert.Equal(t, gormLogger.Info, config.LogLevel)
	assert.Equal(t, 200*time.Millisecond, config.SlowThreshold)
}
