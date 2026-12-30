// Package postgres implement saga.Repository bằng GORM + PostgreSQL.
// Schema khớp dump pg_2026-09-17 (bảng cũ saga_state, đã rename → saga_states):
// saga_id uuid PK, phase saga_states_phase_enum, attempt int, completed_steps
// jsonb, original_password/original_email text nullable, created_at/updated_at.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/DANG-PH/admin-service-go/internal/saga"

	"gorm.io/gorm"
)

// StateModel là DB representation, chỉ sống trong package postgres.
type StateModel struct {
	SagaID           string    `gorm:"primaryKey;type:uuid;column:saga_id"`
	Phase            string    `gorm:"column:phase;type:saga_states_phase_enum;default:FORWARD;not null"`
	Attempt          int       `gorm:"column:attempt;default:1;not null"`
	CompletedSteps   []byte    `gorm:"column:completed_steps;type:jsonb;default:'[]'::jsonb;not null"`
	OriginalPassword *string   `gorm:"column:original_password;type:text"`
	OriginalEmail    *string   `gorm:"column:original_email;type:text"`
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt        time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (StateModel) TableName() string { return "saga_states" }

type Repository struct {
	db *gorm.DB
}

func Migrate(db *gorm.DB) error {
	// GORM AutoMigrate không tạo type enum Postgres — tạo trước nếu chưa có.
	// Giá trị phải khớp phase saga (FORWARD/COMPENSATE/DONE/FAILED...).
	if err := db.Exec(`CREATE TYPE saga_states_phase_enum AS ENUM ('FORWARD', 'COMPENSATING', 'DONE', 'FAILED')`).Error; err != nil {
		// Đã tồn tại (chạy lại) thì bỏ qua.
		if !strings.Contains(err.Error(), "already exists") {
			return err
		}
	}
	return db.AutoMigrate(&StateModel{})
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func marshalSteps(steps []string) []byte {
	if steps == nil {
		steps = []string{}
	}
	b, _ := json.Marshal(steps)
	return b
}

func unmarshalSteps(b []byte) []string {
	var steps []string
	if len(b) > 0 {
		_ = json.Unmarshal(b, &steps)
	}
	if steps == nil {
		steps = []string{}
	}
	return steps
}

func toDomain(m StateModel) saga.State {
	return saga.State{
		SagaID: m.SagaID, Phase: saga.Phase(m.Phase), Attempt: m.Attempt,
		CompletedSteps:   unmarshalSteps(m.CompletedSteps),
		OriginalPassword: m.OriginalPassword, OriginalEmail: m.OriginalEmail,
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

func (r *Repository) FindByID(ctx context.Context, sagaID string) (*saga.State, error) {
	var m StateModel
	err := r.db.WithContext(ctx).Where("saga_id = ?", sagaID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toDomain(m)
	return &d, nil
}

func (r *Repository) Create(ctx context.Context, s *saga.State) error {
	m := StateModel{
		SagaID: s.SagaID, Phase: string(s.Phase), Attempt: s.Attempt,
		CompletedSteps:   marshalSteps(s.CompletedSteps),
		OriginalPassword: s.OriginalPassword, OriginalEmail: s.OriginalEmail,
	}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repository) UpdatePhase(ctx context.Context, sagaID string, phase saga.Phase) error {
	return r.db.WithContext(ctx).Model(&StateModel{}).Where("saga_id = ?", sagaID).
		Update("phase", string(phase)).Error
}

func (r *Repository) UpdateCompletedSteps(ctx context.Context, sagaID string, steps []string) error {
	return r.db.WithContext(ctx).Model(&StateModel{}).Where("saga_id = ?", sagaID).
		Update("completed_steps", marshalSteps(steps)).Error
}

func (r *Repository) ResetForRetry(ctx context.Context, sagaID string) error {
	return r.db.WithContext(ctx).Model(&StateModel{}).Where("saga_id = ?", sagaID).
		Updates(map[string]interface{}{
			"phase":           string(saga.PhaseForward),
			"attempt":         gorm.Expr("attempt + 1"),
			"completed_steps": marshalSteps(nil),
		}).Error
}
