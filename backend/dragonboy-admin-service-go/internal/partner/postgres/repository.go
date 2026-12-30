// Package postgres implement partner.Repository bằng GORM + PostgreSQL.
// Schema khớp dump pg_2026-09-17: bảng public.accounts_sell (id serial PK,
// price integer, status default 'ACTIVE', buyer_id nullable,
// "created_at" timestamp default now()). Entity TS có @VersionColumn version —
// dump KHÔNG có cột version (TypeORM synchronize đã tạo nhưng dump này
// thiếu; GORM không map version để tránh lệch schema — optimistic lock
// được thay bằng SELECT ... FOR UPDATE trong BeginBuyAccountSaga, như TS
// pessimistic_write).
//
// outbox_events insert trong BeginBuyAccountSaga dùng model của package
// outbox/postgres qua GORM tx chung (cùng transaction, commit/rollback
// cùng nhau — điểm mấu chốt của outbox pattern).
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	outboxpg "github.com/DANG-PH/admin-service-go/internal/outbox/postgres"
	"github.com/DANG-PH/admin-service-go/internal/partner"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AccountModel là DB representation, chỉ sống trong package postgres.
type AccountModel struct {
	ID          int32     `gorm:"primaryKey;autoIncrement;column:id"`
	Username    string    `gorm:"column:username;not null"`
	Password    string    `gorm:"column:password;not null"`
	Url         string    `gorm:"column:url;not null"`
	Description string    `gorm:"column:description;not null"`
	Price       int64     `gorm:"column:price;type:bigint;not null"`
	Status      string    `gorm:"column:status;default:'ACTIVE';not null"`
	PartnerID   int32     `gorm:"column:partner_id;not null"`
	BuyerID     *int32    `gorm:"column:buyer_id"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (AccountModel) TableName() string { return "account_sales" }

type Repository struct {
	db *gorm.DB
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&AccountModel{})
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func toModel(a *partner.Account) AccountModel {
	return AccountModel{
		ID: a.ID, Username: a.Username, Password: a.Password, Url: a.Url,
		Description: a.Description, Price: a.Price, Status: a.Status,
		PartnerID: a.PartnerID, BuyerID: a.BuyerID, CreatedAt: a.CreatedAt,
	}
}

func toDomain(m AccountModel) partner.Account {
	return partner.Account{
		ID: m.ID, Username: m.Username, Password: m.Password, Url: m.Url,
		Description: m.Description, Price: m.Price, Status: m.Status,
		PartnerID: m.PartnerID, BuyerID: m.BuyerID, CreatedAt: m.CreatedAt,
	}
}

func (r *Repository) FindByID(ctx context.Context, id int32) (*partner.Account, error) {
	var m AccountModel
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

func (r *Repository) FindByUsername(ctx context.Context, username string) (*partner.Account, error) {
	var m AccountModel
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toDomain(m)
	return &d, nil
}

func (r *Repository) FindActivePaged(ctx context.Context, search string, limit, offset int) ([]*partner.Account, int64, error) {
	var ms []AccountModel
	var total int64
	q := r.db.WithContext(ctx).Model(&AccountModel{}).
		Where("status = ? AND description LIKE ?", "ACTIVE", "%"+search+"%")
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order(`"created_at" DESC`).Limit(limit).Offset(offset).Find(&ms).Error; err != nil {
		return nil, 0, err
	}
	return mapDomains(ms), total, nil
}

func (r *Repository) FindByPartnerPaged(ctx context.Context, partnerID int32, search string, limit, offset int) ([]*partner.Account, int64, error) {
	var ms []AccountModel
	var total int64
	q := r.db.WithContext(ctx).Model(&AccountModel{}).
		Where("partner_id = ? AND description LIKE ?", partnerID, "%"+search+"%")
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order(`"created_at" DESC`).Limit(limit).Offset(offset).Find(&ms).Error; err != nil {
		return nil, 0, err
	}
	return mapDomains(ms), total, nil
}

func (r *Repository) FindSoldByBuyer(ctx context.Context, buyerID int32) ([]*partner.Account, error) {
	var ms []AccountModel
	if err := r.db.WithContext(ctx).
		Where("buyer_id = ? AND status = ?", buyerID, "SOLD").Find(&ms).Error; err != nil {
		return nil, err
	}
	return mapDomains(ms), nil
}

func (r *Repository) Create(ctx context.Context, a *partner.Account) error {
	m := toModel(a)
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	d := toDomain(m)
	*a = d
	return nil
}

func (r *Repository) Update(ctx context.Context, a *partner.Account) error {
	m := toModel(a)
	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return err
	}
	d := toDomain(m)
	*a = d
	return nil
}

func (r *Repository) Delete(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&AccountModel{}).Error
}

func (r *Repository) MarkSold(ctx context.Context, id int32, newPassword string) error {
	return r.db.WithContext(ctx).Model(&AccountModel{}).
		Where("id = ? AND status = ?", id, "PENDING").
		Updates(map[string]interface{}{"status": "SOLD", "password": newPassword}).Error
}

func (r *Repository) ResetToActive(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Model(&AccountModel{}).
		Where("id = ? AND status = ?", id, "PENDING").
		Updates(map[string]interface{}{"status": "ACTIVE", "buyer_id": nil}).Error
}

// BeginBuyAccountSaga: pessimistic lock + mark PENDING + ghi Outbox — cùng
// 1 transaction (manager.transaction trong TS). Nếu commit thành công →
// chắc chắn có outbox row; crash sau commit → poller pick up và retry.
func (r *Repository) BeginBuyAccountSaga(ctx context.Context, payload partner.BuyAccountPayload) (string, error) {
	var outboxID string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked AccountModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", payload.ID).First(&locked).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return partner.ErrSagaNotAvailable
			}
			return err
		}
		if locked.Status != "ACTIVE" {
			return partner.ErrSagaNotAvailable
		}
		buyerID := payload.UserID
		if err := tx.Model(&AccountModel{}).Where("id = ?", payload.ID).
			Updates(map[string]interface{}{"status": "PENDING", "buyer_id": buyerID}).Error; err != nil {
			return err
		}
		payloadJSON, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		ev := outboxpg.EventModel{
			SagaType: "BUY_ACCOUNT", Payload: payloadJSON,
			Status: "PENDING", Retries: 0, MaxRetries: 3, NextRetryAt: &now,
		}
		if err := tx.Create(&ev).Error; err != nil {
			return err
		}
		outboxID = ev.ID
		return nil
	})
	if err != nil {
		return "", err
	}
	return outboxID, nil
}

func mapDomains(ms []AccountModel) []*partner.Account {
	out := make([]*partner.Account, 0, len(ms))
	for _, m := range ms {
		d := toDomain(m)
		out = append(out, &d)
	}
	return out
}
