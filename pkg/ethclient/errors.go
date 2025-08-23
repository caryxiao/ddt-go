package ethclient

import "errors"

// 客户端错误定义
var (
	// 配置错误
	ErrInvalidRpcURL  = errors.New("invalid RPC URL")
	ErrInvalidChainID = errors.New("invalid chain ID")
	ErrInvalidConfig  = errors.New("invalid configuration")

	// 连接错误
	ErrConnectionFailed  = errors.New("connection failed")
	ErrConnectionClosed  = errors.New("connection closed")
	ErrConnectionTimeout = errors.New("connection timeout")

	// 请求错误
	ErrRequestFailed   = errors.New("request failed")
	ErrRequestTimeout  = errors.New("request timeout")
	ErrInvalidResponse = errors.New("invalid response")
	ErrBlockNotFound   = errors.New("block not found")
	ErrLogQueryFailed  = errors.New("log query failed")

	// 数据错误
	ErrInvalidBlockNumber = errors.New("invalid block number")
	ErrInvalidAddress     = errors.New("invalid address")
	ErrInvalidTopic       = errors.New("invalid topic")
	ErrBlockRangeTooLarge = errors.New("block range too large")

	// 客户端状态错误
	ErrClientNotInitialized = errors.New("client not initialized")
	ErrClientClosed         = errors.New("client closed")
	ErrMaxRetriesExceeded   = errors.New("max retries exceeded")
)

// EthClientError 以太坊客户端错误
type EthClientError struct {
	Op      string // 操作名称
	Err     error  // 原始错误
	Message string // 错误消息
}

func (e *EthClientError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Op + ": " + e.Err.Error()
	}
	return e.Op + ": unknown error"
}

func (e *EthClientError) Unwrap() error {
	return e.Err
}

// NewEthClientError 创建以太坊客户端错误
func NewEthClientError(op string, err error, message string) *EthClientError {
	return &EthClientError{
		Op:      op,
		Err:     err,
		Message: message,
	}
}

// WrapError 包装错误
func WrapError(op string, err error) error {
	if err == nil {
		return nil
	}
	return NewEthClientError(op, err, "")
}
