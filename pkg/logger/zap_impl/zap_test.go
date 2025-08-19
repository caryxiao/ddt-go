package zap_impl

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/caryxiao/ddt-go/pkg/logger"
)

// resetGlobalLogger 用于在测试之间重置全局 logger 实例，避免测试间的相互影响。
func resetGlobalLogger() {
	ResetGlobalForTest()
}

// TestInit_Singleton 测试 Init 函数的单例行为。
func TestInit_Singleton(t *testing.T) {
	resetGlobalLogger()
	defer resetGlobalLogger()

	conf := logger.LogConf{Mode: "console", ServiceName: "test"}
	l1, err1 := Init(conf)
	require.NoError(t, err1)
	require.NotNil(t, l1)

	// 第二次调用 Init
	l2, err2 := Init(conf)
	require.NoError(t, err2)
	// 应该返回与第一次完全相同的实例
	assert.Same(t, l1, l2)
}

// TestConsoleOutput 测试控制台模式下的日志输出。
func TestConsoleOutput(t *testing.T) {
	resetGlobalLogger()
	defer resetGlobalLogger()

	// 使用一个内存 buffer 来捕获日志输出
	var buffer bytes.Buffer
	// 关键：创建一个临时的 zap core，将输出指向我们的 buffer
	encoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	writer := zapcore.AddSync(&buffer)
	core := zapcore.NewCore(encoder, writer, zap.InfoLevel)
	// 用这个 core 来创建一个 logger 实例
	tempLogger := &ZapLogger{Logger: zap.New(core)}

	// 执行日志记录操作
	tempLogger.Infof("User %s logged in", "testuser")
	tempLogger.Warnf("Disk space is running low")

	// 验证 buffer 中的内容
	output := buffer.String()
	assert.Contains(t, output, "INFO")
	assert.Contains(t, output, "User testuser logged in")
	assert.Contains(t, output, "WARN")
	assert.Contains(t, output, "Disk space is running low")
}

// TestFileOutput_JSONFormatAndLevels 测试文件（volume）模式下的输出。
func TestFileOutput_JSONFormatAndLevels(t *testing.T) {
	resetGlobalLogger()
	defer resetGlobalLogger()

	// 创建一个临时目录用于存放日志文件
	tempDir, err := ioutil.TempDir("", "logger_test_")
	require.NoError(t, err)
	// 测试结束后清理临时目录
	defer os.RemoveAll(tempDir)

	conf := logger.LogConf{
		Mode:        "volume",
		Path:        tempDir,
		Level:       "info",
		ServiceName: "file-test",
	}
	log, err := Init(conf)
	require.NoError(t, err)
	require.NotNil(t, log)

	// 记录不同级别的日志
	log.Infof("Request received")
	log.Warnf("Operation took too long")
	log.Errorf("Database connection failed")

	// Zap 是异步写入的，需要短暂同步一下确保日志已写入文件
	log.Sync()

	// --- 验证 access.log ---
	accessLogPath := filepath.Join(tempDir, "access.log")
	accessData, err := ioutil.ReadFile(accessLogPath)
	require.NoError(t, err)
	accessLogContent := string(accessData)

	// access.log 只应包含 INFO 日志
	assert.Contains(t, accessLogContent, `"level":"info"`)
	assert.Contains(t, accessLogContent, `"msg":"Request received"`)
	assert.NotContains(t, accessLogContent, `"level":"warn"`)
	assert.NotContains(t, accessLogContent, `"level":"error"`)

	// 验证 JSON 格式
	var accessLogEntry map[string]interface{}
	err = json.Unmarshal([]byte(strings.Split(accessLogContent, "\n")[0]), &accessLogEntry)
	require.NoError(t, err, "access log should be valid JSON")
	assert.Equal(t, "file-test", accessLogEntry["service"])

	// --- 验证 error.log ---
	errorLogPath := filepath.Join(tempDir, "error.log")
	errorData, err := ioutil.ReadFile(errorLogPath)
	require.NoError(t, err)
	errorLogContent := string(errorData)

	// error.log 应包含 WARN 和 ERROR 日志
	assert.Contains(t, errorLogContent, `"level":"warn"`)
	assert.Contains(t, errorLogContent, `"msg":"Operation took too long"`)
	assert.Contains(t, errorLogContent, `"level":"error"`)
	assert.Contains(t, errorLogContent, `"msg":"Database connection failed"`)
	assert.NotContains(t, errorLogContent, `"level":"info"`)
}
