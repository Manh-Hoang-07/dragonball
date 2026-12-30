package cashier

import (
	"context"

	"github.com/DANG-PH/admin-service-go/internal/errs"
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

// Handler implement pb.CashierServiceServer (gen từ proto/admin.proto).
type Handler struct {
	pb.UnimplementedCashierServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateWithdrawRequest(ctx context.Context, req *pb.CreateWithdrawRequestt) (*pb.WithdrawResponse, error) {
	w, err := h.svc.CreateWithdrawRequest(ctx, req)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.WithdrawResponse{Withdraw: w.ToProto()}, nil
}

func (h *Handler) GetWithdrawsByUser(ctx context.Context, req *pb.GetWithdrawsByUserRequest) (*pb.ListWithdrawResponse, error) {
	ws, err := h.svc.GetWithdrawsByUser(ctx, req.UserId)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.ListWithdrawResponse{Withdraws: toWithdrawProtos(ws)}, nil
}

func (h *Handler) GetAllWithdrawRequests(ctx context.Context, _ *pb.Empty) (*pb.ListWithdrawResponse, error) {
	ws, err := h.svc.GetAllWithdrawRequests(ctx)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.ListWithdrawResponse{Withdraws: toWithdrawProtos(ws)}, nil
}

func (h *Handler) ApproveWithdraw(ctx context.Context, req *pb.UpdateWithdrawStatusRequest) (*pb.WithdrawResponse, error) {
	w, err := h.svc.ApproveWithdraw(ctx, req)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.WithdrawResponse{Withdraw: w.ToProto()}, nil
}

func (h *Handler) RejectWithdraw(ctx context.Context, req *pb.UpdateWithdrawStatusRequest) (*pb.WithdrawResponse, error) {
	w, err := h.svc.RejectWithdraw(ctx, req)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.WithdrawResponse{Withdraw: w.ToProto()}, nil
}
