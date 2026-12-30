package finance

import (
	"context"
	"time"
)

// service là implementation của Service interface.
type service struct{ repo Repository }

func NewService(repo Repository) Service { return &service{repo: repo} }

// CreateFinanceRecord mirror finance.service.ts: tạo record với
// create_at = now, trả về bản đã lưu.
func (s *service) CreateFinanceRecord(ctx context.Context, userID int32, typ string, amount float64) (*Finance, error) {
	f := &Finance{UserID: userID, Type: typ, Amount: amount, CreateAt: time.Now()}
	if err := s.repo.Create(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *service) GetFinanceByUser(ctx context.Context, userID int32) ([]Finance, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *service) GetAllFinance(ctx context.Context) ([]Finance, error) {
	return s.repo.ListAll(ctx)
}

// GetFinanceSummary mirror finance.service.ts: tổng NAP, tổng RUT,
// balance = total_nap - total_rut (quét tất cả record như TS).
func (s *service) GetFinanceSummary(ctx context.Context) (float64, float64, float64, error) {
	finances, err := s.repo.ListAll(ctx)
	if err != nil {
		return 0, 0, 0, err
	}
	var totalNap, totalRut float64
	for _, f := range finances {
		switch f.Type {
		case "NAP":
			totalNap += f.Amount
		case "RUT":
			totalRut += f.Amount
		}
	}
	return totalNap, totalRut, totalNap - totalRut, nil
}
