package finance

import (
	"context"

	pb "github.com/DANG-PH/pay-service-go/internal/protocol/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Handler implement pb.FinanceServiceServer (4 RPC, khớp finanace.controller.ts).
type Handler struct {
	pb.UnimplementedFinanceServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) CreateFinanceRecord(ctx context.Context, req *pb.CreateFinanceRequest) (*pb.FinanceResponse, error) {
	f, err := h.svc.CreateFinanceRecord(ctx, req.UserId, req.Type, int64(req.Amount))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.FinanceResponse{Finance: f.ToProto()}, nil
}

func (h *Handler) GetFinanceByUser(ctx context.Context, req *pb.GetFinanceByUserRequest) (*pb.ListFinanceResponse, error) {
	rows, err := h.svc.GetFinanceByUser(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &pb.ListFinanceResponse{Finances: make([]*pb.Finance, 0, len(rows))}
	for i := range rows {
		resp.Finances = append(resp.Finances, rows[i].ToProto())
	}
	return resp, nil
}

func (h *Handler) GetAllFinance(ctx context.Context, _ *pb.Empty) (*pb.ListFinanceResponse, error) {
	rows, err := h.svc.GetAllFinance(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &pb.ListFinanceResponse{Finances: make([]*pb.Finance, 0, len(rows))}
	for i := range rows {
		resp.Finances = append(resp.Finances, rows[i].ToProto())
	}
	return resp, nil
}

func (h *Handler) GetFinanceSummary(ctx context.Context, _ *pb.Empty) (*pb.FinanceSummaryResponse, error) {
	nap, rut, balance, err := h.svc.GetFinanceSummary(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.FinanceSummaryResponse{TotalNap: nap, TotalRut: rut, Balance: balance}, nil
}
