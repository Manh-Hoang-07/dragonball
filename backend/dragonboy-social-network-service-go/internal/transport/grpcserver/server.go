package grpcserver

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"google.golang.org/grpc"

	"github.com/DANG-PH/social-network-service-go/internal/grpcinternal"
)

// Server bọc *grpc.Server kèm lifecycle (listen + graceful shutdown).
// Tách lớp này để app.go không phải quản trực tiếp net.Listen/Serve.
// Mọi RPC đi qua UnaryServerInterceptor của grpcinternal: caller phải đính
// kèm metadata x-internal-token đúng GRPC_INTERNAL_TOKEN, nếu không bị
// từ chối Unauthenticated. Token rỗng đã bị chặn ở config.Load().
type Server struct {
	log  *slog.Logger
	s    *grpc.Server
	port string
}

func NewServer(log *slog.Logger, port, internalToken string) *Server {
	s := grpc.NewServer(grpc.UnaryInterceptor(grpcinternal.UnaryServerInterceptor(internalToken)))
	return &Server{log: log, s: s, port: port}
}

// GRPC trả về *grpc.Server thô để app.go gọi pb.Register...ServiceServer(s, handler).
func (s *Server) GRPC() *grpc.Server { return s.s }

// Run block cho đến khi ctx hủy hoặc Serve lỗi.
func (s *Server) Run(ctx context.Context) error {
	lis, err := net.Listen("tcp", ":"+s.port)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	s.log.Info("gRPC server listening", "port", s.port)

	errCh := make(chan error, 1)
	go func() { errCh <- s.s.Serve(lis) }()

	select {
	case <-ctx.Done():
		s.log.Info("gRPC server shutting down")
		s.s.GracefulStop() // đợi RPC đang chạy xong, không nhận RPC mới
		return nil
	case err := <-errCh:
		return err
	}
}