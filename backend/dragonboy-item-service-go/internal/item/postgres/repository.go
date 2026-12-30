package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/DANG-PH/item-service-go/internal/item"

	"gorm.io/gorm"
)

// ItemModel là DB representation, chỉ sống trong package postgres.
// Domain model (item.Item) sạch sẽ, không biết gì về GORM tag.
//
// Tên bảng giữ "items" cho khớp bản TS (@Entity('items')) — không phá schema.
type ItemModel struct {
	ID                 int32   `gorm:"primaryKey;autoIncrement;column:id"`
	ItemCode           string  `gorm:"column:item_code;not null"`
	Name               string  `gorm:"column:name"`
	Type               string  `gorm:"column:type"`
	Description        string  `gorm:"column:description;type:text"`
	Quantity           int32   `gorm:"column:quantity"`
	Planet             string  `gorm:"column:planet"`
	ActivationSet      string  `gorm:"column:activation_set"`
	CrystalStars       int32   `gorm:"column:crystal_stars"`
	CrystalStarsEnhance int32 `gorm:"column:crystal_stars_enhance"`
	Level              int32   `gorm:"column:level"`
	ExpiresAt          *time.Time `gorm:"column:expires_at"`
	RequiredPower      int64   `gorm:"column:required_power;type:bigint;default:0"`
	TextureURL         string  `gorm:"column:texture_url"`
	Position           string  `gorm:"column:position"`
	Stats              string  `gorm:"column:stats;type:text"`
	UserID             int32     `gorm:"column:user_id;index"`
	Uuid               string    `gorm:"column:uuid"`
	CreatedAt          time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt          time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

// TableName tell GORM dùng "items" thay vì tên mặc định "item_models".
func (ItemModel) TableName() string { return "items" }

// Migrate tạo bảng theo @Entity TS (thay TypeORM synchronize: true).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&ItemModel{})
}

// Mapper qua/lại giữa domain và DB model.

func toModel(d item.Item) ItemModel {
	return ItemModel{
		ID:                  d.ID,
		ItemCode:            d.ItemCode,
		Name:                d.Name,
		Type:                d.Type,
		Description:         d.Description,
		Quantity:            d.Quantity,
		Planet:              d.Planet,
		ActivationSet:       d.ActivationSet,
		CrystalStars:        d.CrystalStars,
		CrystalStarsEnhance: d.CrystalStarsEnhance,
		Level:               d.Level,
		ExpiresAt:           d.ExpiresAt,
		RequiredPower:       d.RequiredPower,
		TextureURL:          d.TextureURL,
		Position:            d.Position,
		Stats:               d.Stats,
		UserID:              d.UserID,
		Uuid:                d.Uuid,
	}
}

func toDomain(m ItemModel) item.Item {
	return item.Item{
		ID:                  m.ID,
		ItemCode:            m.ItemCode,
		Name:                m.Name,
		Type:                m.Type,
		Description:         m.Description,
		Quantity:            m.Quantity,
		Planet:              m.Planet,
		ActivationSet:       m.ActivationSet,
		CrystalStars:        m.CrystalStars,
		CrystalStarsEnhance: m.CrystalStarsEnhance,
		Level:               m.Level,
		ExpiresAt:           m.ExpiresAt,
		RequiredPower:       m.RequiredPower,
		TextureURL:          m.TextureURL,
		Position:            m.Position,
		Stats:               m.Stats,
		UserID:              m.UserID,
		Uuid:                m.Uuid,
	}
}

// Repository implement item.Repository.
type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// --- Read ---

func (r *Repository) GetByUserID(ctx context.Context, userID int32) ([]item.Item, error) {
	var rows []ItemModel
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]item.Item, 0, len(rows))
	for _, m := range rows {
		out = append(out, toDomain(m))
	}
	return out, nil
}

func (r *Repository) GetByUUIDs(ctx context.Context, uuids []string) ([]item.Item, error) {
	if len(uuids) == 0 {
		return []item.Item{}, nil
	}
	var rows []ItemModel
	if err := r.db.WithContext(ctx).
		Where("uuid IN ?", uuids).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]item.Item, 0, len(rows))
	for _, m := range rows {
		out = append(out, toDomain(m))
	}
	return out, nil
}

func (r *Repository) GetByID(ctx context.Context, id int32) (*item.Item, error) {
	var m ItemModel
	err := r.db.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // không tìm thấy = nil, nil (service sẽ check)
	}
	if err != nil {
		return nil, err
	}
	d := toDomain(m)
	return &d, nil
}

// --- Write ---

func (r *Repository) Save(ctx context.Context, it *item.Item) error {
	m := toModel(*it)
	// GORM Save upsert: ID = 0 → insert (auto-increment), ID > 0 → update.
	// Khớp behavior của TypeORM .save().
	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return err
	}
	*it = toDomain(m) // sync lại ID/field DB gen
	return nil
}

func (r *Repository) SaveAll(ctx context.Context, items []item.Item) ([]item.Item, error) {
	if len(items) == 0 {
		return []item.Item{}, nil
	}
	models := make([]ItemModel, 0, len(items))
	for _, d := range items {
		models = append(models, toModel(d))
	}
	if err := r.db.WithContext(ctx).Save(&models).Error; err != nil {
		return nil, err
	}
	out := make([]item.Item, 0, len(models))
	for _, m := range models {
		out = append(out, toDomain(m))
	}
	return out, nil
}

func (r *Repository) DeleteByID(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Delete(&ItemModel{}, id).Error
}

func (r *Repository) DeleteByUserID(ctx context.Context, userID int32) error {
	return r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Delete(&ItemModel{}).Error
}

// ReplaceUserItems xóa hết item của user rồi insert lại, gói trong 1 transaction.
// Bản TS gốc KHÔNG có transaction → nếu insert fail thì user mất sạch inventory.
// Đây là fix cost-zero quan trọng.
func (r *Repository) ReplaceUserItems(ctx context.Context, userID int32, items []item.Item) ([]item.Item, error) {
	models := make([]ItemModel, 0, len(items))
	for _, d := range items {
		m := toModel(d)
		m.ID = 0 // ép insert mới, không lấy ID cũ từ client
		models = append(models, m)
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&ItemModel{}).Error; err != nil {
			return err
		}
		if len(models) == 0 {
			return nil
		}
		// Batch insert 100 row/lần — tránh query quá dài với inventory lớn.
		return tx.CreateInBatches(&models, 100).Error
	})
	if err != nil {
		return nil, err
	}

	out := make([]item.Item, 0, len(models))
	for _, m := range models {
		out = append(out, toDomain(m))
	}
	return out, nil
}

// SwapItems: 1 query UPDATE thay vì find-then-save (bản TS làm 2 round-trip).
// Giảm latency và giảm tải DB khi swap nhiều item.
func (r *Repository) SwapItems(ctx context.Context, uuids []string, newUserID int32) error {
	if len(uuids) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&ItemModel{}).
		Where("uuid IN ?", uuids).
		Update("user_id", newUserID).Error
}
