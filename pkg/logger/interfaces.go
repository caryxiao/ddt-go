package logger

// Logger 定义了日志库应该遵循的接口。
// 这种方式实现了应用层代码与具体日志库（如 Zap, Logrus）的解耦。
type Logger interface {
	// Debugf 记录 debug 级别的日志。
	Debugf(format string, args ...interface{})
	// Infof 记录 info 级别的日志。
	Infof(format string, args ...interface{})
	// Warnf 记录 warn 级别的日志。
	Warnf(format string, args ...interface{})
	// Errorf 记录 error 级别的日志。
	Errorf(format string, args ...interface{})
	// Panicf 记录 panic 级别的日志，并触发 panic。
	Panicf(format string, args ...interface{})
}
