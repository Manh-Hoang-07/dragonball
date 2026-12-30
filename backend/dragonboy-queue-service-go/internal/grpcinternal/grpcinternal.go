package grpcinternal

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// MetadataKey là khóa metadata nội bộ dùng để xác thực caller giữa các
// service (chỉ service trong cùng mạng nội bộ mới biết token).
const MetadataKey = "x-internal-token"

// UnaryServerInterceptor chặn mọi RPC thiếu metadata token hoặc token sai.
// So sánh token bằng constant-time để tránh timing attack.
// Service phải fail fast ở config.Load() khi token rỗng — interceptor này
// không tự do cho qua khi token rỗng.
func UnaryServerInterceptor(expected string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing internal token")
		}
		vals := md.Get(MetadataKey)
		if len(vals) == 0 || !constantTimeEqual(vals[0], expected) {
			return nil, status.Error(codes.Unauthenticated, "invalid internal token")
		}
		return handler(ctx, req)
	}
}

// UnaryClientInterceptor đính kèm token vào mọi RPC đi ra. Token rỗng thì
// không đính kèm (server sẽ từ chối) — tránh che giấu cấu hình thiếu.
func UnaryClientInterceptor(token string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if token != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, MetadataKey, token)
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// DialOptions trả về các DialOption dùng chung cho mọi gRPC client nội bộ:
// insecure transport (mạng nội bộ, không TLS) + interceptor gắn token.
func DialOptions(token string) []grpc.DialOption {
	return []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(UnaryClientInterceptor(token)),
	}
}

// constantTimeEqual so sánh chuỗi mà không lộ vị trí khác nhau đầu tiên.
func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	diff := 0
	for i := range a {
		diff |= int(a[i]) ^ int(b[i])
	}
	return diff == 0
}