package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/DANG-PH/user-service-go/internal/user"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SCHEMA FALLBACK: pg dump pg_2026-09-17_0400.sql.gz KHÔNG chứa các bảng
// này (chỉ có accounts_sell, outbox_events, posts, saga_state,
// withdraw_money). Schema dưới đây lấy từ @Entity TypeORM của bản TS
// (synchronize: true). Cần verify với DB thật khi deploy.

// ---- DB models (chỉ sống trong package postgres) ----

type UserModel struct {
	ID        int64           `gorm:"primaryKey;autoIncrement;column:id"`
	AuthID    *int32          `gorm:"column:auth_id;uniqueIndex;type:bigint"`
	GameName  string          `gorm:"column:gameName;default:''"`
	AvatarURL string          `gorm:"column:avatarUrl;default:'https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcQ_kwJh8vqmnSIbpOpY3sAGdIP4B7gEUnnYrQ&s'"`
	CreatedAt time.Time       `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt time.Time       `gorm:"column:updatedAt;autoUpdateTime"`
	Stats     *StatsModel     `gorm:"foreignKey:UserID;references:ID"`
	Position  *PositionModel  `gorm:"foreignKey:UserID;references:ID"`
	Items     []*WebItemModel `gorm:"foreignKey:UserID;references:ID"`
}

func (UserModel) TableName() string { return "users" }

type StatsModel struct {
	ID                  int64 `gorm:"primaryKey;autoIncrement;column:id"`
	Vang                int64 `gorm:"column:vang;type:bigint;default:0"`
	Ngoc                int64 `gorm:"column:ngoc;type:bigint;default:0"`
	SucManh             int64 `gorm:"column:sucManh;type:bigint;default:0;index"`
	VangNapTuWeb        int64 `gorm:"column:vangNapTuWeb;type:bigint;default:0"`
	NgocNapTuWeb        int64 `gorm:"column:ngocNapTuWeb;type:bigint;default:0"`
	DaVaoTaiKhoanLanDau bool  `gorm:"column:daVaoTaiKhoanLanDau;default:false"`
	CoDeTu              bool  `gorm:"column:coDeTu;default:false"`
	UserID              int64 `gorm:"column:userId;not null"`
}

func (StatsModel) TableName() string { return "user-game-stats" }

type PositionModel struct {
	ID         int64   `gorm:"primaryKey;autoIncrement;column:id"`
	X          float64 `gorm:"column:x;type:double precision;default:100"`
	Y          float64 `gorm:"column:y;type:double precision;default:175"`
	MapHienTai string  `gorm:"column:mapHienTai;default:'Nhà Gôhan'"`
	UserID     int64   `gorm:"column:userId;not null"`
}

func (PositionModel) TableName() string { return "users-position" }

type WebItemModel struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;column:id"`
	ItemID    *int64    `gorm:"column:item_id;type:bigint"`
	Price     *int64    `gorm:"column:price;type:bigint"`
	CreatedAt time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updatedAt;autoUpdateTime"`
	UserID    int64     `gorm:"column:userId;not null"`
}

func (WebItemModel) TableName() string { return "users-web-item" }

