package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/DANG-PH/game-data-service-go/internal/gamedata"

	"gorm.io/gorm"
)

// DB models — chỉ sống trong package postgres. Domain model (gamedata.*) sạch,
// không biết gì về GORM. Tên bảng giữ nguyên bản TS (@Entity) để không phá schema.

// map_base: id int AUTO_INCREMENT, ten varchar(50) UNIQUE
type MapBaseModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	Name      string    `gorm:"column:name"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (MapBaseModel) TableName() string { return "map_bases" }

// npc_base: id, ten varchar(50) UNIQUE, loai enum('NGUOI','CAYDAU','RUONGDO','DUIGA')
type NpcBaseModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	Name      string    `gorm:"column:name"`
	Type      string    `gorm:"column:type"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (NpcBaseModel) TableName() string { return "npc_bases" }

// npc_spawn: id, x float, y float, is_active tinyint, npc_base_id FK nullable,
// map_id FK nullable
type NpcSpawnModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	X         float32   `gorm:"column:x"`
	Y         float32   `gorm:"column:y"`
	IsActive  bool      `gorm:"column:is_active"`
	NpcBaseID *int32    `gorm:"column:npc_base_id"`
	MapID     *int32    `gorm:"column:map_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (NpcSpawnModel) TableName() string { return "npc_spawns" }

// item_base: id, ten varchar(100) UNIQUE, ma varchar(50) UNIQUE
type ItemBaseModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	Name      string    `gorm:"column:name"`
	Code      string    `gorm:"column:code"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (ItemBaseModel) TableName() string { return "item_bases" }

// npc_shop_item: id, gia int, loaiTien enum('VANG','NGOC'),
// tab enum('AO_QUAN','PHU_KIEN','DAC_BIET'), is_active tinyint,
// npc_base_id / item_base_id FK nullable, start_at / end_at timestamp nullable
type NpcShopItemModel struct {
	ID          int32      `gorm:"primaryKey;autoIncrement;column:id"`
	Price       int64      `gorm:"column:price"`
	CurrencyType string    `gorm:"column:currency_type"`
	Tab         string     `gorm:"column:tab"`
	IsActive    bool       `gorm:"column:is_active"`
	NpcBaseID   *int32     `gorm:"column:npc_base_id"`
	ItemBaseID  *int32     `gorm:"column:item_base_id"`
	StartAt     *time.Time `gorm:"column:start_at"`
	EndAt       *time.Time `gorm:"column:end_at"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (NpcShopItemModel) TableName() string { return "npc_shop_items" }

// music: id, name, file_url, status_code int (0 unspecified, 1 PROCESSING,
// 2 ACTIVE, 3 INACTIVE, 4 FAILED, -1), hash UNIQUE. Cột status_code thay
// cho status chuỗi số '0'..'4' của bản MySQL cũ (migration chuyển kiểu).
type MusicModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	Name      string    `gorm:"column:name"`
	FileURL   string    `gorm:"column:file_url"`
	Status    int32     `gorm:"column:status_code;not null;default:1;check:chk_musics_status_code,status_code IN (0,1,2,3,4,-1)"`
	Hash      string    `gorm:"column:hash"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (MusicModel) TableName() string { return "musics" }

// Hàng join tạm cho shop/spawn: chứa cả cột của bảng chính lẫn cột join.
type shopJoinRow struct {
	ID         int32
	NpcBaseID  *int32
	ItemBaseID *int32
	Price        int64
	CurrencyType   string
	Tab        string
	IsActive   bool
	StartAt    *time.Time
	EndAt      *time.Time
	NpcName     string
	ItemName    string
	ItemCode     string
}

type spawnJoinRow struct {
	ID        int32
	NpcBaseID *int32
	MapID     *int32
	X         float32
	Y         float32
	IsActive  bool
	NpcName    string
	NpcType   string
	MapName    string
}

func ptr(v int32) *int32 {
	p := v
	return &p
}

func orZero(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}

func toMillis(t *time.Time) *int64 {
	if t == nil {
		return nil
	}
	v := t.UnixMilli()
	return &v
}

func fromMillis(ms *int64) *time.Time {
	if ms == nil {
		return nil
	}
	t := time.UnixMilli(*ms).Local()
	return &t
}

// Migrate tạo bảng theo @Entity TS (thay TypeORM synchronize: true).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&MapBaseModel{}, &NpcBaseModel{}, &NpcSpawnModel{}, &ItemBaseModel{}, &NpcShopItemModel{}, &MusicModel{})
}

