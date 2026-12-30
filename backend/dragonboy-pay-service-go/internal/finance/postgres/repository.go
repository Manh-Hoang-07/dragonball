package postgres

import (
	"context"
	"time"

	"github.com/DANG-PH/pay-service-go/internal/finance"

	"gorm.io/gorm"
)

// FinanceModel: bảng `cash_flows` (đã rename từ `cash-flow-management`
// qua backend/migrations/2026-12-30_db_unification.sql).
// NGUỒN: backup PG không có bảng này; DDL lấy theo @Entity TS và đối chiếu
// DDL MySQL 2026-09-17: id int AUTO_INCREMENT, userId int, type varchar(255),
// amount int, create_at datetime(6) DEFAULT CURRENT_TIMESTAMP(6).
type FinanceModel struct {
	ID       int32     `gorm:"primaryKey;autoIncrement;column:id"`
	UserID   int32     `gorm:"column:user_id;index"`
	Type     string    `gorm:"column:type;type:varchar(255);not null"`
	Amount   int64     `gorm:"column:amount;type:bigint;not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (FinanceModel) TableName() string { return "cash_flows" }

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

// Migrate táº¡o báº£ng (chá»‰ cháº¡y khi PG_AUTOMIGRATE=true).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&FinanceModel{})
}

func (r *Repository) Create(ctx context.Context, f *finance.Finance) error {
	m := FinanceModel{UserID: f.UserID, Type: f.Type, Amount: f.Amount, CreatedAt: f.CreatedAt}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	f.ID = m.ID
	f.CreatedAt = m.CreatedAt
	return nil
}

func (r *Repository) FindByUserID(ctx context.Context, userID int32) ([]finance.Finance, error) {
	var rows []FinanceModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]finance.Finance, 0, len(rows))
	for _, m := range rows {
		out = append(out, finance.Finance{ID: m.ID, UserID: m.UserID, Type: m.Type, Amount: m.Amount, CreatedAt: m.CreatedAt})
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
		out = append(out, finance.Finance{ID: m.ID, UserID: m.UserID, Type: m.Type, Amount: m.Amount, CreatedAt: m.CreatedAt})
	}
	return out, nil
}
