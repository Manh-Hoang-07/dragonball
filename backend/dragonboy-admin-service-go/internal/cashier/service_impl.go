package cashier

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/DANG-PH/admin-service-go/internal/alerts"
	"github.com/DANG-PH/admin-service-go/internal/clients/pay"
	"github.com/DANG-PH/admin-service-go/internal/errs"
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
	"github.com/DANG-PH/admin-service-go/internal/redis"
)

type service struct {
	repo  Repository
	pay   pay.Client
	cache redis.Store // cache-manager (REDIS_URL) — key rut_tien:<userId>:<id>
	tg    *alerts.Telegram
}

func NewService(repo Repository, payClient pay.Client, cache redis.Store, tg *alerts.Telegram) Service {
	return &service{repo: repo, pay: payClient, cache: cache, tg: tg}
}

func parseTien(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// CreateWithdrawRequest mirror TS: check ví → locked/số dư → tạo PENDING →
// cache amount → updateMoney trừ tiền. Giữ nguyên thứ tự và idempotency key.
func (s *service) CreateWithdrawRequest(ctx context.Context, req *pb.CreateWithdrawRequestt) (*Withdraw, error) {
	payResp, err := s.pay.GetPay(ctx, &pb.GetPayByUserIdRequest{UserId: req.UserId})
	if err != nil {
		return nil, err
	}
	if payResp.GetPay() == nil {
		return nil, errs.NotFound("Không tìm thấy ví, vui lòng liên hệ admin để xử lí")
	}
	if len(payResp.GetPay().GetStatus()) > 0 && lower(payResp.GetPay().GetStatus()) == "locked" {
		return nil, errs.InvalidArgument("Tài khoản đã bị khóa, không thể rút tiền")
	}
	userBalance := parseTien(payResp.GetPay().GetTien())
	if req.Amount > userBalance {
		return nil, errs.FailedPrecondition("Số dư không đủ để rút")
	}

	w := &Withdraw{
		UserID: req.UserId, Amount: req.Amount,
		BankName: req.BankName, BankNumber: req.BankNumber, BankOwner: req.BankOwner,
		Status: "PENDING", RequestAt: time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, w); err != nil {
		return nil, err
	}

	key := fmt.Sprintf("rut_tien:%d:%d", req.UserId, w.ID)
	// TS: cacheManager.set(key, amount) — cache-manager ttl 0 (không hết hạn).
	// Redis SET không TTL, giữ đúng semantics.
	_, _ = s.cache.Set(ctx, key, strconv.FormatFloat(req.Amount, 'f', -1, 64), 0, false)

	if _, err := s.pay.UpdateMoney(ctx, &pb.UpdateMoneyRequest{
		UserId: req.UserId, Amount: int64(-req.Amount),
		IdempotencyKey: "RUT_TIEN: " + strconv.FormatInt(int64(w.ID), 10),
	}); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *service) GetWithdrawsByUser(ctx context.Context, userID int32) ([]*Withdraw, error) {
	return s.repo.FindByUser(ctx, userID)
}

func (s *service) GetAllWithdrawRequests(ctx context.Context) ([]*Withdraw, error) {
	return s.repo.FindAll(ctx)
}

func (s *service) ApproveWithdraw(ctx context.Context, req *pb.UpdateWithdrawStatusRequest) (*Withdraw, error) {
	w, err := s.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, errs.NotFound("Không tìm thấy yêu cầu rút")
	}
	w.Status = "SUCCESS"
	w.FinanceID = req.FinanceId
	now := time.Now().UTC()
	w.SuccessAt = &now
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, err
	}

	key := fmt.Sprintf("rut_tien:%d:%d", w.UserID, w.ID)
	_ = s.cache.Del(ctx, key)

	if _, err := s.pay.HandleCreateFinanceRecord(ctx, &pb.CreateFinanceRequest{
		Amount: w.Amount, Type: "RUT", UserId: w.UserID,
	}); err != nil {
		return nil, err
	}

	// winstonLogger.log({nhiemVu: 'thongBaoRutTien', ...}) → TelegramTransport.
	s.tg.WithdrawNotice(w.UserID, w.Amount, w.FinanceID)

	return w, nil
}

func (s *service) RejectWithdraw(ctx context.Context, req *pb.UpdateWithdrawStatusRequest) (*Withdraw, error) {
	w, err := s.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, errs.NotFound("Không tìm thấy yêu cầu rút")
	}
	w.Status = "ERROR"
	w.FinanceID = req.FinanceId
	now := time.Now().UTC()
	w.SuccessAt = &now
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, err
	}

	// TS gọi getPay trước (kết quả không dùng) — giữ để không đổi hành vi downstream.
	if _, err := s.pay.GetPay(ctx, &pb.GetPayByUserIdRequest{UserId: w.UserID}); err != nil {
		return nil, err
	}
	key := fmt.Sprintf("rut_tien:%d:%d", w.UserID, w.ID)
	amountBack := 0.0
	if raw, err := s.cache.Get(ctx, key); err == nil {
		amountBack, _ = strconv.ParseFloat(raw, 64)
	} else if !errors.Is(err, redis.ErrNil) {
		return nil, err
	}
	if _, err := s.pay.UpdateMoney(ctx, &pb.UpdateMoneyRequest{
		UserId: w.UserID, Amount: int64(amountBack),
		IdempotencyKey: "HUY_RUT_TIEN: " + strconv.FormatInt(int64(w.ID), 10),
	}); err != nil {
		return nil, err
	}
	return w, nil
}

func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}