// Repository implement gamedata.Repository.
type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// --- Map base ---

func (r *Repository) ListMaps(ctx context.Context) ([]gamedata.MapBase, error) {
	var rows []MapBaseModel
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]gamedata.MapBase, 0, len(rows))
	for _, m := range rows {
		out = append(out, gamedata.MapBase{ID: m.ID, Name: m.Name})
	}
	return out, nil
}

func (r *Repository) FindMapByID(ctx context.Context, id int32) (*gamedata.MapBase, error) {
	var m MapBaseModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.MapBase{ID: m.ID, Name: m.Name}, nil
}

func (r *Repository) FindMapByName(ctx context.Context, Name string) (*gamedata.MapBase, error) {
	var m MapBaseModel
	err := r.db.WithContext(ctx).Where("name = ?", Name).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.MapBase{ID: m.ID, Name: m.Name}, nil
}

func (r *Repository) SaveMap(ctx context.Context, m *gamedata.MapBase) error {
	row := MapBaseModel{Name: m.Name}
	if m.ID == 0 {
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
	} else {
		row.ID = m.ID
		if err := r.db.WithContext(ctx).Model(&MapBaseModel{}).Where("id = ?", m.ID).Update("name", m.Name).Error; err != nil {
			return err
		}
	}
	m.ID = row.ID
	return nil
}

func (r *Repository) DeleteMap(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Delete(&MapBaseModel{}, id).Error
}

func (r *Repository) SpawnsOfMap(ctx context.Context, mapID int32) ([]gamedata.NpcSpawn, error) {
	var rows []spawnJoinRow
	err := r.db.WithContext(ctx).
		Table("npc_spawns AS s").
		Select(`s.id, s.npc_base_id, s.map_id, s.x, s.y, s.is_active, nb.name AS npc_name, nb.type AS npc_type, mb.name AS map_name`).
		Joins("LEFT JOIN npc_bases nb ON nb.id = s.npc_base_id").
		Joins("LEFT JOIN map_bases mb ON mb.id = s.map_id").
		Where("s.map_id = ?", mapID).
		Order("s.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]gamedata.NpcSpawn, 0, len(rows))
	for _, row := range rows {
		out = append(out, gamedata.NpcSpawn{
			ID: row.ID, NpcBaseID: orZero(row.NpcBaseID), NpcName: row.NpcName, NpcType: row.NpcType,
			MapID: orZero(row.MapID), MapName: row.MapName, X: row.X, Y: row.Y, IsActive: row.IsActive,
		})
	}
	return out, nil
}

func (r *Repository) OfflineSpawnsOfMap(ctx context.Context, mapID int32) ([]gamedata.MapNpcOffline, error) {
	var rows []struct {
		ID     int32
		NpcID  int32
		Name   string
		Head   int32
		Body   int32
		Leg    int32
		Avatar int32
		MapID  int32
		X      int32
		Y      int32
	}
	err := r.db.WithContext(ctx).
		Table("map_npc_spawns AS s").
		Select(`s.id, s.npc_id, n.name, n.head, n.body, n.leg, n.avatar, s.map_id, s.x, s.y`).
		Joins("LEFT JOIN map_npcs n ON n.id = s.npc_id").
		Where("s.map_id = ?", mapID).
		Order("s.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]gamedata.MapNpcOffline, 0, len(rows))
	for _, row := range rows {
		out = append(out, gamedata.MapNpcOffline{
			ID: row.ID, NpcID: row.NpcID, Name: row.Name,
			Head: row.Head, Body: row.Body, Leg: row.Leg, Avatar: row.Avatar,
			MapID: row.MapID, X: float32(row.X), Y: float32(row.Y),
		})
	}
	return out, nil
}

func (r *Repository) WaypointsOfMap(ctx context.Context, mapID int32) ([]gamedata.MapWaypoint, error) {
	var rows []struct {
		ID        int64
		MapID     int32
		Name      string
		MinX      int32
		MinY      int32
		MaxX      int32
		MaxY      int32
		IsEnter   bool
		IsOffline bool
		GoMap     int32
		GoX       int32
		GoY       int32
	}
	err := r.db.WithContext(ctx).
		Table("map_waypoints").
		Select(`id, map_id, name, min_x, min_y, max_x, max_y, is_enter, is_offline, go_map, go_x, go_y`).
		Where("map_id = ?", mapID).
		Order("id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]gamedata.MapWaypoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, gamedata.MapWaypoint{
			ID: row.ID, MapID: row.MapID, Name: row.Name,
			MinX: row.MinX, MinY: row.MinY, MaxX: row.MaxX, MaxY: row.MaxY,
			IsEnter: row.IsEnter, IsOffline: row.IsOffline,
			GoMap: row.GoMap, GoX: row.GoX, GoY: row.GoY,
		})
	}
	return out, nil
}

