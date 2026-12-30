package gamedata

import "context"

// Repository là contract cho data access. Implementation cụ thể ở mysql/.
// Service consume repo nên service package sở hữu interface.
type Repository interface {
	// --- Map base ---
	ListMaps(ctx context.Context) ([]MapBase, error)
	FindMapByID(ctx context.Context, id int32) (*MapBase, error)
	FindMapByTen(ctx context.Context, ten string) (*MapBase, error)
	SaveMap(ctx context.Context, m *MapBase) error
	DeleteMap(ctx context.Context, id int32) error
	// SpawnsOfMap trả về spawn đã join sẵn npc_base và map_base (mirror
	// relations { npcSpawns: { npcBase: true } } của bản TS).
	SpawnsOfMap(ctx context.Context, mapID int32) ([]NpcSpawn, error)

	// --- Npc base ---
	ListNpcBases(ctx context.Context) ([]NpcBase, error)
	FindNpcBaseByID(ctx context.Context, id int32) (*NpcBase, error)
	FindNpcBaseByTen(ctx context.Context, ten string) (*NpcBase, error)
	SaveNpcBase(ctx context.Context, n *NpcBase) error
	DeleteNpcBase(ctx context.Context, id int32) error

	// --- Npc spawn ---
	SaveNpcSpawn(ctx context.Context, s *NpcSpawn) error
	FindNpcSpawnByID(ctx context.Context, id int32) (*NpcSpawn, error)
	DeleteNpcSpawn(ctx context.Context, id int32) error

	// --- Item base ---
	ListItemBases(ctx context.Context) ([]ItemBase, error)
	FindItemBaseByID(ctx context.Context, id int32) (*ItemBase, error)
	FindItemBaseByTen(ctx context.Context, ten string) (*ItemBase, error)
	FindItemBaseByMa(ctx context.Context, ma string) (*ItemBase, error)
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
