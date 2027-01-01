package gamedata

import (
	"context"
	"errors"
	"time"
)

// Sentinel errors để handler map sang đúng mã gRPC như bản TS.
// Tách riêng để service không cần biết gì về gRPC status code.
var (
	ErrNotFound     = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrInvalidArgument   = errors.New("invalid argument")
)

// NotFoundError giữ thông điệp tiếng Việt của bản TS (vd `Map id=3 không tồn tại`).
type NotFoundError struct{ Msg string }

func (e *NotFoundError) Error() string { return e.Msg }

func (e *NotFoundError) Is(target error) bool { return target == ErrNotFound }

type AlreadyExistsError struct{ Msg string }

func (e *AlreadyExistsError) Error() string { return e.Msg }

func (e *AlreadyExistsError) Is(target error) bool { return target == ErrAlreadyExists }

type InvalidArgumentError struct{ Msg string }

func (e *InvalidArgumentError) Error() string { return e.Msg }

func (e *InvalidArgumentError) Is(target error) bool { return target == ErrInvalidArgument }

// MusicStatus — giá trị số khớp enum MusicStatus trong proto
// (0 unspecified, 1 PROCESSING, 2 ACTIVE, 3 INACTIVE, 4 FAILED).
// Cột DB là enum('0','1','2','3','4','-1') nên GORM lưu int32 là đúng.
const (
	MusicStatusUnspecified = int32(0)
	MusicStatusProcessing  = int32(1)
	MusicStatusActive      = int32(2)
	MusicStatusInactive    = int32(3)
	MusicStatusFailed      = int32(4)
)

// Service là contract của business logic layer.
// Handler depend vào interface này, không depend trực tiếp vào implementation.
type Service interface {
	// Map base
	ListMaps(ctx context.Context) ([]MapBase, error)
	CreateMap(ctx context.Context, Name string) (*MapBase, error)
	UpdateMap(ctx context.Context, id int32, Name string) (*MapBase, error)
	DeleteMap(ctx context.Context, id int32) error
	GetNpcTheoMap(ctx context.Context, mapID int32) ([]NpcSpawn, error)
	// GetOfflineNpcsTheoMap trả về spawn offline (map_npc_spawns) với
	// head/body/leg/avatar. Lỗi đọc bảng (chưa migration/seed) → trả
	// danh sách rỗng thay vì fail: client vẫn dùng được legacy npc.
	GetOfflineNpcsTheoMap(ctx context.Context, mapID int32) ([]MapNpcOffline, error)
	// GetWaypointsTheoMap: bang chua ton tai/chua seed -> danh sach rong.
	GetWaypointsTheoMap(ctx context.Context, mapID int32) ([]MapWaypoint, error)
	// GetMobsTheoMap: bang chua ton tai/chua seed -> danh sach rong (Dot E).
	GetMobsTheoMap(ctx context.Context, mapID int32) ([]MapMobSpawn, error)

	// Npc base
	ListNpcBases(ctx context.Context) ([]NpcBase, error)
	CreateNpcBase(ctx context.Context, Name, Type string) (*NpcBase, error)
	UpdateNpcBase(ctx context.Context, id int32, Name, Type string) (*NpcBase, error)
	DeleteNpcBase(ctx context.Context, id int32) error

	// Npc spawn
	CreateNpcSpawn(ctx context.Context, npcBaseID, mapID int32, x, y float32, isActive bool) (*NpcSpawn, error)
	UpdateNpcSpawn(ctx context.Context, id, mapID int32, x, y float32, isActive bool) (*NpcSpawn, error)
	DeleteNpcSpawn(ctx context.Context, id int32) error

	// Item base
	ListItemBases(ctx context.Context) ([]ItemBase, error)
	CreateItemBase(ctx context.Context, Name, Code string) (*ItemBase, error)
	UpdateItemBase(ctx context.Context, id int32, Name, Code string) (*ItemBase, error)
	DeleteItemBase(ctx context.Context, id int32) error

	// Npc shop item
	GetShopTheoNpc(ctx context.Context, npcBaseID int32) ([]NpcShopItem, error)
	CreateShopItem(ctx context.Context, it NpcShopItem) (*NpcShopItem, error)
	UpdateShopItem(ctx context.Context, patch ShopItemPatch) (*NpcShopItem, error)
	DeleteShopItem(ctx context.Context, id int32) (int32, error)

	// Music
	ListMusic(ctx context.Context) ([]Music, error)
	CreateMusic(ctx context.Context, name, fileURL, hash string) (*Music, error)
	UpdateMusic(ctx context.Context, patch MusicPatch) (*Music, error)
	DeleteMusic(ctx context.Context, id int32) error
}

// ShopItemPatch: nil = client không gửi field (partial update như bản TS).
type ShopItemPatch struct {
	ID         int32
	ItemBaseID *int32
	Price        *int64
	CurrencyType   *string
	Tab        *string
	IsActive   *bool
	// StartAt/EndAt dùng **int64 để phân biệt 3 trạng thái:
	// nil = không đổi, *nil = xóa về NULL, *v = đặt giá trị.
	StartAt **int64
	EndAt   **int64
}

// MusicPatch: nil = không gửi field (proto optional).
type MusicPatch struct {
	ID      int32
	Name    *string
	FileURL *string
	Hash    *string
	Status  *int32
}

// validateTimeRange mirror validateTimeRange của bản TS:
// end_at phải lớn hơn start_at (bằng nhau cũng bị từ chối).
func validateTimeRange(startAt, endAt *int64) error {
	if startAt != nil && endAt != nil && *endAt <= *startAt {
		return &InvalidArgumentError{Msg: "end_at phải lớn hơn start_at"}
	}
	return nil
}

// millisToTime convert epoch millis từ proto sang time.Time lưu DB.
func millisToTime(ms int64) time.Time {
	return time.UnixMilli(ms)
}

// timeToMillis convert time.Time từ DB sang epoch millis cho proto.
func timeToMillis(t time.Time) int64 {
	return t.UnixMilli()
}
