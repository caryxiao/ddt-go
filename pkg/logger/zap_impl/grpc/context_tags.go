package grpc

import (
	"context"
	"encoding/json"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/caryxiao/ddt-go/pkg/logger"
)

const (
	// MetadataKeyPrefix 是用于在 gRPC metadata 中传递 tags 的键前缀
	MetadataKeyPrefix = "logger-tag-"
)

// UnaryClientTagsInterceptor 返回一个客户端拦截器，
// 它会将 context 中的 tags 通过 gRPC metadata 传递到服务端
func UnaryClientTagsInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		// 提取 context 中的 tags
		tags := logger.Extract(ctx)
		if len(tags.Values()) > 0 {
			// 将 tags 转换为 gRPC metadata
			md, _ := metadata.FromOutgoingContext(ctx)
			if md == nil {
				md = metadata.New(nil)
			} else {
				md = md.Copy()
			}

			for k, v := range tags.Values() {
				// 将值序列化为 JSON 字符串
				if valueBytes, err := json.Marshal(v); err == nil {
					md.Set(MetadataKeyPrefix+k, string(valueBytes))
				}
			}

			// 更新 context 的 metadata
			ctx = metadata.NewOutgoingContext(ctx, md)
		}

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// UnaryServerTagsInterceptor 返回一个服务端拦截器，
// 它会从 gRPC metadata 中提取 tags 并注入到 context 中
func UnaryServerTagsInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// 从 metadata 中提取 tags
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			tags := logger.NewTags()

			for key, values := range md {
				if strings.HasPrefix(key, MetadataKeyPrefix) && len(values) > 0 {
					// 提取真实的 tag 键
					tagKey := strings.TrimPrefix(key, MetadataKeyPrefix)

					// 反序列化值
					var value interface{}
					if err := json.Unmarshal([]byte(values[0]), &value); err == nil {
						tags.Set(tagKey, value)
					}
				}
			}

			// 如果有 tags，则将其注入到 context 中
			if len(tags.Values()) > 0 {
				ctx = logger.SetInContext(ctx, tags)
			}
		}

		return handler(ctx, req)
	}
}

// StreamClientTagsInterceptor 返回一个客户端流拦截器，用于传递 tags
func StreamClientTagsInterceptor() grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		// 提取 context 中的 tags
		tags := logger.Extract(ctx)
		if len(tags.Values()) > 0 {
			// 将 tags 转换为 gRPC metadata
			md, _ := metadata.FromOutgoingContext(ctx)
			if md == nil {
				md = metadata.New(nil)
			} else {
				md = md.Copy()
			}

			for k, v := range tags.Values() {
				if valueBytes, err := json.Marshal(v); err == nil {
					md.Set(MetadataKeyPrefix+k, string(valueBytes))
				}
			}

			ctx = metadata.NewOutgoingContext(ctx, md)
		}

		return streamer(ctx, desc, cc, method, opts...)
	}
}

// StreamServerTagsInterceptor 返回一个服务端流拦截器，用于提取 tags
func StreamServerTagsInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := ss.Context()

		// 从 metadata 中提取 tags
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			tags := logger.NewTags()

			for key, values := range md {
				if strings.HasPrefix(key, MetadataKeyPrefix) && len(values) > 0 {
					tagKey := strings.TrimPrefix(key, MetadataKeyPrefix)
					var value interface{}
					if err := json.Unmarshal([]byte(values[0]), &value); err == nil {
						tags.Set(tagKey, value)
					}
				}
			}

			if len(tags.Values()) > 0 {
				ctx = logger.SetInContext(ctx, tags)
				// 创建一个包装的 ServerStream，使用新的 context
				wrappedStream := &wrappedServerStreamWithContext{
					ServerStream: ss,
					ctx:          ctx,
				}
				return handler(srv, wrappedStream)
			}
		}

		return handler(srv, ss)
	}
}

// wrappedServerStreamWithContext 包装 ServerStream 以提供新的 context
type wrappedServerStreamWithContext struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStreamWithContext) Context() context.Context {
	return w.ctx
}
