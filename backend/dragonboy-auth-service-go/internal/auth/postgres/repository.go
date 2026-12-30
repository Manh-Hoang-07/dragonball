package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/DANG-PH/auth-service-go/internal/auth"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SCHEMA FALLBACK: pg dump pg_2026-09-17_0400.sql.gz KHÔNG chứa bảng auth,
// idempotency_keys, register_outbox (chỉ accounts_sell, outbox_events, posts,
// saga_state, withdraw_money). Schema lấy từ @Entity TypeORM của bản TS
// (synchronize: true). Cần verify với DB thật khi deploy.
//
// GORM AutoMigrate được bật ở Open để khớp hành vi synchronize: true của TS
// khi DB Postgres mới (không có sẵn bảng). Cần xóa AutoMigrate nếu prod dùng
// migration riêng.

// DefaultAvatar — dùng cho INSERT mặc định khi tạo user (xem service).
// Không đặt trong struct tag vì tag phải là literal.

type UserModel struct {
	ID           int64     `gorm:"primaryKey;autoIncrement;column:id"`
	Username     string    `gorm:"column:username;uniqueIndex;not null"`
	Email        string    `gorm:"column:email;not null"`
	Realname     string    `gorm:"column:realname;not null"`
	BiBan        bool      `gorm:"column:biBan;default:false"`
	Role         string    `gorm:"column:role;default:'USER'"`
	TokenVersion int64     `gorm:"column:tokenVersion;default:0"`
	Password     *string   `gorm:"column:password"`
	AvatarURL    string    `gorm:"column:avatarUrl"`
	Type         int       `gorm:"column:type;not null"`
	CreatedAt    time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt    time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

func (UserModel) TableName() string { return "auth" }

type IdempotencyKeyModel struct {
	Key       string     `gorm:"primaryKey;column:key"`
	Response  []byte     `gorm:"column:response;type:jsonb"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime"`
	ExpiresAt *time.Time `gorm:"column:expires_at"`
}

func (IdempotencyKeyModel) TableName() string { return "idempotency_keys" }

type OutboxModel struct {
	ID          string    `gorm:"primaryKey;type:uuid;column:id"`
	Payload     string    `gorm:"column:payload;type:jsonb;not null"`
	Status      string    `gorm:"column:status;default:'PENDING';index:idx_outbox_status_retry,priority:1"`
	Retries     int       `gorm:"column:retries;default:0"`
	MaxRetries  int       `gorm:"column:maxRetries;default:3"`
	NextRetryAt time.Time `gorm:"column:nextRetryAt;index:idx_outbox_status_retry,priority:2"`
	LastError   string    `gorm:"column:lastError;type:text"`
	CreatedAt   time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

func (OutboxModel) TableName() string { return "register_outbox" }

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) DB() *gorm.DB { return r.db }

func (r *Repository) Begin() *gorm.DB { return r.db.Begin() }

func (r *Repository) Commit(tx *gorm.DB) error { return tx.Commit().Error }

func (r *Repository) Rollback(tx *gorm.DB) error { return tx.Rollback().Error }

func toUser(m *UserModel) *auth.User {
	u := &auth.User{
		ID:           m.ID,
		Username:     m.Username,
		Email:        m.Email,
		Realname:     m.Realname,
		BiBan:        m.BiBan,
		Role:         m.Role,
		TokenVersion: m.TokenVersion,
		AvatarURL:    m.AvatarURL,
		Type:         m.Type,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
	if m.Password != nil {
		u.Password = *m.Password
	}
	return u
}

func fromUser(u *auth.User) *UserModel {
	m := &UserModel{
		ID:           u.ID,
		Username:     u.Username,
		Email:        u.Email,
		Realname:     u.Realname,
		BiBan:        u.BiBan,
		Role:         u.Role,
		TokenVersion: u.TokenVersion,
		AvatarURL:    u.AvatarURL,
		Type:         u.Type,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
	if u.Password != "" {
		m.Password = &u.Password
	}
	return m
}

func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
		return true
	}
	return false
}

func (r *Repository) FindByID(ctx context.Context, db *gorm.DB, id int64) (*auth.User, error) {
	var m UserModel
	err := db.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toUser(&m), nil
}

func (r *Repository) FindByUsername(ctx context.Context, db *gorm.DB, username string) (*auth.User, error) {
	var m UserModel
	err := db.WithContext(ctx).Where("username = ?", username).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toUser(&m), nil
}

func (r *Repository) FindByUsernameForUpdate(ctx context.Context, db *gorm.DB, username string) (*auth.User, error) {
	var m UserModel
	err := db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("username = ?", username).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toUser(&m), nil
}

func (r *Repository) ExistsByUsername(ctx context.Context, db *gorm.DB, username string) (bool, error) {
	var count int64
	if err := db.WithContext(ctx).Model(&UserModel{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *Repository) Save(ctx context.Context, db *gorm.DB, u *auth.User) error {
	m := fromUser(u)
	if err := db.WithContext(ctx).Save(m).Error; err != nil {
		if isDuplicate(err) {
			return auth.ErrDuplicate
		}
		return err
	}
	u.ID, u.CreatedAt, u.UpdatedAt = m.ID, m.CreatedAt, m.UpdatedAt
	return nil
}

func (r *Repository) DeleteByID(ctx context.Context, db *gorm.DB, id int64) error {
	res := db.WithContext(ctx).Delete(&UserModel{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return auth.ErrNotFound
	}
	return nil
}

// FindEmails — TS sendEmailToUser: find({ select: ['email'] }) hoặc where role='ADMIN'.
func (r *Repository) FindEmails(ctx context.Context, db *gorm.DB, role string) ([]string, error) {
	q := db.WithContext(ctx).Model(&UserModel{}).Select("DISTINCT email")
	if role != "" {
		q = q.Where("role = ?", role)
	}
	var emails []string
	if err := q.Pluck("email", &emails).Error; err != nil {
		return nil, err
	}
	return emails, nil
}

func (r *Repository) FindRealnameAvatar(ctx context.Context, db *gorm.DB, ids []int64) ([]auth.RealnameAvatarInfo, error) {
	var ms []UserModel
	if err := db.WithContext(ctx).Select("id", "realname", "avatarUrl").
		Where("id IN ?", ids).Find(&ms).Error; err != nil {
		return nil, err
	}
	out := make([]auth.RealnameAvatarInfo, 0, len(ms))
	for i := range ms {
		out = append(out, auth.RealnameAvatarInfo{
			UserID:    ms[i].ID,
			Realname:  ms[i].Realname,
			AvatarURL: ms[i].AvatarURL,
		})
	}
	return out, nil
}

func (r *Repository) FindAllUser(ctx context.Context, db *gorm.DB) ([]auth.UserTraVe, error) {
	var ms []UserModel
	if err := db.WithContext(ctx).Select("id", "realname", "avatarUrl").Find(&ms).Error; err != nil {
		return nil, err
	}
	out := make([]auth.UserTraVe, 0, len(ms))
	for i := range ms {
		out = append(out, auth.UserTraVe{
			UserID:    ms[i].ID,
			Realname:  ms[i].Realname,
			AvatarURL: ms[i].AvatarURL,
		})
	}
	return out, nil
}

func (r *Repository) ClaimKey(ctx context.Context, db *gorm.DB, key string) error {
	m := IdempotencyKeyModel{
		Key:       key,
		ExpiresAt: ptr(time.Now().Add(24 * time.Hour)),
	}
	// ON CONFLICT DO NOTHING: duplicate -> không lỗi (TS catch bỏ qua, rồi lock row).
	return db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&m).Error
}

func ptr(t time.Time) *time.Time { return &t }

func (r *Repository) FindKeyForUpdate(ctx context.Context, db *gorm.DB, key string) (*auth.IdempotencyKey, error) {
	var m IdempotencyKeyModel
	err := db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("key = ?", key).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	k := &auth.IdempotencyKey{
		Key:       m.Key,
		Response:  m.Response,
		CreatedAt: m.CreatedAt,
	}
	if m.ExpiresAt != nil {
		k.ExpiresAt = *m.ExpiresAt
	}
	return k, nil
}

func (r *Repository) SaveKey(ctx context.Context, db *gorm.DB, k *auth.IdempotencyKey) error {
	return db.WithContext(ctx).Model(&IdempotencyKeyModel{}).
		Where("key = ?", k.Key).
		Update("response", k.Response).Error
}

func (r *Repository) CreateOutbox(ctx context.Context, db *gorm.DB, e *auth.OutboxEvent) error {
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		return err
	}
	return db.WithContext(ctx).Create(&OutboxModel{
		ID:          e.ID,
		Payload:     string(payload),
		Status:      e.Status,
		Retries:     e.Retries,
		MaxRetries:  e.MaxRetries,
		NextRetryAt: e.NextRetryAt,
		LastError:   e.LastError,
	}).Error
}

// MarkOutboxDoneByAuthID — khớp TS: update({ payload: { authId } }, { status: 'DONE' }).
// TS không giới hạn status; Go cũng không giới hạn để giữ hành vi (fast path luôn
// gọi sau khi tạo outbox mới PENDING).
func (r *Repository) MarkOutboxDoneByAuthID(ctx context.Context, db *gorm.DB, authID int64) error {
	return db.WithContext(ctx).Model(&OutboxModel{}).
		Where("payload->>'authId' = ?", authID).
		Updates(map[string]any{"status": auth.OutboxDone, "updatedAt": time.Now()}).Error
}

func (r *Repository) UpdateOutbox(ctx context.Context, db *gorm.DB, e *auth.OutboxEvent) error {
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		return err
	}
	return db.WithContext(ctx).Model(&OutboxModel{}).Where("id = ?", e.ID).Updates(map[string]any{
		"payload":     string(payload),
		"status":      e.Status,
		"retries":     e.Retries,
		"maxRetries":  e.MaxRetries,
		"nextRetryAt": e.NextRetryAt,
		"lastError":   e.LastError,
		"updatedAt":   time.Now(),
	}).Error
}

// ClaimNextOutbox — optimistic lock giống TS pollOutbox: lấy PENDING có
// nextRetryAt <= now (ASC, take 20), rồi UPDATE status='PROCESSING' WHERE id
// AND status='PENDING'; RowsAffected == 0 thì bỏ qua (instance khác đã claim).
func (r *Repository) ClaimNextOutbox(ctx context.Context, db *gorm.DB, max int) (*auth.OutboxEvent, bool, error) {
	var ms []OutboxModel
	if err := db.WithContext(ctx).
		Where("status = ? AND \"nextRetryAt\" <= ?", auth.OutboxPending, time.Now()).
		Order("\"createdAt\" ASC").Limit(max).Find(&ms).Error; err != nil {
		return nil, false, err
	}
	for i := range ms {
		res := db.WithContext(ctx).Model(&OutboxModel{}).
			Where("id = ? AND status = ?", ms[i].ID, auth.OutboxPending).
			Updates(map[string]any{"status": auth.OutboxProcessing, "updatedAt": time.Now()})
		if res.Error != nil {
			return nil, false, res.Error
		}
		if res.RowsAffected == 0 {
			continue
		}
		return toOutbox(&ms[i]), true, nil
	}
	return nil, false, nil
}

func toOutbox(m *OutboxModel) *auth.OutboxEvent {
	var p auth.RegisterPayload
	_ = json.Unmarshal([]byte(m.Payload), &p)
	return &auth.OutboxEvent{
		ID:          m.ID,
		Payload:     p,
		Status:      auth.OutboxProcessing,
		Retries:     m.Retries,
		MaxRetries:  m.MaxRetries,
		NextRetryAt: m.NextRetryAt,
		LastError:   m.LastError,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func (r *Repository) RecoverStuckProcessing(ctx context.Context, db *gorm.DB, stuckBefore time.Time) error {
	return db.WithContext(ctx).Model(&OutboxModel{}).
		Where("status = ? AND \"updatedAt\" <= ?", auth.OutboxProcessing, stuckBefore).
		Updates(map[string]any{"status": auth.OutboxPending, "updatedAt": time.Now()}).Error
}

// Open mở GORM Postgres + AutoMigrate (khớp TS synchronize: true).
func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&UserModel{}, &IdempotencyKeyModel{}, &OutboxModel{}); err != nil {
		return nil, err
	}
	return db, nil
}