func (r *Repository) MobsOfMap(ctx context.Context, mapID int32) ([]gamedata.MapMobSpawn, error) {
	var rows []struct {
		ID          int64
		MapID       int32
		MobTemplate int32
		Level       int32
		HP          int32
		X           int32
		Y           int32
		Type        int32
		RangeMove   int32
		Speed       int32
	}
	err := r.db.WithContext(ctx).
		Table("map_mob_spawns").
		Select(`map_mob_spawns.id, map_mob_spawns.map_id, map_mob_spawns.mob_template, map_mob_spawns.level, map_mob_spawns.hp, map_mob_spawns.x, map_mob_spawns.y, COALESCE(mob_templates.type, 1) AS type, COALESCE(mob_templates.range_move, 33) AS range_move, COALESCE(mob_templates.speed, 1) AS speed`).
		Joins("LEFT JOIN mob_templates ON mob_templates.id = map_mob_spawns.mob_template").
		Where("map_mob_spawns.map_id = ?", mapID).
		Order("map_mob_spawns.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]gamedata.MapMobSpawn, 0, len(rows))
	for _, row := range rows {
		out = append(out, gamedata.MapMobSpawn{
			ID: row.ID, MapID: row.MapID, MobTemplate: row.MobTemplate,
			Level: row.Level, HP: row.HP, X: row.X, Y: row.Y,
			Type: row.Type, RangeMove: row.RangeMove, Speed: row.Speed,
		})
	}
	return out, nil
}

// --- Npc base ---

func (r *Repository) ListNpcBases(ctx context.Context) ([]gamedata.NpcBase, error) {
	var rows []NpcBaseModel
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]gamedata.NpcBase, 0, len(rows))
	for _, n := range rows {
		out = append(out, gamedata.NpcBase{ID: n.ID, Name: n.Name, Type: n.Type})
	}
	return out, nil
}

func (r *Repository) FindNpcBaseByID(ctx context.Context, id int32) (*gamedata.NpcBase, error) {
	var n NpcBaseModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&n).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.NpcBase{ID: n.ID, Name: n.Name, Type: n.Type}, nil
}

func (r *Repository) FindNpcBaseByName(ctx context.Context, Name string) (*gamedata.NpcBase, error) {
	var n NpcBaseModel
	err := r.db.WithContext(ctx).Where("name = ?", Name).First(&n).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.NpcBase{ID: n.ID, Name: n.Name, Type: n.Type}, nil
}

func (r *Repository) SaveNpcBase(ctx context.Context, n *gamedata.NpcBase) error {
	if n.ID == 0 {
		row := NpcBaseModel{Name: n.Name, Type: n.Type}
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
		n.ID = row.ID
		return nil
	}
	return r.db.WithContext(ctx).Model(&NpcBaseModel{}).Where("id = ?", n.ID).
		Updates(map[string]interface{}{"name": n.Name, "type": n.Type}).Error
}

func (r *Repository) DeleteNpcBase(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Delete(&NpcBaseModel{}, id).Error
}

// --- Npc spawn ---

func (r *Repository) SaveNpcSpawn(ctx context.Context, s *gamedata.NpcSpawn) error {
	if s.ID == 0 {
		row := NpcSpawnModel{X: s.X, Y: s.Y, IsActive: s.IsActive, NpcBaseID: ptr(s.NpcBaseID), MapID: ptr(s.MapID)}
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
		s.ID = row.ID
		return nil
	}
	// Chỉ cập nhật x/y/is_active/map_id. TenNPC/LoaiNPC là dữ liệu join,
	// không lưu vào npc_spawn; bản TS cũng không lưu lại hai trường này.
	return r.db.WithContext(ctx).Model(&NpcSpawnModel{}).Where("id = ?", s.ID).
		Updates(map[string]interface{}{"x": s.X, "y": s.Y, "is_active": s.IsActive, "map_id": ptr(s.MapID)}).Error
}

