package pay

import (
	"context"
	"errors"
	"fmt"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrAlreadyExists       = errors.New("already exists")
	ErrInvalidArgument    = errors.New("invalid argument")
	ErrPermissionDenied   = errors.New("permission denied")
	ErrFailedPrecondition = errors.New("failed precondition")
	ErrInternal           = errors.New("internal")
)

// Typed errors giữ thông điệp tiếng Việt của bản TS; handler map sang
// đúng mã gRPC qua Is(). Mirror từng throw RpcException trong pay.service.ts.
type NotFoundError struct{ Msg string }

func (e *NotFoundError) Error() string   { return e.Msg }
func (e *NotFoundError) Is(t error) bool { return t == ErrNotFound }

type AlreadyExistsError struct{ Msg string }

func (e *AlreadyExistsError) Error() string   { return e.Msg }
func (e *AlreadyExistsError) Is(t error) bool { return t == ErrAlreadyExists }

type InvalidArgumentError struct{ Msg string }

func (e *InvalidArgumentError) Error() string   { return e.Msg }
func (e *InvalidArgumentError) Is(t error) bool { return t == ErrInvalidArgument }

type PermissionDeniedError struct{ Msg string }

func (e *PermissionDeniedError) Error() string   { return e.Msg }
func (e *PermissionDeniedError) Is(t error) bool { return t == ErrPermissionDenied }

type FailedPreconditionError struct{ Msg string }

func (e *FailedPreconditionError) Error() string   { return e.Msg }
func (e *FailedPreconditionError) Is(t error) bool { return t == ErrFailedPrecondition }

type InternalError struct{ Msg string }

func (e *InternalError) Error() string   { return e.Msg }
func (e *InternalError) Is(t error) bool { return t == ErrInternal }

// ErrDuplicateKey được postgres repo trả về khi insert idempotency key
// đụng PK; service bỏ qua (TS: catch duplicate key => bỏ qua).
var ErrDuplicateKey = errors.New("duplicate idempotency key")

// PayResult là kết quả domain của các RPC trả PayResponse (TS: {pay, message}).
type PayResult struct {
	Pay     *Pay
	Message string
}

// FinanceRecorder là abstraction tới finance service để handleCassoTransaction
// gọi createFinanceRecord({userId, type:"NAP", amount}) như TS, mà không
// tạo vòng phụ thuộc pay <-> finance. app.go gắn implementation finance.
type FinanceRecorder interface {
	RecordNap(ctx context.Context, userID int32, amount int64) error
}

// Service là contract của business logic layer.
type Service interface {
	GetPayByUserID(ctx context.Context, userID int32) (*PayResult, error)
	UpdateMoney(ctx context.Context, userID int32, amount int64, idempotencyKey string) (*PayResult, error)
	UpdateStatus(ctx context.Context, userID int32, status string) (*PayResult, error)
	CreatePay(ctx context.Context, userID int32) (*PayResult, error)
	CreatePayOrder(ctx context.Context, userID int32, amount int64, username string) (qr string, err error)
	// HandleCassoTransaction mirror pay.service.ts#handleCassoTransaction:
	// parse description "HDG STUDIO <userId> <username> <amount>" -> updateMoney
	// (idempotencyKey = transaction id) -> finance NAP. Lỗi nội bộ -> INTERNAL.
	HandleCassoTransaction(ctx context.Context, body map[string]any) error
}

// formatErr giúp giữ nguyên thông điệp TS khi cần (dùng nội bộ).
func formatErr(code error, msg string) error {
	return fmt.Errorf("%w: %s", code, msg)
}
