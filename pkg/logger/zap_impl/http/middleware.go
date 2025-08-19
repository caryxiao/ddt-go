package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

// LoggingMiddleware 返回一个 HTTP 中间件，自动记录 HTTP 请求的详细信息
func LoggingMiddleware(l *zap_impl.ZapLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			startTime := time.Now()

			// 从 context 中提取预设的 tags
			tags := logger.Extract(r.Context())

			// 创建一个响应记录器来捕获状态码
			recorder := &responseRecorder{
				ResponseWriter: w,
				statusCode:     200, // 默认状态码
			}

			// 调用下一个处理器
			next.ServeHTTP(recorder, r)

			// 计算请求耗时
			duration := time.Since(startTime)

			// 根据状态码确定日志级别
			level := statusCodeToLevel(recorder.statusCode)

			// 构建日志字段
			fields := make([]zap.Field, 0, len(tags.Values())+8)

			// 添加 context tags
			for k, v := range tags.Values() {
				fields = append(fields, zap.Any(k, v))
			}

			// 添加 HTTP 相关字段
			fields = append(fields,
				zap.String("http.method", r.Method),
				zap.String("http.path", r.URL.Path),
				zap.String("http.query", r.URL.RawQuery),
				zap.Int("http.status_code", recorder.statusCode),
				zap.Float64("http.duration_ms", float64(duration.Nanoseconds())/1e6),
				zap.String("http.user_agent", r.UserAgent()),
				zap.String("http.remote_addr", r.RemoteAddr),
			)

			// 记录日志
			logWithLevel(l.GetRawLogger(), level, "HTTP request completed", fields...)
		})
	}
}

// TracingMiddleware 返回一个中间件，从 HTTP 头中提取 trace 信息并设置到 context 中
func TracingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		tags := logger.NewTags()

		// 提取常见的追踪 ID
		if traceID := r.Header.Get("X-Trace-ID"); traceID != "" {
			tags.Set("trace_id", traceID)
		}
		if requestID := r.Header.Get("X-Request-ID"); requestID != "" {
			tags.Set("request_id", requestID)
		}
		if userID := r.Header.Get("X-User-ID"); userID != "" {
			tags.Set("user_id", userID)
		}

		// 如果有 tags，则设置到 context 中
		if len(tags.Values()) > 0 {
			ctx = logger.SetInContext(ctx, tags)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GinLoggingMiddleware 返回一个 Gin 中间件，自动记录 HTTP 请求的详细信息
func GinLoggingMiddleware(l *zap_impl.ZapLogger) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// 从 context 中提取预设的 tags
		tags := logger.Extract(c.Request.Context())

		// 处理请求
		c.Next()

		// 计算请求耗时
		duration := time.Since(startTime)

		// 根据状态码确定日志级别
		level := statusCodeToLevel(c.Writer.Status())

		// 构建日志字段
		fields := make([]zap.Field, 0, len(tags.Values())+10)

		// 添加 context tags
		for k, v := range tags.Values() {
			fields = append(fields, zap.Any(k, v))
		}

		// 添加 HTTP 相关字段
		fields = append(fields,
			zap.String("http.method", c.Request.Method),
			zap.String("http.path", c.Request.URL.Path),
			zap.String("http.query", c.Request.URL.RawQuery),
			zap.Int("http.status_code", c.Writer.Status()),
			zap.Float64("http.duration_ms", float64(duration.Nanoseconds())/1e6),
			zap.String("http.user_agent", c.Request.UserAgent()),
			zap.String("http.remote_addr", c.ClientIP()),
			zap.Int("http.response_size", c.Writer.Size()),
		)

		// 如果有错误，添加错误信息
		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("http.errors", c.Errors.String()))
		}

		// 记录日志
		logWithLevel(l.GetRawLogger(), level, "HTTP request completed", fields...)
	}
}

// GinTracingMiddleware 返回一个 Gin 中间件，从 HTTP 头中提取 trace 信息并设置到 context 中
func GinTracingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		tags := logger.NewTags()

		// 提取常见的追踪 ID
		if traceID := c.GetHeader("X-Trace-ID"); traceID != "" {
			tags.Set("trace_id", traceID)
		}
		if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
			tags.Set("request_id", requestID)
		}
		if userID := c.GetHeader("X-User-ID"); userID != "" {
			tags.Set("user_id", userID)
		}

		// 从 URL 参数或表单中提取用户 ID（可选）
		if userID := c.Query("user_id"); userID != "" && !tags.Has("user_id") {
			tags.Set("user_id", userID)
		}

		// 如果有 tags，则设置到 context 中
		if len(tags.Values()) > 0 {
			ctx = logger.SetInContext(ctx, tags)
			c.Request = c.Request.WithContext(ctx)
		}

		c.Next()
	}
}

// GinRecoveryMiddleware 返回一个 Gin 恢复中间件，记录 panic 信息
func GinRecoveryMiddleware(l *zap_impl.ZapLogger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// 从 context 中提取 tags
		tags := logger.Extract(c.Request.Context())
		fields := make([]zap.Field, 0, len(tags.Values())+5)

		// 添加 context tags
		for k, v := range tags.Values() {
			fields = append(fields, zap.Any(k, v))
		}

		// 添加 panic 相关信息
		fields = append(fields,
			zap.String("http.method", c.Request.Method),
			zap.String("http.path", c.Request.URL.Path),
			zap.String("http.remote_addr", c.ClientIP()),
			zap.Any("panic", recovered),
		)

		// 记录错误日志
		l.GetRawLogger().Error("HTTP request panic recovered", fields...)

		// 返回 500 错误
		c.AbortWithStatus(http.StatusInternalServerError)
	})
}

// responseRecorder 用于记录 HTTP 响应的状态码
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *responseRecorder) Write(data []byte) (int, error) {
	return r.ResponseWriter.Write(data)
}

// statusCodeToLevel 将 HTTP 状态码映射到日志级别
func statusCodeToLevel(statusCode int) zapcore.Level {
	switch {
	case statusCode >= 200 && statusCode < 400:
		return zap.InfoLevel
	case statusCode >= 400 && statusCode < 500:
		return zap.WarnLevel
	case statusCode >= 500:
		return zap.ErrorLevel
	default:
		return zap.InfoLevel
	}
}

// logWithLevel 根据指定的日志级别来记录日志
func logWithLevel(logger *zap.Logger, level zapcore.Level, msg string, fields ...zap.Field) {
	switch level {
	case zapcore.DebugLevel:
		logger.Debug(msg, fields...)
	case zapcore.InfoLevel:
		logger.Info(msg, fields...)
	case zapcore.WarnLevel:
		logger.Warn(msg, fields...)
	case zapcore.ErrorLevel:
		logger.Error(msg, fields...)
	case zapcore.DPanicLevel:
		logger.DPanic(msg, fields...)
	case zapcore.PanicLevel:
		logger.Panic(msg, fields...)
	case zapcore.FatalLevel:
		logger.Fatal(msg, fields...)
	}
}
