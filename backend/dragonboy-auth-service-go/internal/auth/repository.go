package auth

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// ErrDuplicate — unique constraint (username / idempotency key claim).
var ErrDuplicate = errors.New("duplicate")

// Repository — data access cho auth, idempotency_keys, register_outboxes.
// GORM chỉ xuất hiện trong postgres/repository.go. Mỗi method nhận *gorm.DB
// (root hoặc transaction) để service quản lý transaction theo đúng thứ tự TS:
// claim key -> lock row -> xử lý -> cache response (idempotency), và
// auth + outbox trong 1 transaction (register saga).
type Repository interface {
	DB() *gorm.DB
	Begin() *gorm.DB
	Commit(tx *gorm.DB) error
	Rollback(tx *gorm.DB) error

	// --- auth ---
	FindByID(ctx context.Context, db *gorm.DB, id int64) (*User, error)
	FindByUsername(ctx context.Context, db *gorm.DB, username string) (*User, error)
	// FindByUsernameForUpdate — lock row trong transaction (changeEmail TS: pessimistic_write).
	FindByUsernameForUpdate(ctx context.Context, db *gorm.DB, username string) (*User, error)
	ExistsByUsername(ctx context.Context, db *gorm.DB, username string) (bool, error)
	Save(ctx context.Context, db *gorm.DB, u *User) error
	DeleteByID(ctx context.Context, db *gorm.DB, id int64) error
	FindEmails(ctx context.Context, db *gorm.DB, role string) ([]string, error) // role "" = tất cả
	FindRealnameAvatar(ctx context.Context, db *gorm.DB, ids []int64) ([]RealnameAvatarInfo, error)
	FindAllUser(ctx context.Context, db *gorm.DB) ([]UserSummary, error)

	// --- idempotency ---
	// ClaimKey insert key; duplicate không phải lỗi (TS: catch bỏ qua, rồi lock row).
	ClaimKey(ctx context.Context, db *gorm.DB, key string) error
	// FindKeyForUpdate lock row (pessimistic_write) trong transaction.
	FindKeyForUpdate(ctx context.Context, db *gorm.DB, key string) (*IdempotencyKey, error)
	SaveKey(ctx context.Context, db *gorm.DB, k *IdempotencyKey) error

	// --- outbox ---
	CreateOutbox(ctx context.Context, db *gorm.DB, e *OutboxEvent) error
	// MarkOutboxDoneByAuthID — TS fast path: update({ payload: { authId } }, { status: 'DONE' }).
	MarkOutboxDoneByAuthID(ctx context.Context, db *gorm.DB, authID int64) error
	UpdateOutbox(ctx context.Context, db *gorm.DB, e *OutboxEvent) error
	// ClaimNextOutbox — optimistic lock giống TS: PENDING + nextRetryAt <= now, take max,
	// update status PROCESSING where id + status PENDING; affected == 0 -> bỏ qua.
	ClaimNextOutbox(ctx context.Context, db *gorm.DB, max int) (*OutboxEvent, bool, error)
	RecoverStuckProcessing(ctx context.Context, db *gorm.DB, stuckBefore time.Time) error
}
