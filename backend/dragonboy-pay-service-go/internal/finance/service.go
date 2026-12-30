package finance

import (
	"context"
	"errors"
)

// Sentinel errors để handler map sang mã gRPC.
var ErrInternal = errors.New("internal")

type InternalError struct{ Msg string }

func (e *InternalError) Error() string   { return e.Msg }
func (e *InternalError) Is(t error) bool { return t == ErrInternal }

// Service là contract của business logic layer (FinanceService).
type Service interface {
	CreateFinanceRecord(ctx context.Context, userID int32, typ string, amount float64) (*Finance, error)
	GetFinanceByUser(ctx context.Context, userID int32) ([]Finance, error)
	GetAllFinance(ctx context.Context) ([]Finance, error)
	GetFinanceSummary(ctx context.Context) (totalNap, totalRut, balance float64, err error)
}
