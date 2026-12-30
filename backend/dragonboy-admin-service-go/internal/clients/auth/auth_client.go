// Package auth port src/service-ngoai/auth/auth.service.ts: gRPC client
// tới auth-service (AUTH_URL), cùng RPC, không thay đổi error translation
// (lỗi downstream giữ nguyên gRPC code/details — handler map qua errs.Translate).
package auth

import (
	"context"

	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"

	"github.com/DANG-PH/admin-service-go/internal/grpcinternal"
	"google.golang.org/grpc"
)

// Client là contract dùng trong domain (consumer defines interface).
type Client interface {
	HandleChangeEmail(ctx context.Context, req *pb.ChangeEmailRequest) (*pb.ChangeEmailResponse, error)
	HandleGetEmail(ctx context.Context, req *pb.GetEmailUserRequest) (*pb.GetEmailUserResponse, error)
	HandleChangePassword(ctx context.Context, req *pb.ChangePasswordRequest) (*pb.ChangePasswordResponse, error)
	HandleCheckAccount(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error)
	HandleSendEmailToUser(ctx context.Context, req *pb.SendEmailToUserRequest) (*pb.SendemailToUserResponse, error)
	HandleSystemChangePassword(ctx context.Context, req *pb.SystemChangePasswordRequest) (*pb.SystemChangePasswordResponse, error)
	HandleSetTokenVersion(ctx context.Context, req *pb.SetTokenVersionRequest) (*pb.SetTokenVersionResponse, error)
	HandleGetEmailByUsername(ctx context.Context, req *pb.GetEmailUserByUsernameRequest) (*pb.GetEmailUserByUsernameResponse, error)
	Close() error
}

type client struct {
	grpc pb.AuthServiceClient
	conn *grpc.ClientConn
}

// New dial AUTH_URL (insecure — khớp NestJS Transport.GRPC mặc định trong TS).
// Dial lỗi → trả error để app fail fast, giống module init thất bại.
func New(addr, internalToken string) (Client, error) {
	if addr == "" {
		return nil, errEmptyAddr
	}
	conn, err := grpc.NewClient(addr, grpcinternal.DialOptions(internalToken)...)
	if err != nil {
		return nil, err
	}
	return &client{grpc: pb.NewAuthServiceClient(conn), conn: conn}, nil
}

func (c *client) Close() error { return c.conn.Close() }

func (c *client) HandleChangeEmail(ctx context.Context, req *pb.ChangeEmailRequest) (*pb.ChangeEmailResponse, error) {
	return c.grpc.ChangeEmail(ctx, req)
}
func (c *client) HandleGetEmail(ctx context.Context, req *pb.GetEmailUserRequest) (*pb.GetEmailUserResponse, error) {
	return c.grpc.GetEmailUser(ctx, req)
}
func (c *client) HandleChangePassword(ctx context.Context, req *pb.ChangePasswordRequest) (*pb.ChangePasswordResponse, error) {
	return c.grpc.ChangePassword(ctx, req)
}
func (c *client) HandleCheckAccount(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	return c.grpc.CheckAccount(ctx, req)
}
func (c *client) HandleSendEmailToUser(ctx context.Context, req *pb.SendEmailToUserRequest) (*pb.SendemailToUserResponse, error) {
	return c.grpc.SendEmailToUser(ctx, req)
}
func (c *client) HandleSystemChangePassword(ctx context.Context, req *pb.SystemChangePasswordRequest) (*pb.SystemChangePasswordResponse, error) {
	return c.grpc.SystemChangePassword(ctx, req)
}
func (c *client) HandleSetTokenVersion(ctx context.Context, req *pb.SetTokenVersionRequest) (*pb.SetTokenVersionResponse, error) {
	return c.grpc.SetTokenVersion(ctx, req)
}
func (c *client) HandleGetEmailByUsername(ctx context.Context, req *pb.GetEmailUserByUsernameRequest) (*pb.GetEmailUserByUsernameResponse, error) {
	return c.grpc.GetEmailUserByUsername(ctx, req)
}
