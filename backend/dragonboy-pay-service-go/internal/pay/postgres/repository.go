package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/DANG-PH/pay-service-go/internal/pay"
	"github.com/jackc/pgx/v5/pgconn"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DB models — chỉ sống trong package postgres. Domain model (pay.*) sạch,
// không biết gì về GORM. Tên bảng giữ nguyên bản TS (@Entity) để không phá schema.
//
// NGUỒN DDL: backup PostgreSQL 2026-09-17 không chứa pay/idempotency_keys/
// cash-flow-management (chỉ có 5 bảng: accounts_sell, outbox_events, posts,
// saga_state, withdraw_money) nên schema lấy theo @Entity TypeScript và đối
// chiếu DDL MySQL cùng ngày (mysql_2026-09-17_0400.sql.gz):
//   pay:              id int PK AUTO_INCREMENT, tien varchar(255) DEFAULT '0',
//                     userId int UNIQUE, status varchar(255) DEFAULT 'open',
//                     updatedAt datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE
//   idempotency_keys: key varchar(255) PK, response json DEFAULT NULL,
//                     created_at datetime(6) DEFAULT CURRENT_TIMESTAMP(6),
//                     expires_at datetime DEFAULT NULL
//   cash-flow-management: id int PK, userId int, type varchar(255),
//                     amount int, create_at datetime(6) (xem finance/postgres)

type PayModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	Tien      string    `gorm:"column:tien;type:varchar(255);default:'0'"`
	UserID    int32     `gorm:"column:userId;uniqueIndex"`
	Status    string    `gorm:"column:status;type:varchar(255);default:'open'"`
	UpdatedAt time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

func (PayModel) TableName() string { return "pay" }

// IdempotencyKeyModel: response là cột json (Postgres: jsonb/json).
// GORM lưu []byte qua driver; PG driver nhận []byte cho cột json.
type IdempotencyKeyModel struct {
	Key       string     `gorm:"primaryKey;column:key;type:varchar(255)"`
	Response  []byte     `gorm:"column:response;type:json;serializer:json"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime"`
	ExpiresAt *time.Time `gorm:"column:expires_at"`
}

func (IdempotencyKeyModel) TableName() string { return "idempotency_keys" }

func toPayDomain(m PayModel) *pay.Pay {
	return &pay.Pay{ID: m.ID, UserID: m.UserID, Tien: m.Tien, Status: m.Status, UpdatedAt: m.UpdatedAt}
}

func toIdemDomain(m IdempotencyKeyModel) *pay.IdempotencyKey {
	return &pay.IdempotencyKey{Key: m.Key, Response: m.Response, CreatedAt: m.CreatedAt, ExpiresAt: m.ExpiresAt}
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) FindByUserID(ctx context.Context, userID int32) (*pay.Pay, error) {
	var m PayModel
	err := r.db.WithContext(ctx).Where("userId = ?", userID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toPayDomain(m), nil
}

func (r *Repository) Create(ctx context.Context, p *pay.Pay) error {
	m := PayModel{Tien: p.Tien, UserID: p.UserID, Status: p.Status, UpdatedAt: p.UpdatedAt}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	p.ID = m.ID
	p.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *Repository) Save(ctx context.Context, p *pay.Pay) error {
	m := PayModel{ID: p.ID, Tien: p.Tien, UserID: p.UserID, Status: p.Status, UpdatedAt: p.UpdatedAt}
	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return err
	}
	return nil
}

// UpdateMoneyTransaction mirror manager.transaction('READ COMMITTED', ...):
// GORM mặc định isolation READ COMMITTED cho Postgres.
func (r *Repository) UpdateMoneyTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	})
}

func (r *Repository) ClaimIdempotencyKey(ctx context.Context, tx *gorm.DB, key string, expiresAt time.Time) error {
	err := tx.WithContext(ctx).Create(&IdempotencyKeyModel{
		Key:       key,
		Response:  nil,
		CreatedAt: time.Now(),
		ExpiresAt: &expiresAt,
	}).Error
	if err != nil {
		// PK duplicate (Postgres 23505) -> ErrDuplicateKey để service bỏ qua.
		if isUniqueViolation(err) {
			return pay.ErrDuplicateKey
		}
		return err
	}
	return nil
}

func (r *Repository) LockIdempotencyKey(ctx context.Context, tx *gorm.DB, key string) (*pay.IdempotencyKey, error) {
	var m IdempotencyKeyModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("key = ?", key).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toIdemDomain(m), nil
}

func (r *Repository) LockPayByUserID(ctx context.Context, tx *gorm.DB, userID int32) (*pay.Pay, error) {
	var m PayModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("userId = ?", userID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toPayDomain(m), nil
}

func (r *Repository) SavePayInTx(ctx context.Context, tx *gorm.DB, p *pay.Pay) error {
	m := PayModel{ID: p.ID, Tien: p.Tien, UserID: p.UserID, Status: p.Status, UpdatedAt: p.UpdatedAt}
	return tx.WithContext(ctx).Save(&m).Error
}

func (r *Repository) SaveIdempotencyKeyInTx(ctx context.Context, tx *gorm.DB, k *pay.IdempotencyKey) error {
	m := IdempotencyKeyModel{Key: k.Key, Response: k.Response, CreatedAt: k.CreatedAt, ExpiresAt: k.ExpiresAt}
	return tx.WithContext(ctx).Save(&m).Error
}

// isUniqueViolation nhận biết lỗi unique_violation (SQLSTATE 23505) của
// Postgres qua pgconn.PgError; fallback kiểm tra chuỗi message.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	msg := err.Error()
	return containsStr(msg, "duplicate key") || containsStr(msg, "23505") || containsStr(msg, "unique violation")
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
