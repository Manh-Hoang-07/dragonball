package postgres

import (
	"context"
	"time"

	"github.com/DANG-PH/pay-service-go/internal/finance"

	"gorm.io/gorm"
)

// FinanceModel: bảng `cash-flow-management` (tên giữ nguyên bản TS).
// NGUỒN: backup PG không có bảng này; DDL lấy theo @Entity TS và đối chiếu
// DDL MySQL 2026-09-17: id int AUTO_INCREMENT, userId int, type varchar(255),
// amount int, create_at datetime(6) DEFAULT CURRENT_TIMESTAMP(6).
// Proto amount là double, nên model dùng float64 (TS: number).
type FinanceModel struct {
	ID       int32     `gorm:"primaryKey;autoIncrement;column:id"`
	UserID   int32     `gorm:"column:userId;index"`
	Type     string    `gorm:"column:type;type:varchar(255)"`
	Amount   float64   `gorm:"column:amount"`
	CreateAt time.Time `gorm:"column:create_at;autoCreateTime"`
}

func (FinanceModel) TableName() string { return "cash-flow-management" }

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, f *finance.Finance) error {
	m := FinanceModel{UserID: f.UserID, Type: f.Type, Amount: f.Amount, CreateAt: f.CreateAt}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	f.ID = m.ID
	f.CreateAt = m.CreateAt
	return nil
}

func (r *Repository) FindByUserID(ctx context.Context, userID int32) ([]finance.Finance, error) {
	var rows []FinanceModel
	if err := r.db.WithContext(ctx).Where("userId = ?", userID).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]finance.Finance, 0, len(rows))
	for _, m := range rows {
		out = append(out, finance.Finance{ID: m.ID, UserID: m.UserID, Type: m.Type, Amount: m.Amount, CreateAt: m.CreateAt})
	}
	return out, nil
}

func (r *Repository) ListAll(ctx context.Context) ([]finance.Finance, error) {
	var rows []FinanceModel
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]finance.Finance, 0, len(rows))
	for _, m := range rows {
		out = append(out, finance.Finance{ID: m.ID, UserID: m.UserID, Type: m.Type, Amount: m.Amount, CreateAt: m.CreateAt})
	}
	return out, nil
}
