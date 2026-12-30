package pay

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Repository là contract cho data access. Implementation cụ thể ở postgres/.
// Service consume repo nên service package sở hữu interface.
//
// UpdateMoneyTransaction thực hiện NGUYÊN VĂN thứ tự của pay.service.ts
// (transaction READ COMMITTED): claim key -> lock idempotency row ->
// trả cached response nếu đã xử lý -> lock ví -> validate -> cập nhật ví ->
// cache response vào idempotency row. Không được reorder.
type Repository interface {
	FindByUserID(ctx context.Context, userID int32) (*Pay, error)
	Create(ctx context.Context, p *Pay) error
	// Save mirror TypeORM .save(): cập nhật theo id.
	Save(ctx context.Context, p *Pay) error

	// UpdateMoneyTransaction chạy callback bên trong một transaction,
	// truyền *gorm.DB của transaction để claim/lock/ghi trong cùng tx.
	// Callback tự quyết định lỗi; lỗi -> rollback, nil -> commit.
	// READ COMMITTED khớp TS manager.transaction('READ COMMITTED', ...).
	UpdateMoneyTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error

	// ClaimIdempotencyKey mirror STEP 1 TS: insert row mới với response null,
	// expires_at = now+24h. Trả ErrDuplicateKey nếu key đã tồn tại
	// (duplicate key => bỏ qua ở service, không throw).
	ClaimIdempotencyKey(ctx context.Context, tx *gorm.DB, key string, expiresAt time.Time) error
	// LockIdempotencyKey mirror STEP 2 TS: SELECT ... FOR UPDATE (pessimistic_write).
	LockIdempotencyKey(ctx context.Context, tx *gorm.DB, key string) (*IdempotencyKey, error)
	// LockPayByUserID mirror STEP 4 TS: SELECT ... FOR UPDATE trên pay theo userId.
	LockPayByUserID(ctx context.Context, tx *gorm.DB, userID int32) (*Pay, error)
	// SavePayInTx mirror STEP 6 TS: manager.save(Pay, pay).
	SavePayInTx(ctx context.Context, tx *gorm.DB, p *Pay) error
	// SaveIdempotencyKeyInTx mirror STEP 8 TS: manager.save(IdempotencyKey, idem)
	// với response đã cache.
	SaveIdempotencyKeyInTx(ctx context.Context, tx *gorm.DB, k *IdempotencyKey) error
}
