package partner

import (
	"context"

	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

// Service là contract của business logic layer (mirror partner.service.ts).
// Handler depend vào interface này, không depend trực tiếp vào implementation.
type Service interface {
	CreateAccountSell(ctx context.Context, req *pb.CreateAccountSellRequest) error
	ConfirmAccountSell(ctx context.Context, token string) error
	UpdateAccountSell(ctx context.Context, req *pb.UpdateAccountSellRequest) (*Account, error)
	DeleteAccountSell(ctx context.Context, id int32) (*Account, error)
	GetAllActiveAccounts(ctx context.Context, req *pb.ListAccountSellRequest) ([]*Account, *pb.PaginationResponse, error)
	GetAccountsByPartner(ctx context.Context, req *pb.GetAccountsByPartnerRequest) ([]*Account, *pb.PaginationResponse, error)
	GetAccountByID(ctx context.Context, id int32) (*Account, error)
	// BuyAccount mirror admin.controller.ts: route BuyAccount → buyAccountSaga.
	BuyAccount(ctx context.Context, req *pb.BuyAccountRequest) (string, error)
	GetAllAccountByBuyer(ctx context.Context, buyerID int32) ([]*Account, error)

	// Outbox processor (Cron EVERY_5_SECONDS pollOutbox + recoverStuckProcessing
	// */30s trong TS) — app.go chạy goroutine gọi PollOutbox / RecoverStuck.
	PollOutbox(ctx context.Context) error
	RecoverStuck(ctx context.Context) error
	ProcessOutboxEvent(ctx context.Context, eventID string) error
}
