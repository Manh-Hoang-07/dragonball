// Package postgres implement cashier.Repository bằng GORM + PostgreSQL.
// Schema khớp dump pg_2026-09-17: bảng public.withdraw_money (id serial PK,
// amount integer, finance_id nullable, request_at/success_at timestamp).
// Lưu ý: dump có cột `user_id` (snake_case), entity TS dùng userId — Go map
// đúng cột DB `user_id`.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/DANG-PH/admin-service-go/internal/cashier"

	"gorm.io/gorm"
)

// WithdrawModel là DB representation, chỉ sống trong package postgres.
type WithdrawModel struct {
	ID         int32      `gorm:"primaryKey;autoIncrement;column:id"`
	UserID     int32      `gorm:"column:user_id;not null"`
	Amount     float64    `gorm:"column:amount;not null"` // dump: integer; TS: number
	BankName   string     `gorm:"column:bank_name;not null"`
	BankNumber string     `gorm:"column:bank_number;not null"`
	BankOwner  string     `gorm:"column:bank_owner;not null"`
	Status     string     `gorm:"column:status;default:PENDING;not null"`
	FinanceID  *int32     `gorm:"column:finance_id"`
	RequestAt  time.Time  `gorm:"column:request_at;autoCreateTime"`
	SuccessAt  *time.Time `gorm:"column:success_at"`
}

func (WithdrawModel) TableName() string { return "withdraw_money" }

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func toModel(w *cashier.Withdraw) WithdrawModel {
	m := WithdrawModel{
		ID: w.ID, UserID: w.UserID, Amount: w.Amount,
		BankName: w.BankName, BankNumber: w.BankNumber, BankOwner: w.BankOwner,
		Status: w.Status, RequestAt: w.RequestAt, SuccessAt: w.SuccessAt,
	}
	if w.FinanceID != 0 {
		fid := w.FinanceID
		m.FinanceID = &fid
	}
	return m
}

func toDomain(m WithdrawModel) cashier.Withdraw {
	w := cashier.Withdraw{
		ID: m.ID, UserID: m.UserID, Amount: m.Amount,
		BankName: m.BankName, BankNumber: m.BankNumber, BankOwner: m.BankOwner,
		Status: m.Status, RequestAt: m.RequestAt, SuccessAt: m.SuccessAt,
	}
	if m.FinanceID != nil {
		w.FinanceID = *m.FinanceID
	}
	return w
}

func (r *Repository) Create(ctx context.Context, w *cashier.Withdraw) error {
	m := toModel(w)
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	d := toDomain(m)
	*w = d
	return nil
}

func (r *Repository) FindByID(ctx context.Context, id int32) (*cashier.Withdraw, error) {
	var m WithdrawModel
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

func (r *Repository) FindByUser(ctx context.Context, userID int32) ([]*cashier.Withdraw, error) {
	var ms []WithdrawModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&ms).Error; err != nil {
		return nil, err
	}
	return mapDomains(ms), nil
}

func (r *Repository) FindAll(ctx context.Context) ([]*cashier.Withdraw, error) {
	var ms []WithdrawModel
	if err := r.db.WithContext(ctx).Find(&ms).Error; err != nil {
		return nil, err
	}
	return mapDomains(ms), nil
}

func (r *Repository) Update(ctx context.Context, w *cashier.Withdraw) error {
	m := toModel(w)
	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return err
	}
	d := toDomain(m)
	*w = d
	return nil
}

func mapDomains(ms []WithdrawModel) []*cashier.Withdraw {
	out := make([]*cashier.Withdraw, 0, len(ms))
	for _, m := range ms {
		d := toDomain(m)
		out = append(out, &d)
	}
	return out
}
