package auth

import (
	"context"
	"errors"

	userpb "github.com/DANG-PH/auth-service-go/internal/protocol/pb/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// UserClient khớp UserService TS (user.service.ts): chỉ handleRegister (Register RPC).
type UserClient interface {
	HandleRegister(ctx context.Context, req *userpb.RegisterRequest) (*userpb.RegisterResponse, error)
	Close() error
}

type userClientImpl struct {
	client userpb.UserServiceClient
	conn   *grpc.ClientConn
}

func NewUserClient(addr string) (*userClientImpl, error) {
	if addr == "" {
		return nil, nil // USER_URL trống: register fast-path sẽ fail -> compensate (khớp TS nếu user service down).
	}
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &userClientImpl{client: userpb.NewUserServiceClient(conn), conn: conn}, nil
}

func (u *userClientImpl) HandleRegister(ctx context.Context, req *userpb.RegisterRequest) (*userpb.RegisterResponse, error) {
	if u == nil || u.client == nil {
		return nil, errUserUnavailable
	}
	return u.client.Register(ctx, req)
}

func (u *userClientImpl) Close() error {
	if u == nil || u.conn == nil {
		return nil
	}
	return u.conn.Close()
}

var errUserUnavailable = errors.New("user client not configured (USER_URL empty)")

type NoopUserClient struct{}

func (NoopUserClient) HandleRegister(context.Context, *userpb.RegisterRequest) (*userpb.RegisterResponse, error) {
	return nil, errUserUnavailable
}
func (NoopUserClient) Close() error { return nil }