func (r *Repository) FindNpcSpawnByID(ctx context.Context, id int32) (*gamedata.NpcSpawn, error) {
	var rows []spawnJoinRow
	err := r.db.WithContext(ctx).
		Table("npc_spawns AS s").
		Select(`s.id, s.npc_base_id, s.map_id, s.x, s.y, s.is_active, nb.name AS npc_name, nb.type AS npc_type, mb.name AS map_name`).
		Joins("LEFT JOIN npc_bases nb ON nb.id = s.npc_base_id").
		Joins("LEFT JOIN map_bases mb ON mb.id = s.map_id").
		Where("s.id = ?", id).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	row := rows[0]
	return &gamedata.NpcSpawn{
		ID: row.ID, NpcBaseID: orZero(row.NpcBaseID), NpcName: row.NpcName, NpcType: row.NpcType,
		MapID: orZero(row.MapID), MapName: row.MapName, X: row.X, Y: row.Y, IsActive: row.IsActive,
	}, nil
}

func (r *Repository) DeleteNpcSpawn(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Delete(&NpcSpawnModel{}, id).Error
}

// --- Item base ---

func (r *Repository) ListItemBases(ctx context.Context) ([]gamedata.ItemBase, error) {
	var rows []ItemBaseModel
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]gamedata.ItemBase, 0, len(rows))
	for _, it := range rows {
		out = append(out, gamedata.ItemBase{ID: it.ID, Name: it.Name, Code: it.Code})
	}
	return out, nil
}

func (r *Repository) FindItemBaseByID(ctx context.Context, id int32) (*gamedata.ItemBase, error) {
	var it ItemBaseModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&it).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.ItemBase{ID: it.ID, Name: it.Name, Code: it.Code}, nil
}

func (r *Repository) FindItemBaseByName(ctx context.Context, Name string) (*gamedata.ItemBase, error) {
	var it ItemBaseModel
	err := r.db.WithContext(ctx).Where("name = ?", Name).First(&it).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.ItemBase{ID: it.ID, Name: it.Name, Code: it.Code}, nil
}

func (r *Repository) FindItemBaseByCode(ctx context.Context, Code string) (*gamedata.ItemBase, error) {
	var it ItemBaseModel
	err := r.db.WithContext(ctx).Where("code = ?", Code).First(&it).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.ItemBase{ID: it.ID, Name: it.Name, Code: it.Code}, nil
}

func (r *Repository) SaveItemBase(ctx context.Context, it *gamedata.ItemBase) error {
	if it.ID == 0 {
		row := ItemBaseModel{Name: it.Name, Code: it.Code}
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
		it.ID = row.ID
		return nil
	}
	return r.db.WithContext(ctx).Model(&ItemBaseModel{}).Where("id = ?", it.ID).
		Updates(map[string]interface{}{"name": it.Name, "code": it.Code}).Error
}

func (r *Repository) DeleteItemBase(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Delete(&ItemBaseModel{}, id).Error
}

// --- Npc shop item ---

func (r *Repository) ShopItemsOfNpc(ctx context.Context, npcBaseID int32) ([]gamedata.NpcShopItem, error) {
	now := time.Now()
	var rows []shopJoinRow
	err := r.db.WithContext(ctx).
		Table("npc_shop_items AS s").
		Select(`s.id, s.npc_base_id, s.item_base_id, s.price, s.currency_type, s.tab, s.is_active, s.start_at, s.end_at, nb.name AS npc_name, ib.name AS item_name, ib.code AS item_code`).
		Joins("LEFT JOIN npc_bases nb ON nb.id = s.npc_base_id").
		Joins("LEFT JOIN item_bases ib ON ib.id = s.item_base_id").
		Where("s.npc_base_id = ?", npcBaseID).
		Where("s.is_active = ?", true).
		Where("(s.start_at IS NULL OR s.start_at <= ?)", now).
		Where("(s.end_at IS NULL OR s.end_at >= ?)", now).
		Order("s.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]gamedata.NpcShopItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, shopRowToDomain(row))
	}
	return out, nil
}

