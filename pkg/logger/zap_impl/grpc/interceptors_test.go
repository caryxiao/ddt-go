package grpc

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/caryxiao/ddt-go/pkg/logger"
	"github.com/caryxiao/ddt-go/pkg/logger/zap_impl"
)

// --- Mock gRPC Service Implementation ---

// testServiceImpl 是生成的 TestServiceServer 接口的实现
type testServiceImpl struct {
	UnimplementedTestServiceServer // 嵌入未实现的服务器，以满足接口要求
}

func (s *testServiceImpl) Success(ctx context.Context, in *Request) (*Response, error) {
	return &Response{Message: "OK"}, nil
}

func (s *testServiceImpl) Fail(ctx context.Context, in *Request) (*Response, error) {
	return nil, status.Error(codes.Internal, "internal error")
}

// --- Test Setup ---

// setupTestServer 搭建内存 gRPC 测试环境
func setupTestServer(t *testing.T, log *zap_impl.ZapLogger) (TestServiceClient, func()) {
	lis := bufconn.Listen(1024 * 1024)
	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			UnaryServerTagsInterceptor(), // 先提取 tags
			UnaryServerInterceptor(log),  // 再记录日志
		),
	)
	// 注册服务，使用生成的代码
	RegisterTestServiceServer(s, &testServiceImpl{})

	go func() {
		if err := s.Serve(lis); err != nil {
			t.Logf("Server exited with error: %v", err)
		}
	}()

	conn, err := grpc.DialContext(context.Background(), "bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithInsecure(),
		grpc.WithUnaryInterceptor(UnaryClientTagsInterceptor()), // 添加客户端 tags 传递
	)
	require.NoError(t, err)

	cleanup := func() {
		conn.Close()
		s.Stop()
	}

	// 返回生成的客户端
	client := NewTestServiceClient(conn)
	return client, cleanup
}

// --- Tests ---

func TestUnaryServerInterceptor(t *testing.T) {
	// 1. 准备：捕获日志输出到 buffer
	var logBuf bytes.Buffer
	// 使用与生产环境一致的 JSON 编码器配置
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

	// 重新使用 Init 来获取一个正确的 logger 实例
	zap_impl.ResetGlobalForTest()
	conf := logger.LogConf{ServiceName: "interceptor-test"}
	testLogger, err := zap_impl.Init(conf)
	require.NoError(t, err)

	// 关键：替换 logger 内部的 core，使其输出到我们的 buffer
	testLogger.Logger = testLogger.WithOptions(zap.WrapCore(func(zapcore.Core) zapcore.Core {
		return core
	}))

	// 2. 准备：设置测试服务器
	client, cleanup := setupTestServer(t, testLogger)
	defer cleanup()

	// 3. 测试：调用成功的 gRPC 方法
	ctx := context.Background()
	ctx = logger.SetInContext(ctx, logger.NewTags().Set("trace_id", "trace-123"))
	_, err = client.Success(ctx, &Request{Value: "test"})
	require.NoError(t, err)

	// 4. 验证：成功的日志
	logOutput := logBuf.String()
	require.NotEmpty(t, logOutput, "Expected log output to be captured")
	var logEntry map[string]interface{}
	err = json.Unmarshal([]byte(logOutput), &logEntry)
	require.NoError(t, err, "log output should be valid JSON")

	assert.Equal(t, "info", logEntry["level"])
	assert.Equal(t, "finished unary server call", logEntry["msg"])
	assert.Equal(t, "grpc.TestService", logEntry["grpc.service"])
	assert.Equal(t, "Success", logEntry["grpc.method"])
	assert.Equal(t, "OK", logEntry["grpc.code"])
	assert.Equal(t, "trace-123", logEntry["trace_id"])
	assert.Contains(t, logEntry, "grpc.duration_ms")

	// 5. 清空 buffer
	logBuf.Reset()

	// 6. 测试：调用失败的 gRPC 方法
	_, err = client.Fail(context.Background(), &Request{Value: "fail"})
	require.Error(t, err)

	// 7. 验证：失败的日志
	logOutput = logBuf.String()
	err = json.Unmarshal([]byte(logOutput), &logEntry)
	require.NoError(t, err)

	assert.Equal(t, "error", logEntry["level"])
	assert.Equal(t, "finished unary server call", logEntry["msg"])
	assert.Equal(t, "Fail", logEntry["grpc.method"])
	assert.Equal(t, "Internal", logEntry["grpc.code"])
	assert.Contains(t, logEntry, "error")
	assert.Equal(t, "rpc error: code = Internal desc = internal error", logEntry["error"])
}
