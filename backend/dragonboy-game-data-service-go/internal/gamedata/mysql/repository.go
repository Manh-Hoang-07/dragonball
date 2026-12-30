package mysql

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/DANG-PH/game-data-service-go/internal/gamedata"

	"gorm.io/gorm"
)

// DB models — chỉ sống trong package mysql. Domain model (gamedata.*) sạch,
// không biết gì về GORM. Tên bảng giữ nguyên bản TS (@Entity) để không phá schema.

// map_base: id int AUTO_INCREMENT, ten varchar(50) UNIQUE
type MapBaseModel struct {
	ID  int32  `gorm:"primaryKey;autoIncrement;column:id"`
	Ten string `gorm:"column:ten"`
}

func (MapBaseModel) TableName() string { return "map_base" }

// npc_base: id, ten varchar(50) UNIQUE, loai enum('NGUOI','CAYDAU','RUONGDO','DUIGA')
type NpcBaseModel struct {
	ID   int32  `gorm:"primaryKey;autoIncrement;column:id"`
	Ten  string `gorm:"column:ten"`
	Loai string `gorm:"column:loai"`
}

func (NpcBaseModel) TableName() string { return "npc_base" }

// npc_spawn: id, x float, y float, is_active tinyint, npc_base_id FK nullable,
// map_id FK nullable
type NpcSpawnModel struct {
	ID        int32   `gorm:"primaryKey;autoIncrement;column:id"`
	X         float32 `gorm:"column:x"`
	Y         float32 `gorm:"column:y"`
	IsActive  bool    `gorm:"column:is_active"`
	NpcBaseID *int32  `gorm:"column:npc_base_id"`
	MapID     *int32  `gorm:"column:map_id"`
}

func (NpcSpawnModel) TableName() string { return "npc_spawn" }

// item_base: id, ten varchar(100) UNIQUE, ma varchar(50) UNIQUE
type ItemBaseModel struct {
	ID  int32  `gorm:"primaryKey;autoIncrement;column:id"`
	Ten string `gorm:"column:ten"`
	Ma  string `gorm:"column:ma"`
}

func (ItemBaseModel) TableName() string { return "item_base" }

// npc_shop_item: id, gia int, loaiTien enum('VANG','NGOC'),
// tab enum('AO_QUAN','PHU_KIEN','DAC_BIET'), is_active tinyint,
// npc_base_id / item_base_id FK nullable, start_at / end_at timestamp nullable
type NpcShopItemModel struct {
	ID         int32      `gorm:"primaryKey;autoIncrement;column:id"`
	Gia        int64      `gorm:"column:gia"`
	LoaiTien   string     `gorm:"column:loaiTien"`
	Tab        string     `gorm:"column:tab"`
	IsActive   bool       `gorm:"column:is_active"`
	NpcBaseID  *int32     `gorm:"column:npc_base_id"`
	ItemBaseID *int32     `gorm:"column:item_base_id"`
	StartAt    *time.Time `gorm:"column:start_at"`
	EndAt      *time.Time `gorm:"column:end_at"`
}

func (NpcShopItemModel) TableName() string { return "npc_shop_item" }

// music: id, name varchar(255), fileUrl varchar(255),
// status enum('0','1','2','3','4','-1') DEFAULT '1', hash varchar(32) UNIQUE.
// Lưu status dưới dạng chuỗi số để không lệch index enum của MySQL.
type MusicModel struct {
	ID      int32  `gorm:"primaryKey;autoIncrement;column:id"`
	Name    string `gorm:"column:name"`
	FileURL string `gorm:"column:fileUrl"`
	Status  string `gorm:"column:status"`
	Hash    string `gorm:"column:hash"`
}

func (MusicModel) TableName() string { return "music" }

// Hàng join tạm cho shop/spawn: chứa cả cột của bảng chính lẫn cột join.
type shopJoinRow struct {
	ID         int32
	NpcBaseID  *int32
	ItemBaseID *int32
	Gia        int64
	LoaiTien   string
	Tab        string
	IsActive   bool
	StartAt    *time.Time
	EndAt      *time.Time
	TenNPC     string
	TenItem    string
	MaItem     string
}

