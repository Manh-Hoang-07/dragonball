// Package pay port src/service-ngoai/pay/pay.service.ts: gRPC client tới
// pay-service (PAY_URL) — PayService + FinanceService, cùng RPC, giữ nguyên
// error translation (xem internal/errs).
package pay

import (
	"context"
	"errors"

	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"

	"github.com/DANG-PH/admin-service-go/internal/grpcinternal"
	"google.golang.org/grpc"
)

// Client là contract dùng trong domain (consumer defines interface).
type Client interface {
	GetPay(ctx context.Context, req *pb.GetPayByUserIdRequest) (*pb.PayResponse, error)
	UpdateMoney(ctx context.Context, req *pb.UpdateMoneyRequest) (*pb.PayResponse, error)
	CreatePay(ctx context.Context, req *pb.CreatePayRequest) (*pb.PayResponse, error)
	UpdateStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.PayResponse, error)
	GetQr(ctx context.Context, req *pb.CreatePayOrderRequest) (*pb.QrResponse, error)
	HandleCreateFinanceRecord(ctx context.Context, req *pb.CreateFinanceRequest) (*pb.FinanceResponse, error)
	HandleGetFinanceByUser(ctx context.Context, req *pb.GetFinanceByUserRequest) (*pb.ListFinanceResponse, error)
	HandleGetAllFinance(ctx context.Context, req *pb.Empty) (*pb.ListFinanceResponse, error)
	HandleGetFinanceSummary(ctx context.Context, req *pb.Empty) (*pb.FinanceSummaryResponse, error)
	Close() error
}

type client struct {
	pay     pb.PayServiceClient
	finance pb.FinanceServiceClient
	conn    *grpc.ClientConn
}

// New dial PAY_URL (insecure — khớp NestJS Transport.GRPC mặc định trong TS).
func New(addr, internalToken string) (Client, error) {
	if addr == "" {
		return nil, errors.New("PAY_URL is required")
	}
	conn, err := grpc.NewClient(addr, grpcinternal.DialOptions(internalToken)...)
	if err != nil {
		return nil, err
	}
	return &client{
		pay:     pb.NewPayServiceClient(conn),
		finance: pb.NewFinanceServiceClient(conn),
		conn:    conn,
	}, nil
}

func (c *client) Close() error { return c.conn.Close() }

func (c *client) GetPay(ctx context.Context, req *pb.GetPayByUserIdRequest) (*pb.PayResponse, error) {
	return c.pay.GetPayByUserId(ctx, req)
}
func (c *client) UpdateMoney(ctx context.Context, req *pb.UpdateMoneyRequest) (*pb.PayResponse, error) {
	return c.pay.UpdateMoney(ctx, req)
}
func (c *client) CreatePay(ctx context.Context, req *pb.CreatePayRequest) (*pb.PayResponse, error) {
	return c.pay.CreatePay(ctx, req)
}
func (c *client) UpdateStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.PayResponse, error) {
	return c.pay.UpdateStatus(ctx, req)
}
func (c *client) GetQr(ctx context.Context, req *pb.CreatePayOrderRequest) (*pb.QrResponse, error) {
	return c.pay.CreatePayOrder(ctx, req)
}
func (c *client) HandleCreateFinanceRecord(ctx context.Context, req *pb.CreateFinanceRequest) (*pb.FinanceResponse, error) {
	return c.finance.CreateFinanceRecord(ctx, req)
}
func (c *client) HandleGetFinanceByUser(ctx context.Context, req *pb.GetFinanceByUserRequest) (*pb.ListFinanceResponse, error) {
	return c.finance.GetFinanceByUser(ctx, req)
}
func (c *client) HandleGetAllFinance(ctx context.Context, req *pb.Empty) (*pb.ListFinanceResponse, error) {
	return c.finance.GetAllFinance(ctx, req)
}
func (c *client) HandleGetFinanceSummary(ctx context.Context, req *pb.Empty) (*pb.FinanceSummaryResponse, error) {
	return c.finance.GetFinanceSummary(ctx, req)
}