func (r *Repository) FindShopItemByID(ctx context.Context, id int32) (*gamedata.NpcShopItem, error) {
	var rows []shopJoinRow
	err := r.db.WithContext(ctx).
		Table("npc_shop_items AS s").
		Select(`s.id, s.npc_base_id, s.item_base_id, s.price, s.currency_type, s.tab, s.is_active, s.start_at, s.end_at, nb.name AS npc_name, ib.name AS item_name, ib.code AS item_code`).
		Joins("LEFT JOIN npc_bases nb ON nb.id = s.npc_base_id").
		Joins("LEFT JOIN item_bases ib ON ib.id = s.item_base_id").
		Where("s.id = ?", id).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	d := shopRowToDomain(rows[0])
	return &d, nil
}

func shopRowToDomain(row shopJoinRow) gamedata.NpcShopItem {
	return gamedata.NpcShopItem{
		ID: row.ID, NpcBaseID: orZero(row.NpcBaseID), NpcName: row.NpcName,
		ItemBaseID: orZero(row.ItemBaseID), ItemName: row.ItemName, ItemCode: row.ItemCode,
		Price: row.Price, CurrencyType: row.CurrencyType, Tab: row.Tab, IsActive: row.IsActive,
		StartAt: toMillis(row.StartAt), EndAt: toMillis(row.EndAt),
	}
}

func (r *Repository) SaveShopItem(ctx context.Context, it *gamedata.NpcShopItem) error {
	if it.ID == 0 {
		row := NpcShopItemModel{
			Price: it.Price, CurrencyType: it.CurrencyType, Tab: it.Tab, IsActive: it.IsActive,
			NpcBaseID: ptr(it.NpcBaseID), ItemBaseID: ptr(it.ItemBaseID),
			StartAt: fromMillis(it.StartAt), EndAt: fromMillis(it.EndAt),
		}
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
		it.ID = row.ID
		return nil
	}
	return r.db.WithContext(ctx).Model(&NpcShopItemModel{}).Where("id = ?", it.ID).
		Updates(map[string]interface{}{
			"npc_base_id": it.NpcBaseID, "item_base_id": it.ItemBaseID,
			"price": it.Price, "currency_type": it.CurrencyType, "tab": it.Tab, "is_active": it.IsActive,
			"start_at": fromMillis(it.StartAt), "end_at": fromMillis(it.EndAt),
		}).Error
}

func (r *Repository) DeleteShopItem(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Delete(&NpcShopItemModel{}, id).Error
}

// --- Music ---

func (r *Repository) ListMusic(ctx context.Context) ([]gamedata.Music, error) {
	var rows []MusicModel
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]gamedata.Music, 0, len(rows))
	for _, m := range rows {
		out = append(out, gamedata.Music{ID: m.ID, Name: m.Name, FileURL: m.FileURL, Hash: m.Hash, Status: m.Status})
	}
	return out, nil
}

func (r *Repository) FindMusicByID(ctx context.Context, id int32) (*gamedata.Music, error) {
	var m MusicModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.Music{ID: m.ID, Name: m.Name, FileURL: m.FileURL, Hash: m.Hash, Status: m.Status}, nil
}

func (r *Repository) FindMusicByName(ctx context.Context, name string) (*gamedata.Music, error) {
	var m MusicModel
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.Music{ID: m.ID, Name: m.Name, FileURL: m.FileURL, Hash: m.Hash, Status: m.Status}, nil
}

func (r *Repository) FindMusicByHash(ctx context.Context, hash string) (*gamedata.Music, error) {
	var m MusicModel
	err := r.db.WithContext(ctx).Where("hash = ?", hash).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.Music{ID: m.ID, Name: m.Name, FileURL: m.FileURL, Hash: m.Hash, Status: m.Status}, nil
}

func (r *Repository) SaveMusic(ctx context.Context, m *gamedata.Music) error {
	if m.ID == 0 {
		row := MusicModel{Name: m.Name, FileURL: m.FileURL, Status: m.Status, Hash: m.Hash}
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
		m.ID = row.ID
		return nil
	}
	return r.db.WithContext(ctx).Model(&MusicModel{}).Where("id = ?", m.ID).
		Updates(map[string]interface{}{"name": m.Name, "file_url": m.FileURL, "hash": m.Hash, "status_code": m.Status}).Error
}
