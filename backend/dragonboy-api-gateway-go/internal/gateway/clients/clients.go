// Package clients — gRPC client tới 8 downstream service.
//
// URL env khớp module TS: AUTH_URL, USER_URL, ITEM_URL, DETU_URL, PAY_URL,
// ADMIN_URL, SOCIAL_URL, GAME_DATA_URL. Client lazy: URL trống → client nil,
// handler trả 503 khi gọi (thay vì crash ở khởi động như NestJS module
// init fail). grpc.NewClient không block (NonBlocking), nên khởi động
// không phụ thuộc downstream đang lên hay chưa.
package clients

import (
	"fmt"
	"log/slog"

	adminpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/admin"
	authpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/auth"
	detupb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/detu"
	gamedatapb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/gamedata"
	itempb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/item"
	paypb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/pay"
	socialpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/socialnetwork"
	userpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/user"

	"github.com/DANG-PH/api-gateway-go/internal/grpcinternal"

	"google.golang.org/grpc"
)

type Clients struct {
	Auth     authpb.AuthServiceClient
	User     userpb.UserServiceClient
	Item     itempb.ItemServiceClient
	DeTu     detupb.DeTuServiceClient
	Pay      paypb.PayServiceClient
	Finance  paypb.FinanceServiceClient
	Editor   adminpb.EditorServiceClient
	Cashier  adminpb.CashierServiceClient
	Partner  adminpb.PartnerServiceClient
	Social   socialpb.SocialNetworkServiceClient
	GameData gamedatapb.GameDataServiceClient

	CacheNamespace string
	conns          []*grpc.ClientConn
}

func New(log *slog.Logger, urls map[string]string, namespace, internalToken string) *Clients {
	c := &Clients{CacheNamespace: namespace}
	dial := func(name, url string) *grpc.ClientConn {
		if url == "" {
			log.Warn("downstream url empty, client disabled", "service", name)
			return nil
		}
		conn, err := grpc.NewClient(url, grpcinternal.DialOptions(internalToken)...)
		if err != nil {
			log.Warn("dial downstream failed", "service", name, "err", err)
			return nil
		}
		c.conns = append(c.conns, conn)
		return conn
	}

	if conn := dial("auth", urls["auth"]); conn != nil {
		c.Auth = authpb.NewAuthServiceClient(conn)
	}
	if conn := dial("user", urls["user"]); conn != nil {
		c.User = userpb.NewUserServiceClient(conn)
	}
	if conn := dial("item", urls["item"]); conn != nil {
		c.Item = itempb.NewItemServiceClient(conn)
	}
	if conn := dial("detu", urls["detu"]); conn != nil {
		c.DeTu = detupb.NewDeTuServiceClient(conn)
	}
	if conn := dial("pay", urls["pay"]); conn != nil {
		c.Pay = paypb.NewPayServiceClient(conn)
		c.Finance = paypb.NewFinanceServiceClient(conn)
	}
	if conn := dial("admin", urls["admin"]); conn != nil {
		c.Editor = adminpb.NewEditorServiceClient(conn)
		c.Cashier = adminpb.NewCashierServiceClient(conn)
		c.Partner = adminpb.NewPartnerServiceClient(conn)
	}
	if conn := dial("social-network", urls["social"]); conn != nil {
		c.Social = socialpb.NewSocialNetworkServiceClient(conn)
	}
	if conn := dial("game-data", urls["game-data"]); conn != nil {
		c.GameData = gamedatapb.NewGameDataServiceClient(conn)
	}
	return c
}

func (c *Clients) Close() error {
	var firstErr error
	for _, conn := range c.conns {
		if err := conn.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("close grpc conn: %w", err)
		}
	}
	return firstErr
}
