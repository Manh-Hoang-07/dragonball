package auth

import (
	"context"
	"errors"
	"strconv"

	paypb "github.com/DANG-PH/auth-service-go/internal/protocol/pb/pay"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// PayClient khớp PayService TS (pay.service.ts): getPayByUserId / updateMoney.
// TS còn có createPay / updateStatus / getQr nhưng auth không gọi ở đâu.
type PayClient interface {
	GetPay(ctx context.Context, userID int32) (*paypb.PayResponse, error)
	UpdateMoney(ctx context.Context, userID int32, amount int64, idempotencyKey string) (*paypb.PayResponse, error)
	Close() error
}

type payClientImpl struct {
	client paypb.PayServiceClient
	conn   *grpc.ClientConn
}

func NewPayClient(addr string) (*payClientImpl, error) {
	if addr == "" {
		return nil, nil // PAY_URL trống: changeRolePartner sẽ trả lỗi rõ ràng, không crash app.
	}
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &payClientImpl{client: paypb.NewPayServiceClient(conn), conn: conn}, nil
}

func (p *payClientImpl) GetPay(ctx context.Context, userID int32) (*paypb.PayResponse, error) {
	if p == nil || p.client == nil {
		return nil, errPayUnavailable
	}
	return p.client.GetPayByUserId(ctx, &paypb.GetPayByUserIdRequest{UserId: userID})
}

func (p *payClientImpl) UpdateMoney(ctx context.Context, userID int32, amount int64, idempotencyKey string) (*paypb.PayResponse, error) {
	if p == nil || p.client == nil {
		return nil, errPayUnavailable
	}
	return p.client.UpdateMoney(ctx, &paypb.UpdateMoneyRequest{UserId: userID, Amount: amount, IdempotencyKey: idempotencyKey})
}

func (p *payClientImpl) Close() error {
	if p == nil || p.conn == nil {
		return nil
	}
	return p.conn.Close()
}

// ParsePayTien khớp TS: Number(payResp.pay?.tien) || 0.
func ParsePayTien(resp *paypb.PayResponse) int64 {
	if resp == nil || resp.Pay == nil {
		return 0
	}
	f, err := strconv.ParseFloat(resp.Pay.Tien, 64)
	if err != nil {
		return 0
	}
	return int64(f)
}

var errPayUnavailable = errors.New("pay client not configured (PAY_URL empty)")

type NoopPayClient struct{}

func (NoopPayClient) GetPay(context.Context, int32) (*paypb.PayResponse, error) {
	return nil, errPayUnavailable
}
func (NoopPayClient) UpdateMoney(context.Context, int32, int64, string) (*paypb.PayResponse, error) {
	return nil, errPayUnavailable
}
func (NoopPayClient) Close() error { return nil }
