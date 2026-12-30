// Package postgres implement outbox.Repository bằng GORM + PostgreSQL.
// Schema khớp dump pg_2026-09-17: bảng public.outbox_events (id uuid
// default gen_random_uuid(), sagaType/payload/status/retries/maxRetries/
// nextRetryAt/lastError/createdAt/updatedAt). Cột quoted camelCase giữ nguyên.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/DANG-PH/admin-service-go/internal/outbox"

	"gorm.io/gorm"
)

// EventModel là DB representation, chỉ sống trong package postgres.
type EventModel struct {
	// gen_random_uuid() có sẵn từ PG 13+, không cần extension pgcrypto.
	// (uuid_generate_v4() yêu cầu CREATE EXTENSION pgcrypto — thiếu sẽ
	// lỗi "function uuid_generate_v4() does not exist" khi AutoMigrate.)
	ID          string     `gorm:"primaryKey;type:uuid;column:id;default:gen_random_uuid()"`
	SagaType    string     `gorm:"column:saga_type;not null"`
	Payload     []byte     `gorm:"column:payload;type:jsonb;not null"`
	Status      string     `gorm:"column:status;default:'PENDING';not null"`
	Retries     int        `gorm:"column:retries;default:0;not null"`
	MaxRetries  int        `gorm:"column:max_retries;default:3;not null"`
	NextRetryAt *time.Time `gorm:"column:next_retry_at;index:idx_outbox_status_retry,priority:2"`
	LastError   *string    `gorm:"column:last_error;type:text"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (EventModel) TableName() string { return "outbox_events" }

type Repository struct {
	db *gorm.DB
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&EventModel{})
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func toDomain(m EventModel) outbox.Event {
	return outbox.Event{
		ID: m.ID, SagaType: m.SagaType, Payload: m.Payload,
		Status: outbox.Status(m.Status), Retries: m.Retries, MaxRetries: m.MaxRetries,
		NextRetryAt: m.NextRetryAt, LastError: m.LastError,
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

func (r *Repository) FindByID(ctx context.Context, id string) (*outbox.Event, error) {
	var m EventModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toDomain(m)
	return &d, nil
}

func (r *Repository) PollPending(ctx context.Context, now time.Time, limit int) ([]*outbox.Event, error) {
	var ms []EventModel
	err := r.db.WithContext(ctx).
		Where(`status = ? AND "next_retry_at" <= ?`, outbox.StatusPending, now).
		Order(`"created_at" ASC`).Limit(limit).Find(&ms).Error
	if err != nil {
		return nil, err
	}
	out := make([]*outbox.Event, 0, len(ms))
	for _, m := range ms {
		d := toDomain(m)
		out = append(out, &d)
	}
	return out, nil
}

func (r *Repository) Claim(ctx context.Context, id string) (bool, error) {
	res := r.db.WithContext(ctx).Model(&EventModel{}).
		Where("id = ? AND status = ?", id, outbox.StatusPending).
		Update("status", outbox.StatusProcessing)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *Repository) UpdateFields(ctx context.Context, id string, status outbox.Status, retries *int, nextRetryAt *time.Time, lastError *string) error {
	updates := map[string]interface{}{"status": string(status)}
	if retries != nil {
		updates["retries"] = *retries
	}
	if nextRetryAt != nil {
		updates["next_retry_at"] = *nextRetryAt
	}
	if lastError != nil {
		updates["last_error"] = *lastError
	}
	return r.db.WithContext(ctx).Model(&EventModel{}).Where("id = ?", id).
		Updates(updates).Error
}

func (r *Repository) RecoverStuck(ctx context.Context, threshold time.Time) error {
	return r.db.WithContext(ctx).Model(&EventModel{}).
		Where("status = ? AND updated_at <= ?", outbox.StatusProcessing, threshold).
		Update("status", outbox.StatusPending).Error
}
