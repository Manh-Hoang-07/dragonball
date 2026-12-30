package auth

import "time"

// Domain model — không có DB/proto tag. Mapping nằm ở postgres/ (GORM) và proto.go (gRPC).

// User khớp @Entity('auth') trong auth.entity.ts.
// Lưu ý: pg dump pg_2026-09-17 không có bảng auth; schema fallback từ TS entity
// (TypeORM synchronize: true). Cần verify với DB thật khi deploy.
type User struct {
	ID           int64
	Username     string
	Email        string
	Realname     string
	IsBanned        bool
	Role         string // default 'USER'
	TokenVersion int64  // default 0
	Password     string // nullable; bcrypt hash
	AvatarURL    string // default avatar gstatic (khớp TS)
	Type         int    // 0 = login thường, 1 = login Google
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

const (
	RoleUser    = "USER"
	RoleAdmin   = "ADMIN"
	RolePartner = "PARTNER"

	TypeNormal = 0
	TypeGoogle = 1

	DefaultAvatarURL = "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcQ_kwJh8vqmnSIbpOpY3sAGdIP4B7gEUnnYrQ&s"
)

// IdempotencyKey khớp @Entity('idempotency_keys').
// Response lưu dạng JSON (TS: cột type json, nullable) — Go dùng []byte json.RawMessage.
type IdempotencyKey struct {
	Key       string
	Response  []byte // nil = chưa xử lý xong
	CreatedAt time.Time
	ExpiresAt time.Time
}

// RegisterPayload — JSON trong cột payload của register_outboxes.
// TS: RegisterPayload extends RegisterRequest + sagaId + authId (sagaId không bao giờ
// được set trong code hiện tại, giữ để tương thích payload cũ).
type RegisterPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Realname string `json:"realname"`
	GameName string `json:"gameName"`
	SagaID   string `json:"sagaId,omitempty"`
	AuthID   int64  `json:"authId"`
}

// OutboxStatus — giá trị cột status (TS default 'PENDING').
const (
	OutboxPending    = "PENDING"
	OutboxProcessing = "PROCESSING"
	OutboxDone       = "DONE"
	OutboxFailed     = "FAILED"
)

// OutboxEvent — bảng register_outboxes (cũ: @Entity('register_outbox')).
// TS: @PrimaryGeneratedColumn('uuid') -> Go dùng string uuid; retries default 0, maxRetries default 3.
type OutboxEvent struct {
	ID          string
	Payload     RegisterPayload
	Status      string
	Retries     int
	MaxRetries  int
	NextRetryAt time.Time
	LastError   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// GooglePayload là subset của google-auth-library TokenPayload mà TS dùng.
type GooglePayload struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Sub           string `json:"sub"`
}
