package grpc

import (
	"context"
	"path"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/peer"

	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

// UnaryServerInterceptor 返回一个 gRPC 服务端的一元拦截器。
// 该拦截器会自动记录每个请求的详细信息。
func UnaryServerInterceptor(l *zap_impl.ZapLogger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		startTime := time.Now()

		// 在调用 handler 之前提取 context tags
		tags := logger.Extract(ctx)

		// 调用实际的 gRPC 方法
		resp, err := handler(ctx, req)
		// 检查决策器，看是否需要记录此条日志
		if !l.Opts.ShouldLog(info.FullMethod, err) {
			return resp, err
		}

		// 从错误中提取 gRPC code
		code := l.Opts.CodeFunc(err)
		// 根据 code 获取对应的日志级别
		level := l.Opts.LevelFunc(code)
		// 计算耗时
		duration := l.Opts.DurationFunc(time.Since(startTime))

		// 构建日志字段
		fields := make([]zap.Field, 0, len(tags.Values())+5)
		// 添加 context tags
		for k, v := range tags.Values() {
			fields = append(fields, zap.Any(k, v))
		}

		// 添加 gRPC 相关的字段
		fields = append(fields, serverCallFields(info.FullMethod)...)
		fields = append(fields, zap.String("grpc.code", code.String()), duration)
		if err != nil {
			fields = append(fields, zap.Error(err))
		}

		// 根据级别记录日志
		logWithLevel(l.GetRawLogger(), level, "finished unary server call", fields...)

		return resp, err
	}
}

// StreamServerInterceptor 返回一个 gRPC 服务端的流式拦截器。
// 它主要记录流的建立和关闭信息。
func StreamServerInterceptor(l *zap_impl.ZapLogger) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		startTime := time.Now()
		// 调用实际的流式处理 handler
		err := handler(srv, ss)
		if !l.Opts.ShouldLog(info.FullMethod, err) {
			return err
		}

		code := l.Opts.CodeFunc(err)
		level := l.Opts.LevelFunc(code)
		duration := l.Opts.DurationFunc(time.Since(startTime))

		tags := logger.Extract(ss.Context())
		fields := make([]zap.Field, 0, len(tags.Values())+5)
		for k, v := range tags.Values() {
			fields = append(fields, zap.Any(k, v))
		}

		fields = append(fields, serverCallFields(info.FullMethod)...)
		fields = append(fields, zap.String("grpc.code", code.String()), duration)
		if err != nil {
			fields = append(fields, zap.Error(err))
		}

		logWithLevel(l.GetRawLogger(), level, "finished stream server call", fields...)

		return err
	}
}

// UnaryClientInterceptor 返回一个 gRPC 客户端的一元拦截器。
// 该拦截器会自动记录每个客户端请求的详细信息。
func UnaryClientInterceptor(l *zap_impl.ZapLogger) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		startTime := time.Now()

		// 在调用前提取 context tags
		tags := logger.Extract(ctx)

		// 调用实际的 gRPC 方法
		err := invoker(ctx, method, req, reply, cc, opts...)

		// 检查决策器，看是否需要记录此条日志
		if !l.Opts.ShouldLog(method, err) {
			return err
		}

		// 从错误中提取 gRPC code
		code := l.Opts.CodeFunc(err)
		// 根据 code 获取对应的日志级别
		level := l.Opts.LevelFunc(code)
		// 计算耗时
		duration := l.Opts.DurationFunc(time.Since(startTime))

		// 构建日志字段
		fields := make([]zap.Field, 0, len(tags.Values())+5)
		// 添加 context tags
		for k, v := range tags.Values() {
			fields = append(fields, zap.Any(k, v))
		}

		// 添加 gRPC 相关的字段
		fields = append(fields, clientCallFields(method)...)
		fields = append(fields, zap.String("grpc.code", code.String()), duration)
		if err != nil {
			fields = append(fields, zap.Error(err))
		}

		// 根据级别记录日志
		logWithLevel(l.GetRawLogger(), level, "finished unary client call", fields...)

		return err
	}
}

// StreamClientInterceptor 返回一个 gRPC 客户端的流式拦截器。
// 它主要记录流的建立和关闭信息。
func StreamClientInterceptor(l *zap_impl.ZapLogger) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		startTime := time.Now()

		// 在调用前提取 context tags
		tags := logger.Extract(ctx)

		// 调用实际的流式处理 streamer
		stream, err := streamer(ctx, desc, cc, method, opts...)

		if !l.Opts.ShouldLog(method, err) {
			return stream, err
		}

		code := l.Opts.CodeFunc(err)
		level := l.Opts.LevelFunc(code)
		duration := l.Opts.DurationFunc(time.Since(startTime))

		fields := make([]zap.Field, 0, len(tags.Values())+5)
		for k, v := range tags.Values() {
			fields = append(fields, zap.Any(k, v))
		}

		fields = append(fields, clientCallFields(method)...)
		fields = append(fields, zap.String("grpc.code", code.String()), duration)
		if err != nil {
			fields = append(fields, zap.Error(err))
		}

		logWithLevel(l.GetRawLogger(), level, "finished stream client call", fields...)

		return stream, err
	}
}

// serverCallFields 提取 gRPC 服务端调用的相关字段。
func serverCallFields(fullMethod string) []zap.Field {
	return []zap.Field{
		zap.String("grpc.system", "server"),
		zap.String("grpc.service", path.Dir(fullMethod)[1:]),
		zap.String("grpc.method", path.Base(fullMethod)),
	}
}

// clientCallFields 提取 gRPC 客户端调用的相关字段。
func clientCallFields(fullMethod string) []zap.Field {
	return []zap.Field{
		zap.String("grpc.system", "client"),
		zap.String("grpc.service", path.Dir(fullMethod)[1:]),
		zap.String("grpc.method", path.Base(fullMethod)),
	}
}

// addPeerInfo 从 context 中提取客户端地址信息并添加到日志字段中。
func addPeerInfo(ctx context.Context, fields []zap.Field) []zap.Field {
	if p, ok := peer.FromContext(ctx); ok {
		fields = append(fields, zap.String("grpc.peer_addr", p.Addr.String()))
	}
	return fields
}

// logWithLevel 根据指定的日志级别来记录日志。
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
