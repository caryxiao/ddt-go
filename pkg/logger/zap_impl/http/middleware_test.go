package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

func TestLoggingMiddleware(t *testing.T) {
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
	conf := logger.LogConf{ServiceName: "http-test"}
	testLogger, err := zap_impl.Init(conf)
	require.NoError(t, err)

	// 使用捕获核心替换
	wrappedLogger := testLogger.WithOptions(zap.WrapCore(func(zapcore.Core) zapcore.Core {
		return core
	}))
	// 创建新的 ZapLogger 实例
	testLogger = &zap_impl.ZapLogger{
		Logger: wrappedLogger,
		Opts:   testLogger.Opts,
	}

	// 创建测试处理器
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// 应用中间件
	middleware := LoggingMiddleware(testLogger)
	wrappedHandler := middleware(handler)

	// 创建测试请求
	req := httptest.NewRequest("GET", "/test?param=value", nil)
	req.Header.Set("User-Agent", "test-agent")

	// 设置 context tags
	ctx := logger.SetInContext(req.Context(), logger.NewTags().Set("trace_id", "trace-123"))
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()

	// 执行请求
	wrappedHandler.ServeHTTP(recorder, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "OK", recorder.Body.String())

	// 验证日志
	logOutput := logBuf.String()
	require.NotEmpty(t, logOutput)

	var logEntry map[string]interface{}
	err = json.Unmarshal([]byte(logOutput), &logEntry)
	require.NoError(t, err)

	assert.Equal(t, "info", logEntry["level"])
	assert.Equal(t, "HTTP request completed", logEntry["msg"])
	assert.Equal(t, "GET", logEntry["http.method"])
	assert.Equal(t, "/test", logEntry["http.path"])
	assert.Equal(t, "param=value", logEntry["http.query"])
	assert.Equal(t, float64(200), logEntry["http.status_code"])
	assert.Equal(t, "test-agent", logEntry["http.user_agent"])
	assert.Equal(t, "trace-123", logEntry["trace_id"])
	assert.Contains(t, logEntry, "http.duration_ms")
}

func TestTracingMiddleware(t *testing.T) {
	// 创建测试处理器，验证 context 中的 tags
	var capturedTags logger.Tags
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedTags = logger.Extract(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	// 应用追踪中间件
	wrappedHandler := TracingMiddleware(handler)

	// 创建带有追踪头的请求
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Trace-ID", "trace-123")
	req.Header.Set("X-Request-ID", "req-456")
	req.Header.Set("X-User-ID", "user-789")

	recorder := httptest.NewRecorder()

	// 执行请求
	wrappedHandler.ServeHTTP(recorder, req)

	// 验证 tags 被正确设置
	require.NotNil(t, capturedTags)
	assert.Equal(t, "trace-123", capturedTags.Values()["trace_id"])
	assert.Equal(t, "req-456", capturedTags.Values()["request_id"])
	assert.Equal(t, "user-789", capturedTags.Values()["user_id"])
}

func TestGinLoggingMiddleware(t *testing.T) {
	// 设置 Gin 为测试模式
	gin.SetMode(gin.TestMode)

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
	conf := logger.LogConf{ServiceName: "gin-test"}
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

	// 创建 Gin 路由
	router := gin.New()
	router.Use(GinTracingMiddleware())
	router.Use(GinLoggingMiddleware(testLogger))

	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	// 创建测试请求
	req := httptest.NewRequest("GET", "/test?param=value", nil)
	req.Header.Set("User-Agent", "test-agent")
	req.Header.Set("X-Trace-ID", "trace-123")
	req.Header.Set("X-User-ID", "user-456")

	recorder := httptest.NewRecorder()

	// 执行请求
	router.ServeHTTP(recorder, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, recorder.Code)

	// 验证日志
	logOutput := logBuf.String()
	require.NotEmpty(t, logOutput)

	var logEntry map[string]interface{}
	err = json.Unmarshal([]byte(logOutput), &logEntry)
	require.NoError(t, err)

	assert.Equal(t, "info", logEntry["level"])
	assert.Equal(t, "HTTP request completed", logEntry["msg"])
	assert.Equal(t, "GET", logEntry["http.method"])
	assert.Equal(t, "/test", logEntry["http.path"])
	assert.Equal(t, "param=value", logEntry["http.query"])
	assert.Equal(t, float64(200), logEntry["http.status_code"])
	assert.Equal(t, "test-agent", logEntry["http.user_agent"])
	assert.Equal(t, "trace-123", logEntry["trace_id"])
	assert.Equal(t, "user-456", logEntry["user_id"])
	assert.Contains(t, logEntry, "http.duration_ms")
	assert.Contains(t, logEntry, "http.response_size")
}

func TestStatusCodeToLevel(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   zapcore.Level
	}{
		{200, zap.InfoLevel},
		{201, zap.InfoLevel},
		{300, zap.InfoLevel},
		{400, zap.WarnLevel},
		{404, zap.WarnLevel},
		{500, zap.ErrorLevel},
		{503, zap.ErrorLevel},
		{100, zap.InfoLevel}, // 默认情况
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("status_%d", test.statusCode), func(t *testing.T) {
			level := statusCodeToLevel(test.statusCode)
			assert.Equal(t, test.expected, level)
		})
	}
}