type CreatePayOutboxModel struct {
	ID          string    `gorm:"primaryKey;type:uuid;column:id"`
	Payload     string    `gorm:"column:payload;type:jsonb"`
	Status      string    `gorm:"column:status;default:'PENDING';index:idx_create_pay_status_retry,priority:1"`
	Retries     int       `gorm:"column:retries;default:0"`
	NextRetryAt time.Time `gorm:"column:nextRetryAt;index:idx_create_pay_status_retry,priority:2"`
	LastError   string    `gorm:"column:lastError;type:text"`
	CreatedAt   time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

func (CreatePayOutboxModel) TableName() string { return "create_pay_outbox" }

type BuyItemOutboxModel struct {
	ID          int64     `gorm:"primaryKey;autoIncrement;column:id"`
	Payload     string    `gorm:"column:payload;type:jsonb"`
	Status      string    `gorm:"column:status;default:'PENDING';index:idx_buy_item_status_retry,priority:1"`
	Retries     int       `gorm:"column:retries;default:0"`
	NextRetryAt time.Time `gorm:"column:nextRetryAt;index:idx_buy_item_status_retry,priority:2"`
	LastError   string    `gorm:"column:lastError;type:text"`
	CreatedAt   time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

func (BuyItemOutboxModel) TableName() string { return "buy_item_outbox" }

// Migrate tạo bảng theo @Entity TS (thay TypeORM synchronize: true).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&UserModel{}, &StatsModel{}, &PositionModel{}, &WebItemModel{}, &CreatePayOutboxModel{}, &BuyItemOutboxModel{})
}

// ---- mappers ----

func toUserModel(u *user.User) UserModel {
	m := UserModel{GameName: u.GameName, AvatarURL: u.AvatarURL}
	if u.AuthID != 0 {
		a := u.AuthID
		m.AuthID = &a
	}
	if u.Stats != nil {
		m.Stats = &StatsModel{Vang: u.Stats.Vang, Ngoc: u.Stats.Ngoc, SucManh: u.Stats.SucManh,
			VangNapTuWeb: u.Stats.VangNapTuWeb, NgocNapTuWeb: u.Stats.NgocNapTuWeb,
			DaVaoTaiKhoanLanDau: u.Stats.DaVaoTaiKhoanLanDau, CoDeTu: u.Stats.CoDeTu}
	}
	if u.Position != nil {
		m.Position = &PositionModel{X: u.Position.X, Y: u.Position.Y, MapHienTai: u.Position.MapHienTai}
	}
	for _, it := range u.Items {
		id, pr := it.ItemID, it.Price
		m.Items = append(m.Items, &WebItemModel{ItemID: &id, Price: &pr, UserID: it.UserID})
	}
	return m
}

func toDomain(m *UserModel) *user.User {
	if m == nil {
		return nil
	}
	u := &user.User{ID: m.ID, GameName: m.GameName, AvatarURL: m.AvatarURL, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
	if m.AuthID != nil {
		u.AuthID = *m.AuthID
	}
	if m.Stats != nil {
		u.Stats = &user.GameStats{ID: m.Stats.ID, Vang: m.Stats.Vang, Ngoc: m.Stats.Ngoc, SucManh: m.Stats.SucManh,
			VangNapTuWeb: m.Stats.VangNapTuWeb, NgocNapTuWeb: m.Stats.NgocNapTuWeb,
			DaVaoTaiKhoanLanDau: m.Stats.DaVaoTaiKhoanLanDau, CoDeTu: m.Stats.CoDeTu, UserID: m.Stats.UserID}
	}
	if m.Position != nil {
		u.Position = &user.Position{ID: m.Position.ID, X: m.Position.X, Y: m.Position.Y, MapHienTai: m.Position.MapHienTai, UserID: m.Position.UserID}
	}
	for _, it := range m.Items {
		d := &user.WebItem{ID: it.ID, UserID: it.UserID, CreatedAt: it.CreatedAt, UpdatedAt: it.UpdatedAt}
		if it.ItemID != nil {
			d.ItemID = *it.ItemID
		}
		if it.Price != nil {
			d.Price = *it.Price
		}
		u.Items = append(u.Items, d)
	}
	return u
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func parseCreatePayPayload(s string) user.CreatePayPayload {
	var p user.CreatePayPayload
	_ = json.Unmarshal([]byte(s), &p)
	return p
}
func parseBuyItemPayload(s string) user.BuyItemPayload {
	var p user.BuyItemPayload
	_ = json.Unmarshal([]byte(s), &p)
	return p
}

// ---- Repository ----

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Register(ctx context.Context, u *user.User, stats *user.GameStats, pos *user.Position) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m := UserModel{GameName: u.GameName, AvatarURL: u.AvatarURL}
		if u.AuthID != 0 {
			a := u.AuthID
			m.AuthID = &a
		}
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		u.ID = m.ID
		if stats != nil {
			sm := StatsModel{Vang: stats.Vang, Ngoc: stats.Ngoc, SucManh: stats.SucManh,
				VangNapTuWeb: stats.VangNapTuWeb, NgocNapTuWeb: stats.NgocNapTuWeb,
				DaVaoTaiKhoanLanDau: stats.DaVaoTaiKhoanLanDau, CoDeTu: stats.CoDeTu, UserID: m.ID}
			if err := tx.Create(&sm).Error; err != nil {
				return err
			}
			stats.ID = sm.ID
			stats.UserID = m.ID
		}
		if pos != nil {
			pm := PositionModel{X: pos.X, Y: pos.Y, MapHienTai: pos.MapHienTai, UserID: m.ID}
			if err := tx.Create(&pm).Error; err != nil {
				return err
			}
			pos.ID = pm.ID
			pos.UserID = m.ID
		}
		ob := CreatePayOutboxModel{ID: uuid.NewString(),
			Payload: mustJSON(user.CreatePayPayload{UserID: u.AuthID}),
			Status:  "PENDING", NextRetryAt: time.Now()}
		return tx.Create(&ob).Error
	})
}

