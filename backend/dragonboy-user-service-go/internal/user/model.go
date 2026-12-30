package user

import "time"

// Model là domain layer — không có DB tag, không biết GORM/proto.
// Mapping qua/lại nằm ở postgres/repository.go (DB) và proto.go (gRPC).

// User là aggregate gốc, gắn stats/position/items khi relation được load
// (khớp cách TS dùng relations: [...] theo từng use case).
type User struct {
	ID        int64
	AuthID    int32
	GameName  string
	AvatarURL string
	CreatedAt time.Time
	UpdatedAt time.Time
	Stats     *GameStats
	Position  *Position
	Items     []*WebItem
}

type GameStats struct {
	ID                  int64
	Vang                int64
	Ngoc                int64
	SucManh             int64
	VangNapTuWeb        int64
	NgocNapTuWeb        int64
	DaVaoTaiKhoanLanDau bool
	CoDeTu              bool
	UserID              int64
}

type Position struct {
	ID         int64
	X          float64
	Y          float64
	MapHienTai string
	UserID     int64
}

type WebItem struct {
	ID        int64
	ItemID    int64
	Price     int64
	UserID    int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TopEntry là 1 dòng leaderboard (map từ UserBxh trong proto).
type TopEntry struct {
	Vang     int64
	Ngoc     int64
	SucManh  int64
	GameName string
	Avatar   string
}

// Outbox payloads — khớp JSON TS ghi vào cột payload của 2 outbox table.
type CreatePayPayload struct {
	UserID int32 `json:"userId"`
}

type BuyItemPayload struct {
	UserID         int32  `json:"userId"`
	Amount         int64  `json:"amount"`
	IdempotencyKey string `json:"idempotencyKey"`
}

type CreatePayOutbox struct {
	ID          string
	Payload     CreatePayPayload
	Status      string
	Retries     int
	NextRetryAt time.Time
	LastError   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type BuyItemOutbox struct {
	ID          int64
	Payload     BuyItemPayload
	Status      string
	Retries     int
	NextRetryAt time.Time
	LastError   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
