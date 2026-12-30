package user

import (
	"context"
	"errors"
)

// Sentinel errors — handler map sang gRPC codes. Giữ nguyên thông điệp
// tiếng Việt của bản TS ở handler; service không biết gì về gRPC.
var (
	ErrUserNotFound        = errors.New("User không tồn tại")
	ErrInvalidAmount       = errors.New("Số tiền phải lớn hơn 0")
	ErrInsufficientVangWeb = errors.New("Không đủ vàng nạp")
	ErrInsufficientNgocWeb = errors.New("Không đủ ngọc nạp")
	ErrInvalidBalanceType  = errors.New("Loại balance không hợp lệ")
	ErrInvalidRequest      = errors.New("Username hoặc itemId không tìm thấy")
	ErrInsufficientBalance = errors.New("Số dư không đủ để mua đồ")
	ErrPositionNotFound    = errors.New("User position not found")
)

// PayClient là interface gọi pay-service qua gRPC (pb.PayServiceClient).
// Tách interface để handler/service test được và không phụ thuộc trực tiếp vào pb.
type PayClient interface {
	CreatePay(ctx context.Context, userID int32) error
	GetPayBalance(ctx context.Context, userID int32) (int64, error)
	UpdateMoney(ctx context.Context, userID int32, amount int64, idempotencyKey string) error
}

// RedisDel là hàm xóa dirty flag (TS: redis.del(`dirty:${auth_id}`)).
// app.go inject implementation redis (nếu REDIS_URL trống thì no-op).
type RedisDel func(ctx context.Context, key string) error

// Service là contract business logic. Handler depend vào interface này.
type Service interface {
	Register(ctx context.Context, authID int32, gameName string) error
	GetProfile(ctx context.Context, authID int32) (*User, error)
	SaveGame(ctx context.Context, u *User) error
	GetBalance(ctx context.Context, authID int32) (*GameStats, error)
	UseVangNapTuWeb(ctx context.Context, authID int32, amount int64) (*GameStats, error)
	UseNgocNapTuWeb(ctx context.Context, authID int32, amount int64) (*GameStats, error)
	UpdateBalance(ctx context.Context, authID int32, typ string, amount int64) (*GameStats, error)
	AddVangNapTuWeb(ctx context.Context, authID int32, amount int64) (*GameStats, error)
	AddNgocNapTuWeb(ctx context.Context, authID int32, amount int64) (*GameStats, error)
	GetTop10BySucManh(ctx context.Context) ([]TopEntry, error)
	GetTop10ByVang(ctx context.Context) ([]TopEntry, error)
	AddItemWeb(ctx context.Context, authID int32, itemID int32) (string, error)
	GetItemsWeb(ctx context.Context, authID int32) ([]*WebItem, error)
	UseItemWeb(ctx context.Context, authID int32, itemIDs []int32) error
	GetPosition(ctx context.Context, userID int32) (*Position, string, error)
	SavePosition(ctx context.Context, userID int32, x, y int32, mapName string) error
	UpdateAvatar(ctx context.Context, authID int32, avatarURL string) error

	// Outbox fast-path + cron (mirror @OnEvent('pay.create') / handleBuyItemPayment).
	HandlePayCreate(ctx context.Context, userID int32) error
	HandleBuyItemPayment(ctx context.Context, payload BuyItemPayload) error
	PollCreatePayOutbox(ctx context.Context) error
	PollBuyItemOutbox(ctx context.Context) error
	RecoverStuckProcessing(ctx context.Context) error
}
