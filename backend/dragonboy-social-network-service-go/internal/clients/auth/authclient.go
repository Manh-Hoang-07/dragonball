// Package authclient là client gRPC tới auth service (AUTH_URL), thay thế
// src/auth/auth.service.ts + src/auth/auth.module.ts của bản NestJS.
//
// Bản TS dùng ClientsModule Transport.GRPC với proto/auth.proto và chỉ gọi
// một RPC: GetRealnameAvatar. Go dùng grpc.Dial (insecure, giống NestJS
// không cấu hình TLS) rồi gọi pb.NewAuthServiceClient. Chưa có grpcCall-style
// error translation trong TS (handleGetRealnameAvatar chỉ forward firstValueFrom),
// nên client này không dịch mã lỗi — lỗi gRPC được trả nguyên về caller,
// và service sẽ truyền tiếp lên handler -> Internal.
package auth

import (
	"context"

	"github.com/DANG-PH/social-network-service-go/internal/protocol/pb"
	"github.com/DANG-PH/social-network-service-go/internal/socialnetwork"

	"github.com/DANG-PH/social-network-service-go/internal/grpcinternal"
	"google.golang.org/grpc"
)

// Client bọc pb.AuthServiceClient.
type Client struct {
	client pb.AuthServiceClient
	conn   *grpc.ClientConn
}

// NewClient kết nối tới authAddr (env AUTH_URL, vd "localhost:50051").
// grpc.Dial lazy-connect: lỗi kết nối thật chỉ lộ khi gọi RPC đầu tiên,
// khớp hành vi ClientsModule của NestJS.
func New(addr, internalToken string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpcinternal.DialOptions(internalToken)...)
	if err != nil {
		return nil, err
	}
	return &Client{client: pb.NewAuthServiceClient(conn), conn: conn}, nil
}

// Close đóng kết nối gRPC.
func (c *Client) Close() error { return c.conn.Close() }

// GetRealnameAvatar mirror AuthService.handleGetRealnameAvatar:
// gọi GetRealnameAvatar({userIds}) và map sang domain model.
func (c *Client) GetRealnameAvatar(ctx context.Context, userIDs []int32) ([]socialnetwork.RealnameAvatar, error) {
	resp, err := c.client.GetRealnameAvatar(ctx, &pb.GetRealnameAvatarRequest{UserIds: userIDs})
	if err != nil {
		return nil, err
	}
	out := make([]socialnetwork.RealnameAvatar, 0, len(resp.RealnameAvatarInfo))
	for _, info := range resp.RealnameAvatarInfo {
		out = append(out, socialnetwork.RealnameAvatar{
			UserID:    info.UserId,
			Realname:  info.Realname,
			AvatarURL: info.AvatarUrl,
		})
	}
	return out, nil
}
