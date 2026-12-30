package cashier

import (
	"context"

	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

// Service là contract của business logic layer (mirror cashier.service.ts).
type Service interface {
	CreateWithdrawRequest(ctx context.Context, req *pb.CreateWithdrawRequestt) (*Withdraw, error)
	GetWithdrawsByUser(ctx context.Context, userID int32) ([]*Withdraw, error)
	GetAllWithdrawRequests(ctx context.Context) ([]*Withdraw, error)
	ApproveWithdraw(ctx context.Context, req *pb.UpdateWithdrawStatusRequest) (*Withdraw, error)
	RejectWithdraw(ctx context.Context, req *pb.UpdateWithdrawStatusRequest) (*Withdraw, error)
}