func (r *Repository) ExistsByAuthId(ctx context.Context, authID int32) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&UserModel{}).Where("auth_id = ?", authID).Count(&count).Error
	return count > 0, err
}

func (r *Repository) findByAuthID(ctx context.Context, authID int32, preloads ...string) (*user.User, error) {
	q := r.db.WithContext(ctx).Model(&UserModel{})
	for _, p := range preloads {
		q = q.Preload(p)
	}
	var m UserModel
	err := q.Where("auth_id = ?", authID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&m), nil
}

func (r *Repository) FindByAuthIdWithStats(ctx context.Context, authID int32) (*user.User, error) {
	return r.findByAuthID(ctx, authID, "Stats")
}
func (r *Repository) FindByAuthIdWithStatsAndPosition(ctx context.Context, authID int32) (*user.User, error) {
	return r.findByAuthID(ctx, authID, "Stats", "Position")
}
func (r *Repository) FindByAuthIdFull(ctx context.Context, authID int32) (*user.User, error) {
	return r.findByAuthID(ctx, authID, "Stats", "Position", "Items")
}
func (r *Repository) FindByAuthIdWithItems(ctx context.Context, authID int32) (*user.User, error) {
	return r.findByAuthID(ctx, authID, "Items")
}

// Save mirror TypeORM .save() cascade: cập nhật user + stats + position nếu có.
func (r *Repository) Save(ctx context.Context, u *user.User) error {
	if u == nil || u.ID == 0 {
		return fmt.Errorf("cannot save user without ID")
	}
	m := UserModel{ID: u.ID, GameName: u.GameName, AvatarURL: u.AvatarURL}
	if u.AuthID != 0 {
		a := u.AuthID
		m.AuthID = &a
	}
	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return err
	}
	if u.Stats != nil && u.Stats.ID != 0 {
		sm := StatsModel{ID: u.Stats.ID, Vang: u.Stats.Vang, Ngoc: u.Stats.Ngoc, SucManh: u.Stats.SucManh,
			VangNapTuWeb: u.Stats.VangNapTuWeb, NgocNapTuWeb: u.Stats.NgocNapTuWeb,
			DaVaoTaiKhoanLanDau: u.Stats.DaVaoTaiKhoanLanDau, CoDeTu: u.Stats.CoDeTu, UserID: u.Stats.UserID}
		if err := r.db.WithContext(ctx).Save(&sm).Error; err != nil {
			return err
		}
	}
	if u.Position != nil && u.Position.ID != 0 {
		pm := PositionModel{ID: u.Position.ID, X: u.Position.X, Y: u.Position.Y, MapHienTai: u.Position.MapHienTai, UserID: u.Position.UserID}
		if err := r.db.WithContext(ctx).Save(&pm).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) UpdateAvatar(ctx context.Context, authID int32, avatarURL string) error {
	return r.db.WithContext(ctx).Model(&UserModel{}).Where("auth_id = ?", authID).Update("avatarUrl", avatarURL).Error
}

