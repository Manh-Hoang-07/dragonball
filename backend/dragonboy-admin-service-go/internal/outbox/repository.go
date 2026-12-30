package outbox

import (
	"context"
	"time"
)

// Repository là contract cho data access. Implementation cụ thể ở postgres/.
// Outbox insert trong saga không qua interface này: partner.postgres
// BeginBuyAccountSaga ghi outbox row trong cùng GORM transaction với việc
// lock row + mark PENDING (khớp manager.transaction trong TS buyAccountSaga).
// Giữ nguyên thứ tự truy vấn của TS (pollOutbox / processOutboxEvent /
// handleSagaFailure / recoverStuckProcessing).
type Repository interface {
	FindByID(ctx context.Context, id string) (*Event, error)
	// PollPending mirror pollOutbox: status='PENDING' AND nextRetryAt <= now,
	// order createdAt ASC, take 20.
	PollPending(ctx context.Context, now time.Time, limit int) ([]*Event, error)
	// Claim mirror optimistic update {id, status:'PENDING'} → 'PROCESSING';
	// trả affected, error. affected==0 → skip (cron khác đã lấy).
	Claim(ctx context.Context, id string) (bool, error)
	// UpdateFields mirror repository.update(id, {...}) của TS.
	UpdateFields(ctx context.Context, id string, status Status, retries *int, nextRetryAt *time.Time, lastError *string) error
	// RecoverStuck mirror recoverStuckProcessing: PROCESSING + updatedAt <= threshold → PENDING.
	RecoverStuck(ctx context.Context, threshold time.Time) error
}
