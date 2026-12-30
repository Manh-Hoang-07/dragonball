package user

import (
	"context"
	"time"
)

// Repository là contract data access. Implementation ở postgres/.
// "Consumer defines the interface": service package sở hữu interface,
// postgres package implement nó.
type Repository interface {
	// Register tạo user + stats + position + CreatePayOutbox trong 1 transaction.
	// Trả về user đã lưu (ID do DB sinh).
	Register(ctx context.Context, u *User, stats *GameStats, pos *Position) error

	ExistsByAuthId(ctx context.Context, authID int32) (bool, error)
	FindByAuthIdWithStats(ctx context.Context, authID int32) (*User, error)
	FindByAuthIdWithStatsAndPosition(ctx context.Context, authID int32) (*User, error)
	FindByAuthIdFull(ctx context.Context, authID int32) (*User, error)
	FindByAuthIdWithItems(ctx context.Context, authID int32) (*User, error)

	// Save cập nhật user + stats/position nếu có gắn (mirror TypeORM .save() cascade).
	Save(ctx context.Context, u *User) error

	UpdateAvatar(ctx context.Context, authID int32, avatarURL string) error

	Top10BySucManh(ctx context.Context) ([]TopEntry, error)
	Top10ByVang(ctx context.Context) ([]TopEntry, error)

	// InsertWebItemAndOutbox: insert item + BuyItemOutbox trong 1 transaction.
	// Trả về ID của item mới (dùng làm idempotencyKey MUA_ITEM:<id>).
	InsertWebItemAndOutbox(ctx context.Context, u *User, itemID int32, price int64) (int64, error)
	DeleteWebItemsByIDs(ctx context.Context, ids []int64) error

	GetPositionByUserID(ctx context.Context, userID int32) (*Position, error)
	SavePositionByUserID(ctx context.Context, pos *Position) error

	// CreatePay outbox (cron pollCreatePayOutbox + recoverStuckProcessing).
	ListPendingCreatePay(ctx context.Context, limit int) ([]CreatePayOutbox, error)
	ClaimCreatePay(ctx context.Context, id string) (bool, error)
	MarkCreatePayDoneByID(ctx context.Context, id string) error
	MarkCreatePayDoneByUserID(ctx context.Context, authID int32) error
	MarkCreatePayRetry(ctx context.Context, id string, retries int, nextRetryAt time.Time, lastError string) error
	RecoverStuckCreatePay(ctx context.Context, threshold time.Time) error

	// BuyItem outbox (cron pollBuyItemOutbox + recoverStuckProcessingBuyItem).
	ListPendingBuyItem(ctx context.Context, limit int) ([]BuyItemOutbox, error)
	ClaimBuyItem(ctx context.Context, id int64) (bool, error)
	MarkBuyItemDoneByID(ctx context.Context, id int64) error
	MarkBuyItemDoneByKey(ctx context.Context, idempotencyKey string) error
	MarkBuyItemRetry(ctx context.Context, id int64, retries int, nextRetryAt time.Time, lastError string) error
	RecoverStuckBuyItem(ctx context.Context, threshold time.Time) error
}