type topRow struct {
	Vang     int64  `gorm:"column:vang"`
	Ngoc     int64  `gorm:"column:ngoc"`
	SucManh  int64  `gorm:"column:sucManh"`
	GameName string `gorm:"column:gameName"`
	Avatar   string `gorm:"column:avatarUrl"`
}

func (r *Repository) top10(ctx context.Context, order string) ([]user.TopEntry, error) {
	var rows []topRow
	// LEFT JOIN items không cần thiết: chỉ lấy user-level fields (vang/ngoc/
	// sucManh/gameName/avatarUrl) — lấy trực tiếp user + stats. TS dùng
	// find(relations + take) cũng trả đúng 10 user, tránh duplicate do 1-N.
	err := r.db.WithContext(ctx).Raw(
		`SELECT s.vang, s.ngoc, s.sucManh, u.gameName, u.avatarUrl
		 FROM "user-game-stats" s JOIN users u ON u.id = s."userId"
		 ORDER BY s.` + order + ` DESC LIMIT 10`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]user.TopEntry, 0, len(rows))
	for _, row := range rows {
		out = append(out, user.TopEntry{Vang: row.Vang, Ngoc: row.Ngoc, SucManh: row.SucManh, GameName: row.GameName, Avatar: row.Avatar})
	}
	return out, nil
}
func (r *Repository) Top10BySucManh(ctx context.Context) ([]user.TopEntry, error) {
	return r.top10(ctx, "sucManh")
}
func (r *Repository) Top10ByVang(ctx context.Context) ([]user.TopEntry, error) {
	return r.top10(ctx, "vang")
}

// InsertWebItemAndOutbox: item + outbox trong 1 transaction (mirror TS).
func (r *Repository) InsertWebItemAndOutbox(ctx context.Context, u *user.User, itemID int32, price int64) (int64, error) {
	var savedID int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		id, pr := int64(itemID), price
		m := WebItemModel{ItemID: &id, Price: &pr, UserID: u.ID}
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		savedID = m.ID
		ob := BuyItemOutboxModel{
			Payload: mustJSON(user.BuyItemPayload{UserID: u.AuthID, Amount: -price, IdempotencyKey: fmt.Sprintf("MUA_ITEM:%d", m.ID)}),
			Status:  "PENDING", NextRetryAt: time.Now(),
		}
		return tx.Create(&ob).Error
	})
	return savedID, err
}

func (r *Repository) DeleteWebItemsByIDs(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Delete(&WebItemModel{}, "id IN ?", ids).Error
}

func (r *Repository) GetPositionByUserID(ctx context.Context, userID int32) (*user.Position, error) {
	var m PositionModel
	err := r.db.WithContext(ctx).Where(`"userId" = ?`, userID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user.Position{ID: m.ID, X: m.X, Y: m.Y, MapHienTai: m.MapHienTai, UserID: m.UserID}, nil
}

func (r *Repository) SavePositionByUserID(ctx context.Context, pos *user.Position) error {
	m := PositionModel{ID: pos.ID, X: pos.X, Y: pos.Y, MapHienTai: pos.MapHienTai, UserID: pos.UserID}
	return r.db.WithContext(ctx).Save(&m).Error
}

// ---- CreatePay outbox ----

func (r *Repository) ListPendingCreatePay(ctx context.Context, limit int) ([]user.CreatePayOutbox, error) {
	var rows []CreatePayOutboxModel
	err := r.db.WithContext(ctx).Where("status = ? AND nextRetryAt <= ?", "PENDING", time.Now()).
		Order("createdAt ASC").Limit(limit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]user.CreatePayOutbox, 0, len(rows))
	for _, row := range rows {
		out = append(out, user.CreatePayOutbox{ID: row.ID, Payload: parseCreatePayPayload(row.Payload),
			Status: row.Status, Retries: row.Retries, NextRetryAt: row.NextRetryAt, LastError: row.LastError,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt})
	}
	return out, nil
}