type spawnJoinRow struct {
	ID        int32
	NpcBaseID *int32
	MapID     *int32
	X         float32
	Y         float32
	IsActive  bool
	TenNPC    string
	LoaiNPC   string
	TenMap    string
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

func parseMusicStatus(s string) int32 {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return int32(n)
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
		out = append(out, gamedata.MapBase{ID: m.ID, Ten: m.Ten})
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
	return &gamedata.MapBase{ID: m.ID, Ten: m.Ten}, nil
}

func (r *Repository) FindMapByTen(ctx context.Context, ten string) (*gamedata.MapBase, error) {
	var m MapBaseModel
	err := r.db.WithContext(ctx).Where("ten = ?", ten).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.MapBase{ID: m.ID, Ten: m.Ten}, nil
}

func (r *Repository) SaveMap(ctx context.Context, m *gamedata.MapBase) error {
	row := MapBaseModel{Ten: m.Ten}
	if m.ID == 0 {
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
	} else {
		row.ID = m.ID
		if err := r.db.WithContext(ctx).Model(&MapBaseModel{}).Where("id = ?", m.ID).Update("ten", m.Ten).Error; err != nil {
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
		Table("npc_spawn AS s").
		Select(`s.id, s.npc_base_id, s.map_id, s.x, s.y, s.is_active, nb.ten AS ten_npc, nb.loai AS loai_npc, mb.ten AS ten_map`).
		Joins("LEFT JOIN npc_base nb ON nb.id = s.npc_base_id").
		Joins("LEFT JOIN map_base mb ON mb.id = s.map_id").
		Where("s.map_id = ?", mapID).
		Order("s.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]gamedata.NpcSpawn, 0, len(rows))
	for _, row := range rows {
		out = append(out, gamedata.NpcSpawn{
			ID: row.ID, NpcBaseID: orZero(row.NpcBaseID), TenNPC: row.TenNPC, LoaiNPC: row.LoaiNPC,
			MapID: orZero(row.MapID), TenMap: row.TenMap, X: row.X, Y: row.Y, IsActive: row.IsActive,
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
		out = append(out, gamedata.NpcBase{ID: n.ID, Ten: n.Ten, Loai: n.Loai})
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
	return &gamedata.NpcBase{ID: n.ID, Ten: n.Ten, Loai: n.Loai}, nil
}

func (r *Repository) FindNpcBaseByTen(ctx context.Context, ten string) (*gamedata.NpcBase, error) {
	var n NpcBaseModel
	err := r.db.WithContext(ctx).Where("ten = ?", ten).First(&n).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.NpcBase{ID: n.ID, Ten: n.Ten, Loai: n.Loai}, nil
}

func (r *Repository) SaveNpcBase(ctx context.Context, n *gamedata.NpcBase) error {
	if n.ID == 0 {
		row := NpcBaseModel{Ten: n.Ten, Loai: n.Loai}
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
		n.ID = row.ID
		return nil
	}
	return r.db.WithContext(ctx).Model(&NpcBaseModel{}).Where("id = ?", n.ID).
		Updates(map[string]interface{}{"ten": n.Ten, "loai": n.Loai}).Error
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
		Table("npc_spawn AS s").
		Select(`s.id, s.npc_base_id, s.map_id, s.x, s.y, s.is_active, nb.ten AS ten_npc, nb.loai AS loai_npc, mb.ten AS ten_map`).
		Joins("LEFT JOIN npc_base nb ON nb.id = s.npc_base_id").
		Joins("LEFT JOIN map_base mb ON mb.id = s.map_id").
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
		ID: row.ID, NpcBaseID: orZero(row.NpcBaseID), TenNPC: row.TenNPC, LoaiNPC: row.LoaiNPC,
		MapID: orZero(row.MapID), TenMap: row.TenMap, X: row.X, Y: row.Y, IsActive: row.IsActive,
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
		out = append(out, gamedata.ItemBase{ID: it.ID, Ten: it.Ten, Ma: it.Ma})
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
	return &gamedata.ItemBase{ID: it.ID, Ten: it.Ten, Ma: it.Ma}, nil
}

func (r *Repository) FindItemBaseByTen(ctx context.Context, ten string) (*gamedata.ItemBase, error) {
	var it ItemBaseModel
	err := r.db.WithContext(ctx).Where("ten = ?", ten).First(&it).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.ItemBase{ID: it.ID, Ten: it.Ten, Ma: it.Ma}, nil
}

func (r *Repository) FindItemBaseByMa(ctx context.Context, ma string) (*gamedata.ItemBase, error) {
	var it ItemBaseModel
	err := r.db.WithContext(ctx).Where("ma = ?", ma).First(&it).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gamedata.ItemBase{ID: it.ID, Ten: it.Ten, Ma: it.Ma}, nil
}

func (r *Repository) SaveItemBase(ctx context.Context, it *gamedata.ItemBase) error {
	if it.ID == 0 {
		row := ItemBaseModel{Ten: it.Ten, Ma: it.Ma}
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
		it.ID = row.ID
		return nil
	}
	return r.db.WithContext(ctx).Model(&ItemBaseModel{}).Where("id = ?", it.ID).
		Updates(map[string]interface{}{"ten": it.Ten, "ma": it.Ma}).Error
}

func (r *Repository) DeleteItemBase(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Delete(&ItemBaseModel{}, id).Error
}

// --- Npc shop item ---

func (r *Repository) ShopItemsOfNpc(ctx context.Context, npcBaseID int32) ([]gamedata.NpcShopItem, error) {
	now := time.Now()
	var rows []shopJoinRow
	err := r.db.WithContext(ctx).
		Table("npc_shop_item AS s").
		Select(`s.id, s.npc_base_id, s.item_base_id, s.gia, s.loaiTien, s.tab, s.is_active, s.start_at, s.end_at, nb.ten AS ten_npc, ib.ten AS ten_item, ib.ma AS ma_item`).
		Joins("LEFT JOIN npc_base nb ON nb.id = s.npc_base_id").
		Joins("LEFT JOIN item_base ib ON ib.id = s.item_base_id").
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
		Table("npc_shop_item AS s").
		Select(`s.id, s.npc_base_id, s.item_base_id, s.gia, s.loaiTien, s.tab, s.is_active, s.start_at, s.end_at, nb.ten AS ten_npc, ib.ten AS ten_item, ib.ma AS ma_item`).
		Joins("LEFT JOIN npc_base nb ON nb.id = s.npc_base_id").
		Joins("LEFT JOIN item_base ib ON ib.id = s.item_base_id").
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
		ID: row.ID, NpcBaseID: orZero(row.NpcBaseID), TenNPC: row.TenNPC,
		ItemBaseID: orZero(row.ItemBaseID), TenItem: row.TenItem, MaItem: row.MaItem,
		Gia: row.Gia, LoaiTien: row.LoaiTien, Tab: row.Tab, IsActive: row.IsActive,
		StartAt: toMillis(row.StartAt), EndAt: toMillis(row.EndAt),
	}
}

func (r *Repository) SaveShopItem(ctx context.Context, it *gamedata.NpcShopItem) error {
	if it.ID == 0 {
		row := NpcShopItemModel{
			Gia: it.Gia, LoaiTien: it.LoaiTien, Tab: it.Tab, IsActive: it.IsActive,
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
			"gia": it.Gia, "loaiTien": it.LoaiTien, "tab": it.Tab, "is_active": it.IsActive,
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
		out = append(out, gamedata.Music{ID: m.ID, Name: m.Name, FileURL: m.FileURL, Hash: m.Hash, Status: parseMusicStatus(m.Status)})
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
	return &gamedata.Music{ID: m.ID, Name: m.Name, FileURL: m.FileURL, Hash: m.Hash, Status: parseMusicStatus(m.Status)}, nil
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
	return &gamedata.Music{ID: m.ID, Name: m.Name, FileURL: m.FileURL, Hash: m.Hash, Status: parseMusicStatus(m.Status)}, nil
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
	return &gamedata.Music{ID: m.ID, Name: m.Name, FileURL: m.FileURL, Hash: m.Hash, Status: parseMusicStatus(m.Status)}, nil
}

func (r *Repository) SaveMusic(ctx context.Context, m *gamedata.Music) error {
	if m.ID == 0 {
		row := MusicModel{Name: m.Name, FileURL: m.FileURL, Status: strconv.Itoa(int(m.Status)), Hash: m.Hash}
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
		m.ID = row.ID
		return nil
	}
	return r.db.WithContext(ctx).Model(&MusicModel{}).Where("id = ?", m.ID).
		Updates(map[string]interface{}{"name": m.Name, "fileUrl": m.FileURL, "hash": m.Hash, "status": strconv.Itoa(int(m.Status))}).Error
}
