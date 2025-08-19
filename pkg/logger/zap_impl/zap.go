package zap_impl

import (
	"errors"
	"os"
	"path"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/caryxiao/ddt-go/pkg/logger"
)

var (
	ErrLogPathNotSet        = errors.New("log path must be set in volume mode")
	ErrLogServiceNameNotSet = errors.New("log service name must be set")
)

// ZapLogger 是 logger.Logger 接口的 zap 实现。
type ZapLogger struct {
	*zap.Logger
	Opts *Options // 存储所有配置选项
}

var (
	globalLogger *ZapLogger
	once         sync.Once
)

// ResetGlobalForTest 提供一个在测试中重置全局 logger 的方法。
// 注意：这只应该在测试代码中被调用。
func ResetGlobalForTest() {
	once = sync.Once{}
	globalLogger = nil
}

// GetGlobalLogger 返回全局日志记录器实例。
// 应用程序的其他部分应该通过这个函数来获取 logger。
func GetGlobalLogger() *ZapLogger {
	return globalLogger
}

// Init 根据配置初始化全局日志记录器。
// 使用 sync.Once 确保在整个应用程序生命周期中只初始化一次。
func Init(c logger.LogConf, opts ...Option) (*ZapLogger, error) {
	var err error
	once.Do(func() {
		var zapCore zapcore.Core
		// 合并默认选项和用户自定义选项
		finalOpts := NewOptions(opts...)

		// 将字符串级别的日志转换为 zapcore.Level
		level := zap.NewAtomicLevel()
		if err = level.UnmarshalText([]byte(c.Level)); err != nil {
			// 如果解析失败，默认为 info 级别
			level.SetLevel(zap.InfoLevel)
		}

		// 根据模式选择日志输出核心
		switch c.Mode {
		case "console":
			// 开发模式：输出到控制台，格式更易读
			zapCore = setupWithConsole(level, finalOpts)
		case "volume":
			// 生产模式：输出到文件，带日志轮转
			if c.Path == "" {
				err = ErrLogPathNotSet
				return
			}
			zapCore = setupWithFiles(c, level, finalOpts)
		default:
			// 默认使用控制台模式
			zapCore = setupWithConsole(level, finalOpts)
		}

		// 异步模式暂时不实现，因为需要复杂的异步 core 包装
		// 在高性能场景下，Zap 本身已经足够快
		if c.Async {
			// 记录警告：异步模式尚未实现
			// 可以在未来版本中添加基于 channel 的异步写入器
		}

		// 创建最终的 zap.Logger 实例
		// AddCallerSkip(1) 是为了确保日志输出的调用位置是正确的业务代码位置，而不是 logger 包内部。
		zaplogger := zap.New(zapCore, zap.AddCaller(), zap.AddCallerSkip(1), zap.Fields(zap.String("service", c.ServiceName)))
		globalLogger = &ZapLogger{
			Logger: zaplogger,
			Opts:   finalOpts,
		}
	})

	return globalLogger, err
}

// setupWithConsole 设置控制台输出核心。
func setupWithConsole(level zap.AtomicLevel, opts *Options) zapcore.Core {
	// 使用更适合开发的编码器配置
	encoderConfig := zap.NewDevelopmentEncoderConfig()
	encoderConfig.EncodeTime = customTimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder // 带颜色的级别，易于区分

	return zapcore.NewCore(
		zapcore.NewConsoleEncoder(encoderConfig),
		zapcore.Lock(os.Stdout), // 锁定标准输出以保证并发安全
		level,
	)
}

// setupWithFiles 设置文件输出核心，并集成 lumberjack 实现日志轮转。
func setupWithFiles(c logger.LogConf, level zap.AtomicLevel, opts *Options) zapcore.Core {
	// 使用标准的 JSON 编码器，便于机器解析
	encoder := zapcore.NewJSONEncoder(zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     customTimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	})

	// 为不同级别的日志创建不同的写入器 (writer)
	// Info 及以下级别的日志写入 access.log
	accessWriter := getLogWriter(path.Join(c.Path, "access.log"), c)
	// Warn 及以上级别的日志写入 error.log
	errorWriter := getLogWriter(path.Join(c.Path, "error.log"), c)

	// 使用 zapcore.NewTee 创建一个“分叉”核心，它可以同时将日志写入多个目的地。
	// 这样，error.log 中会包含 warn 和 error 日志，而 access.log 只包含 info 和 debug。
	return zapcore.NewTee(
		// DEBUG 和 INFO 级别的日志
		zapcore.NewCore(encoder, zapcore.AddSync(accessWriter), zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
			return lvl <= zapcore.InfoLevel && lvl >= level.Level()
		})),
		// WARN, ERROR, DPANIC, PANIC, FATAL 级别的日志
		zapcore.NewCore(encoder, zapcore.AddSync(errorWriter), zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
			return lvl >= zapcore.WarnLevel && lvl >= level.Level()
		})),
	)
}

// getLogWriter 创建一个 lumberjack.Logger 实例，用于日志轮转。
func getLogWriter(filePath string, c logger.LogConf) *lumberjack.Logger {
	if c.KeepDays == 0 {
		c.KeepDays = 7 // 默认保留7天
	}
	return &lumberjack.Logger{
		Filename:   filePath,   // 日志文件路径
		MaxSize:    100,        // 每个日志文件最大尺寸，单位 M
		MaxBackups: 5,          // 最多保留的旧日志文件个数
		MaxAge:     c.KeepDays, // 文件最多保留天数
		Compress:   c.Compress, // 是否压缩旧文件
	}
}

// customTimeEncoder 自定义时间格式化。
func customTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
}

// --- 实现 logger.Logger 接口 ---

// 使用 zap 的 SugaredLogger 来支持 format 格式化字符串。
func (l *ZapLogger) Debugf(format string, args ...interface{}) { l.Sugar().Debugf(format, args...) }
func (l *ZapLogger) Infof(format string, args ...interface{})  { l.Sugar().Infof(format, args...) }
func (l *ZapLogger) Warnf(format string, args ...interface{})  { l.Sugar().Warnf(format, args...) }
func (l *ZapLogger) Errorf(format string, args ...interface{}) { l.Sugar().Errorf(format, args...) }
func (l *ZapLogger) Panicf(format string, args ...interface{}) { l.Sugar().Panicf(format, args...) }

// GetRawLogger 获取原始的 zap.Logger 实例，用于一些需要 zap Logger 的特定场景。
func (l *ZapLogger) GetRawLogger() *zap.Logger {
	return l.Logger
}
