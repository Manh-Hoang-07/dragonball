package gamedata

import "context"

// Repository là contract cho data access. Implementation cụ thể ở postgres/.
// Service consume repo nên service package sở hữu interface.
type Repository interface {
	// --- Map base ---
	ListMaps(ctx context.Context) ([]MapBase, error)
	FindMapByID(ctx context.Context, id int32) (*MapBase, error)
	FindMapByName(ctx context.Context, Name string) (*MapBase, error)
	SaveMap(ctx context.Context, m *MapBase) error
	DeleteMap(ctx context.Context, id int32) error
	// SpawnsOfMap trả về spawn đã join sẵn npc_base và map_base (mirror
	// relations { npcSpawns: { npcBase: true } } của bản TS).
	SpawnsOfMap(ctx context.Context, mapID int32) ([]NpcSpawn, error)
	// OfflineSpawnsOfMap trả về spawn từ map_npc_spawns join map_npcs
	// (Dot 5). map_id = 0 khi bang chua ton tai / chua seed (query tra
	// loi -> service tra ve danh sach rong thay vi fail ca map).
	OfflineSpawnsOfMap(ctx context.Context, mapID int32) ([]MapNpcOffline, error)
	// WaypointsOfMap doc map_waypoints theo map. Bang chua ton tai ->
	// loi doc DB; service tra danh sach rong thay vi fail.
	WaypointsOfMap(ctx context.Context, mapID int32) ([]MapWaypoint, error)
	// MobsOfMap doc map_mob_spawns theo map (Dot E). Bang chua ton tai ->
	// loi doc DB; service tra danh sach rong thay vi fail.
	MobsOfMap(ctx context.Context, mapID int32) ([]MapMobSpawn, error)

	// --- Npc base ---
	ListNpcBases(ctx context.Context) ([]NpcBase, error)
	FindNpcBaseByID(ctx context.Context, id int32) (*NpcBase, error)
	FindNpcBaseByName(ctx context.Context, Name string) (*NpcBase, error)
	SaveNpcBase(ctx context.Context, n *NpcBase) error
	DeleteNpcBase(ctx context.Context, id int32) error

	// --- Npc spawn ---
	SaveNpcSpawn(ctx context.Context, s *NpcSpawn) error
	FindNpcSpawnByID(ctx context.Context, id int32) (*NpcSpawn, error)
	DeleteNpcSpawn(ctx context.Context, id int32) error

	// --- Item base ---
	ListItemBases(ctx context.Context) ([]ItemBase, error)
	FindItemBaseByID(ctx context.Context, id int32) (*ItemBase, error)
	FindItemBaseByName(ctx context.Context, Name string) (*ItemBase, error)
	FindItemBaseByCode(ctx context.Context, Code string) (*ItemBase, error)
	SaveItemBase(ctx context.Context, it *ItemBase) error
	DeleteItemBase(ctx context.Context, id int32) error

	// --- Npc shop item ---
	// ShopItemsOfNpc đã lọc is_active=true và cửa sổ start_at/end_at
	// (so với thời điểm gọi), order theo id ASC — mirror query builder của TS.
	ShopItemsOfNpc(ctx context.Context, npcBaseID int32) ([]NpcShopItem, error)
	FindShopItemByID(ctx context.Context, id int32) (*NpcShopItem, error)
	SaveShopItem(ctx context.Context, it *NpcShopItem) error
	DeleteShopItem(ctx context.Context, id int32) error

	// --- Music ---
	ListMusic(ctx context.Context) ([]Music, error)
	FindMusicByID(ctx context.Context, id int32) (*Music, error)
	FindMusicByName(ctx context.Context, name string) (*Music, error)
	FindMusicByHash(ctx context.Context, hash string) (*Music, error)
	SaveMusic(ctx context.Context, m *Music) error
}
