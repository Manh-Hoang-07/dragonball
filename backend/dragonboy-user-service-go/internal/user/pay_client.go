package user

import (
	"context"

	paypb "github.com/DANG-PH/user-service-go/internal/protocol/pb/pay"

	"github.com/DANG-PH/user-service-go/internal/grpcinternal"
	"google.golang.org/grpc"
)

// PayClientImpl gá»i pay-service qua gRPC (paypb.NewPayServiceClient).
// Mirror PayService TS: getPayByUserId / updateMoney / createPay.
// TS cÃ²n cÃ³ updateStatus + getQr (createPayOrder) â€” user-service khÃ´ng gá»i
// chÃºng á»Ÿ Ä‘Ã¢u (grep xÃ¡c nháº­n), nÃªn Go khÃ´ng wire.
type PayClientImpl struct {
	client paypb.PayServiceClient
}

func NewPayClient(addr, internalToken string) (PayClient, error) {
	if addr == "" {
		return nil, nil // PAY_URL trá»‘ng: fast-path/cron sáº½ log lá»—i, khÃ´ng crash app.
	}
	conn, err := grpc.NewClient(addr, grpcinternal.DialOptions(internalToken)...)
	if err != nil {
		return nil, err
	}
	return &PayClientImpl{client: paypb.NewPayServiceClient(conn)}, nil
}

func (p *PayClientImpl) CreatePay(ctx context.Context, userID int32) error {
	if p == nil || p.client == nil {
		return errPayUnavailable
	}
	_, err := p.client.CreatePay(ctx, &paypb.CreatePayRequest{UserId: userID})
	return err
}

func (p *PayClientImpl) UpdateMoney(ctx context.Context, userID int32, amount int64, idempotencyKey string) error {
	if p == nil || p.client == nil {
		return errPayUnavailable
	}
	_, err := p.client.UpdateMoney(ctx, &paypb.UpdateMoneyRequest{UserId: userID, Amount: amount, IdempotencyKey: idempotencyKey})
	return err
}

// GetPayBalance: TS láº¥y pay.tien (string) rá»“i Number(payResp.pay?.tien) || 0.
func (p *PayClientImpl) GetPayBalance(ctx context.Context, userID int32) (int64, error) {
	if p == nil || p.client == nil {
		return 0, errPayUnavailable
	}
	resp, err := p.client.GetPayByUserId(ctx, &paypb.GetPayByUserIdRequest{UserId: userID})
	if err != nil {
		return 0, err
	}
	if resp == nil || resp.Pay == nil {
		return 0, nil
	}
	// TS: Number(payResp.pay?.tien) || 0 — chấp nhận cả "10000" và "10000.5".
	return resp.Pay.Balance, nil
}

var errPayUnavailable = &payUnavailableError{}

type payUnavailableError struct{}

func (e *payUnavailableError) Error() string { return "pay client not configured (PAY_URL empty)" }
