package mysql

import (
	"context"
	"errors"

	"github.com/DANG-PH/disciple-service-go/internal/detu"

	"gorm.io/gorm"
)

// DeTuModel là DB representation, chỉ sống trong package mysql.
// Domain model (detu.DeTu) sạch sẽ, không biết gì về GORM tag.
//
// Tên bảng giữ "detu" cho khớp bản TS (@Entity('detu')) — không phá schema.
// Cột sucManh là bigint (khớp @Column({ type: 'bigint', default: 2000 })),
// proto là int64. userId có index (khớp @Index()).
type DeTuModel struct {
	ID      int32 `gorm:"primaryKey;autoIncrement;column:id"`
	UserId  int32 `gorm:"column:userId;index"`
	SucManh int64 `gorm:"column:sucManh;type:bigint;default:2000"`
}

// TableName tell GORM dùng "detu" thay vì tên mặc định "de_tu_models".
func (DeTuModel) TableName() string { return "detu" }

// Mapper qua/lại giữa domain và DB model.

func toModel(d detu.DeTu) DeTuModel {
	return DeTuModel{
		ID:      d.ID,
		UserId:  d.UserId,
		SucManh: d.SucManh,
	}
}

func toDomain(m DeTuModel) detu.DeTu {
	return detu.DeTu{
		ID:      m.ID,
		UserId:  m.UserId,
		SucManh: m.SucManh,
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
	err := r.db.WithContext(ctx).Where("userId = ?", userID).First(&m).Error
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