func (r *Repository) ClaimCreatePay(ctx context.Context, id string) (bool, error) {
	res := r.db.WithContext(ctx).Model(&CreatePayOutboxModel{}).
		Where("id = ? AND status = ?", id, "PENDING").Update("status", "PROCESSING")
	return res.RowsAffected > 0, res.Error
}

func (r *Repository) MarkCreatePayDoneByID(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&CreatePayOutboxModel{}).Where("id = ?", id).Update("status", "DONE").Error
}

func (r *Repository) MarkCreatePayDoneByUserID(ctx context.Context, authID int32) error {
	// payload->>'userId' so sánh với chuỗi số thập phân (jsonb).
	return r.db.WithContext(ctx).Model(&CreatePayOutboxModel{}).
		Where("status = ? AND payload->>'userId' = ?", "PENDING", fmt.Sprintf("%d", authID)).
		Update("status", "DONE").Error
}

func (r *Repository) MarkCreatePayRetry(ctx context.Context, id string, retries int, nextRetryAt time.Time, lastError string) error {
	return r.db.WithContext(ctx).Model(&CreatePayOutboxModel{}).Where("id = ?", id).
		Updates(map[string]any{"status": "PENDING", "retries": retries, "nextRetryAt": nextRetryAt, "lastError": lastError}).Error
}

func (r *Repository) RecoverStuckCreatePay(ctx context.Context, threshold time.Time) error {
	return r.db.WithContext(ctx).Model(&CreatePayOutboxModel{}).
		Where("status = ? AND updatedAt <= ?", "PROCESSING", threshold).Update("status", "PENDING").Error
}

// ---- BuyItem outbox ----

func (r *Repository) ListPendingBuyItem(ctx context.Context, limit int) ([]user.BuyItemOutbox, error) {
	var rows []BuyItemOutboxModel
	err := r.db.WithContext(ctx).Where("status = ? AND nextRetryAt <= ?", "PENDING", time.Now()).
		Order("createdAt ASC").Limit(limit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]user.BuyItemOutbox, 0, len(rows))
	for _, row := range rows {
		out = append(out, user.BuyItemOutbox{ID: row.ID, Payload: parseBuyItemPayload(row.Payload),
			Status: row.Status, Retries: row.Retries, NextRetryAt: row.NextRetryAt, LastError: row.LastError,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt})
	}
	return out, nil
}

func (r *Repository) ClaimBuyItem(ctx context.Context, id int64) (bool, error) {
	res := r.db.WithContext(ctx).Model(&BuyItemOutboxModel{}).
		Where("id = ? AND status = ?", id, "PENDING").Update("status", "PROCESSING")
	return res.RowsAffected > 0, res.Error
}

func (r *Repository) MarkBuyItemDoneByID(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Model(&BuyItemOutboxModel{}).Where("id = ?", id).Update("status", "DONE").Error
}

func (r *Repository) MarkBuyItemDoneByKey(ctx context.Context, key string) error {
	return r.db.WithContext(ctx).Model(&BuyItemOutboxModel{}).
		Where("status = ? AND payload->>'idempotencyKey' = ?", "PENDING", key).
		Update("status", "DONE").Error
}

func (r *Repository) MarkBuyItemRetry(ctx context.Context, id int64, retries int, nextRetryAt time.Time, lastError string) error {
	return r.db.WithContext(ctx).Model(&BuyItemOutboxModel{}).Where("id = ?", id).
		Updates(map[string]any{"status": "PENDING", "retries": retries, "nextRetryAt": nextRetryAt, "lastError": lastError}).Error
}

func (r *Repository) RecoverStuckBuyItem(ctx context.Context, threshold time.Time) error {
	return r.db.WithContext(ctx).Model(&BuyItemOutboxModel{}).
		Where("status = ? AND updatedAt <= ?", "PROCESSING", threshold).Update("status", "PENDING").Error
}
