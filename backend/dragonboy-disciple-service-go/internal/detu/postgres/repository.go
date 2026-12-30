package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/DANG-PH/disciple-service-go/internal/detu"

	"gorm.io/gorm"
)

// DeTuModel là DB representation, chỉ sống trong package postgres.
// Domain model (detu.DeTu) sạch sẽ, không biết gì về GORM tag.
//
// Tên bảng: "disciples" — đã rename từ "detu" qua
// backend/migrations/2026-12-30_db_unification.sql (xem DB-STANDARDS.md).
// Cột power là bigint (default 2000), proto là int64. user_id có index.
type DeTuModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	UserID    int32     `gorm:"column:user_id;index"`
	Power     int64     `gorm:"column:power;type:bigint;default:2000"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

// TableName: GORM dùng "disciples" thay vì tên mặc định "de_tu_models".
func (DeTuModel) TableName() string { return "disciples" }

// Migrate tạo bảng theo schema DB-STANDARDS.md (thay TypeORM synchronize: true).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&DeTuModel{})
}

// Mapper qua/lại giữa domain và DB model.

func toModel(d detu.DeTu) DeTuModel {
	return DeTuModel{
		ID:      d.ID,
		UserID: d.UserID,
		Power:   d.Power,
	}
}

func toDomain(m DeTuModel) detu.DeTu {
	return detu.DeTu{
		ID:     m.ID,
		UserID: m.UserID,
		Power:  m.Power,
	}
}

// Repository implement detu.Repository.
type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// FindByUserID mirror TypeORM findOne({ where: { userId } }).
// Không tìm thấy trả (nil, nil) — service sẽ quyết định throw hay không.
func (r *Repository) FindByUserID(ctx context.Context, userID int32) (*detu.DeTu, error) {
	var m DeTuModel
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toDomain(m)
	return &d, nil
}

// Save mirror TypeORM .save(): ID = 0 → insert, ID > 0 → update.
// Bản TS dùng save() cho cả create lẫn update.
func (r *Repository) Save(ctx context.Context, d *detu.DeTu) error {
	m := toModel(*d)
	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return err
	}
	*d = toDomain(m) // sync lại ID DB gen
	return nil
}
