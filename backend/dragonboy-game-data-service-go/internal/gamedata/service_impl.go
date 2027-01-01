package gamedata

import (
	"context"
	"strconv"
)

// itoa thay strconv.Itoa để tránh import vòng tròn khi service cần
// format id vào thông điệp lỗi.
func itoa(id int32) string { return strconv.Itoa(int(id)) }

// service là implementation của Service interface.
// Chữ thường (unexported) — bên ngoài chỉ thấy interface qua NewService.
type service struct {
	repo Repository
}

// NewService trả về interface, không trả về *service.
// Constructor pattern này giúp caller (app.go) chỉ depend vào contract.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// --- Map base ---

func (s *service) ListMaps(ctx context.Context) ([]MapBase, error) {
	return s.repo.ListMaps(ctx)
}

func (s *service) CreateMap(ctx context.Context, Name string) (*MapBase, error) {
	existed, err := s.repo.FindMapByName(ctx, Name)
	if err != nil {
		return nil, err
	}
	if existed != nil {
		return nil, &AlreadyExistsError{Msg: "Map \"" + Name + "\" đã tồn tại"}
	}
	m := MapBase{Name: Name}
	if err := s.repo.SaveMap(ctx, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *service) UpdateMap(ctx context.Context, id int32, Name string) (*MapBase, error) {
	m, err := s.repo.FindMapByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, &NotFoundError{Msg: "Map id=" + itoa(id) + " không tồn tại"}
	}
	m.Name = Name
	if err := s.repo.SaveMap(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *service) DeleteMap(ctx context.Context, id int32) error {
	m, err := s.repo.FindMapByID(ctx, id)
	if err != nil {
		return err
	}
	if m == nil {
		return &NotFoundError{Msg: "Map id=" + itoa(id) + " không tồn tại"}
	}
	return s.repo.DeleteMap(ctx, id)
}

// GetNpcTheoMap mirror map-base.service.ts: map không tồn tại → NOT_FOUND,
// ngược lại trả spawn đã join npc_base/map_base.
func (s *service) GetNpcTheoMap(ctx context.Context, mapID int32) ([]NpcSpawn, error) {
	m, err := s.repo.FindMapByID(ctx, mapID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, &NotFoundError{Msg: "Map id=" + itoa(mapID) + " không tồn tại"}
	}
	return s.repo.SpawnsOfMap(ctx, mapID)
}

// GetOfflineNpcsTheoMap: doc map_npc_spawns/map_npcs (Dot 5). Bang chua
// ton tai hoac chua seed -> tra danh sach rong (khong fail map), de
// client van dung NPC legacy tu npc_spawns.
func (s *service) GetOfflineNpcsTheoMap(ctx context.Context, mapID int32) ([]MapNpcOffline, error) {
	rows, err := s.repo.OfflineSpawnsOfMap(ctx, mapID)
	if err != nil {
		return nil, nil
	}
	out := make([]MapNpcOffline, 0, len(rows))
	for _, r := range rows {
		r.Type = offlineNpcType(r.Name)
		out = append(out, r)
	}
	return out, nil
}

// offlineNpcType suy ra LoaiNPC tu ten npc_template: offline khong co
// cot type. Chi map 2 ten co asset rieng trong client (nhanvat/npc/
// ruong_do, nhanvat/npc/dau_traidat); con lai mac dinh NGUOI vi
// client chi ve theo ten + loai, va loai sai se crash NpcTaiAnh.
func offlineNpcType(name string) string {
	switch name {
	case "Rương đồ":
		return "RUONGDO"
	case "Đậu thần":
		// Đậu thần là người (không phải cây đậu) — giữ NGUOI như mặc định.
		return "NGUOI"
	}
	return "NGUOI"
}

func (s *service) GetWaypointsTheoMap(ctx context.Context, mapID int32) ([]MapWaypoint, error) {
	rows, err := s.repo.WaypointsOfMap(ctx, mapID)
	if err != nil {
		return nil, nil
	}
	return rows, nil
}

// GetMobsTheoMap: doc map_mob_spawns (Dot E). Bang chua ton tai/chua seed
// -> danh sach rong thay vi fail map.
func (s *service) GetMobsTheoMap(ctx context.Context, mapID int32) ([]MapMobSpawn, error) {
	rows, err := s.repo.MobsOfMap(ctx, mapID)
	if err != nil {
		return nil, nil
	}
	return rows, nil
}

// --- Npc base ---

func (s *service) ListNpcBases(ctx context.Context) ([]NpcBase, error) {
	return s.repo.ListNpcBases(ctx)
}

func (s *service) CreateNpcBase(ctx context.Context, Name, Type string) (*NpcBase, error) {
	existed, err := s.repo.FindNpcBaseByName(ctx, Name)
	if err != nil {
		return nil, err
	}
	if existed != nil {
		return nil, &AlreadyExistsError{Msg: "NPC \"" + Name + "\" đã tồn tại"}
	}
	n := NpcBase{Name: Name, Type: Type}
	if err := s.repo.SaveNpcBase(ctx, &n); err != nil {
		return nil, err
	}
	return &n, nil
}

func (s *service) UpdateNpcBase(ctx context.Context, id int32, Name, Type string) (*NpcBase, error) {
	n, err := s.repo.FindNpcBaseByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if n == nil {
		return nil, &NotFoundError{Msg: "NpcBase id=" + itoa(id) + " không tồn tại"}
	}
	n.Name = Name
	n.Type = Type
	if err := s.repo.SaveNpcBase(ctx, n); err != nil {
		return nil, err
	}
	return n, nil
}

func (s *service) DeleteNpcBase(ctx context.Context, id int32) error {
	n, err := s.repo.FindNpcBaseByID(ctx, id)
	if err != nil {
		return err
	}
	if n == nil {
		return &NotFoundError{Msg: "NpcBase id=" + itoa(id) + " không tồn tại"}
	}
	return s.repo.DeleteNpcBase(ctx, id)
}

// --- Npc spawn ---

// CreateNpcSpawn mirror npc-spawn.service.ts: kiểm tra npc_base rồi mới map,
// thứ tự giữ nguyên (npc trước, map sau).
func (s *service) CreateNpcSpawn(ctx context.Context, npcBaseID, mapID int32, x, y float32, isActive bool) (*NpcSpawn, error) {
	npc, err := s.repo.FindNpcBaseByID(ctx, npcBaseID)
	if err != nil {
		return nil, err
	}
	if npc == nil {
		return nil, &NotFoundError{Msg: "NpcBase id=" + itoa(npcBaseID) + " không tồn tại"}
	}
	m, err := s.repo.FindMapByID(ctx, mapID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, &NotFoundError{Msg: "Map id=" + itoa(mapID) + " không tồn tại"}
	}

	spawn := NpcSpawn{
		NpcBaseID: npcBaseID,
		NpcName:    npc.Name,
		NpcType:   npc.Type,
		MapID:     mapID,
		MapName:    m.Name,
		X:         x,
		Y:         y,
		IsActive:  isActive,
	}
	if err := s.repo.SaveNpcSpawn(ctx, &spawn); err != nil {
		return nil, err
	}
	return &spawn, nil
}

// UpdateNpcSpawn mirror bản TS: chỉ khi map_id đổi mới kiểm tra map mới;
// x/y/is_active luôn ghi đè (kể cả false/0 — proto3 không phân biệt unset,
// nên bản Go giữ hành vi giống nhau).
func (s *service) UpdateNpcSpawn(ctx context.Context, id, mapID int32, x, y float32, isActive bool) (*NpcSpawn, error) {
	spawn, err := s.repo.FindNpcSpawnByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if spawn == nil {
		return nil, &NotFoundError{Msg: "NpcSpawn id=" + itoa(id) + " không tồn tại"}
	}

	if mapID != spawn.MapID {
		m, err := s.repo.FindMapByID(ctx, mapID)
		if err != nil {
			return nil, err
		}
		if m == nil {
			return nil, &NotFoundError{Msg: "Map id=" + itoa(mapID) + " không tồn tại"}
		}
		spawn.MapID = mapID
		spawn.MapName = m.Name
	}
	spawn.X = x
	spawn.Y = y
	spawn.IsActive = isActive
	if err := s.repo.SaveNpcSpawn(ctx, spawn); err != nil {
		return nil, err
	}
	return spawn, nil
}

func (s *service) DeleteNpcSpawn(ctx context.Context, id int32) error {
	spawn, err := s.repo.FindNpcSpawnByID(ctx, id)
	if err != nil {
		return err
	}
	if spawn == nil {
		return &NotFoundError{Msg: "NpcSpawn id=" + itoa(id) + " không tồn tại"}
	}
	return s.repo.DeleteNpcSpawn(ctx, id)
}

// --- Item base ---

func (s *service) ListItemBases(ctx context.Context) ([]ItemBase, error) {
	return s.repo.ListItemBases(ctx)
}

func (s *service) CreateItemBase(ctx context.Context, Name, Code string) (*ItemBase, error) {
	existedTen, err := s.repo.FindItemBaseByName(ctx, Name)
	if err != nil {
		return nil, err
	}
	if existedTen != nil {
		return nil, &AlreadyExistsError{Msg: "Item tên \"" + Name + "\" đã tồn tại"}
	}
	existedMa, err := s.repo.FindItemBaseByCode(ctx, Code)
	if err != nil {
		return nil, err
	}
	if existedMa != nil {
		return nil, &AlreadyExistsError{Msg: "Item mã \"" + Code + "\" đã tồn tại"}
	}
	it := ItemBase{Name: Name, Code: Code}
	if err := s.repo.SaveItemBase(ctx, &it); err != nil {
		return nil, err
	}
	return &it, nil
}

func (s *service) UpdateItemBase(ctx context.Context, id int32, Name, Code string) (*ItemBase, error) {
	it, err := s.repo.FindItemBaseByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if it == nil {
		return nil, &NotFoundError{Msg: "ItemBase id=" + itoa(id) + " không tồn tại"}
	}
	it.Name = Name
	it.Code = Code
	if err := s.repo.SaveItemBase(ctx, it); err != nil {
		return nil, err
	}
	return it, nil
}

func (s *service) DeleteItemBase(ctx context.Context, id int32) error {
	it, err := s.repo.FindItemBaseByID(ctx, id)
	if err != nil {
		return err
	}
	if it == nil {
		return &NotFoundError{Msg: "ItemBase id=" + itoa(id) + " không tồn tại"}
	}
	return s.repo.DeleteItemBase(ctx, id)
}

// --- Npc shop item ---

func (s *service) GetShopTheoNpc(ctx context.Context, npcBaseID int32) ([]NpcShopItem, error) {
	return s.repo.ShopItemsOfNpc(ctx, npcBaseID)
}

// CreateShopItem mirror bản TS: validateTimeRange trước khi lưu.
// is_active mặc định true khi không gửi (proto optional → handler xử lý).
func (s *service) CreateShopItem(ctx context.Context, it NpcShopItem) (*NpcShopItem, error) {
	if err := validateTimeRange(it.StartAt, it.EndAt); err != nil {
		return nil, err
	}
	if err := s.repo.SaveShopItem(ctx, &it); err != nil {
		return nil, err
	}
	// Re-load để lấy tên npc/item (bản TS findOne relations sau khi save).
	fresh, err := s.repo.FindShopItemByID(ctx, it.ID)
	if err != nil {
		return nil, err
	}
	if fresh == nil {
		// Save thành công nhưng không đọc lại được: trả bản vừa save.
		return &it, nil
	}
	return fresh, nil
}

// UpdateShopItem mirror bản TS: partial update, chỉ field nào gửi mới đổi.
// Sau khi merge, validateTimeRange chạy trên trạng thái đã merge (giống TS).
func (s *service) UpdateShopItem(ctx context.Context, patch ShopItemPatch) (*NpcShopItem, error) {
	it, err := s.repo.FindShopItemByID(ctx, patch.ID)
	if err != nil {
		return nil, err
	}
	if it == nil {
		return nil, &NotFoundError{Msg: "ShopItem id=" + itoa(patch.ID) + " không tồn tại"}
	}
	if patch.ItemBaseID != nil {
		it.ItemBaseID = *patch.ItemBaseID
	}
	if patch.Price != nil {
		it.Price = *patch.Price
	}
	if patch.CurrencyType != nil {
		it.CurrencyType = *patch.CurrencyType
	}
	if patch.Tab != nil {
		it.Tab = *patch.Tab
	}
	if patch.IsActive != nil {
		it.IsActive = *patch.IsActive
	}
	if patch.StartAt != nil {
		it.StartAt = *patch.StartAt
	}
	if patch.EndAt != nil {
		it.EndAt = *patch.EndAt
	}
	if err := validateTimeRange(it.StartAt, it.EndAt); err != nil {
		return nil, err
	}
	if err := s.repo.SaveShopItem(ctx, it); err != nil {
		return nil, err
	}
	fresh, err := s.repo.FindShopItemByID(ctx, it.ID)
	if err != nil {
		return nil, err
	}
	if fresh == nil {
		return it, nil
	}
	return fresh, nil
}

// DeleteShopItem mirror bản TS: trả npcId của item vừa xóa.
func (s *service) DeleteShopItem(ctx context.Context, id int32) (int32, error) {
	it, err := s.repo.FindShopItemByID(ctx, id)
	if err != nil {
		return 0, err
	}
	if it == nil {
		return 0, &NotFoundError{Msg: "ShopItem id=" + itoa(id) + " không tồn tại"}
	}
	if err := s.repo.DeleteShopItem(ctx, id); err != nil {
		return 0, err
	}
	return it.NpcBaseID, nil
}

// --- Music ---

func (s *service) ListMusic(ctx context.Context) ([]Music, error) {
	return s.repo.ListMusic(ctx)
}

// CreateMusic mirror bản TS: kiểm tra trùng name trước, rồi trùng hash.
func (s *service) CreateMusic(ctx context.Context, name, fileURL, hash string) (*Music, error) {
	existedName, err := s.repo.FindMusicByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if existedName != nil {
		return nil, &AlreadyExistsError{Msg: "Nhạc \"" + name + "\" đã tồn tại"}
	}
	existedHash, err := s.repo.FindMusicByHash(ctx, hash)
	if err != nil {
		return nil, err
	}
	if existedHash != nil {
		return nil, &AlreadyExistsError{Msg: "File này đã được upload trước đó (tên: \"" + existedHash.Name + "\")"}
	}
	// Cột status có default PROCESSING(1) — bản TS không set nên giữ mặc định DB.
	m := Music{Name: name, FileURL: fileURL, Hash: hash, Status: MusicStatusProcessing}
	if err := s.repo.SaveMusic(ctx, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// UpdateMusic mirror bản TS: partial update; file_url và hash phải đi cùng nhau.
func (s *service) UpdateMusic(ctx context.Context, patch MusicPatch) (*Music, error) {
	m, err := s.repo.FindMusicByID(ctx, patch.ID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, &NotFoundError{Msg: "Music id=" + itoa(patch.ID) + " không tồn tại"}
	}
	if (patch.FileURL != nil) != (patch.Hash != nil) {
		return nil, &InvalidArgumentError{Msg: "file_url và hash phải đi cùng nhau khi cập nhật"}
	}
	if patch.Name != nil {
		m.Name = *patch.Name
	}
	if patch.FileURL != nil {
		m.FileURL = *patch.FileURL
	}
	if patch.Hash != nil {
		m.Hash = *patch.Hash
	}
	if patch.Status != nil {
		m.Status = *patch.Status
	}
	if err := s.repo.SaveMusic(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

// DeleteMusic mirror bản TS: xóa = chuyển status sang INACTIVE, idempotent
// (đã INACTIVE thì trả về ngay, không lỗi).
func (s *service) DeleteMusic(ctx context.Context, id int32) error {
	m, err := s.repo.FindMusicByID(ctx, id)
	if err != nil {
		return err
	}
	if m == nil {
		return &NotFoundError{Msg: "Music id=" + itoa(id) + " không tồn tại"}
	}
	if m.Status == MusicStatusInactive {
		return nil
	}
	m.Status = MusicStatusInactive
	return s.repo.SaveMusic(ctx, m)
}
