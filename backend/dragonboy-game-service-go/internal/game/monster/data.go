package monster

// Seed tĩnh cho Phase 1. Nguồn tham khảo thiết kế: DragonBallOffline (mini-boss,
// boss 3 dạng, spawn/respawn). Sprite quái lấy từ D:\Source\AnPhong-App\assets\mobs
// (sheet có sẵn idle/run/attack/hit/death, định nghĩa fw/fh/cx/fy/s trong
// AnPhong-App\data\mob_art.json) — sao chép nguyên file sang client
// assets/quai/<key>/. Client Quai.ve() cắt frame theo QuaiSpriteDef, neo
// ở chân (fy) cho quái đi bộ, ở tâm (cy) cho quái bay.
//
// Quái chỉ spawn ở map ngoài (Làng Aru, Đồi Hoa Cúc, MapTileChung), KHÔNG
// spawn trong nhà (Nhà Gôhan, Nhà Broly).
//
// Spawn Y đặt đúng top mặt đất thật (đo từ HitboxDat):
//   - Làng Aru: top 175 (HitboxDat(-70,-38,2540,213)).
//   - Đồi Hoa Cúc: bậc 175 (x<864), 127 (864..1728), 223 (>1728).
//   - MapTileChung: top varies by map and spawn column; coordinates below use
//     the corresponding surface from the J2ME tile data.
// Quái bay (eye/bat/ff_bat) spawn Y = top + 36 để lơ lửng trên đất.
//
// Khi có bảng monster_bases / monster_spawns trong Postgres, Manager sẽ
// đọc từ DB thay vì mảng này (xem seeds/dev_monster_seed.sql).

type Base struct {
	ID        int
	Name      string
	Sprite    string
	Level     int
	HP        float64
	Exp       int
	IsBoss    bool
	RespawnS  int     // giây hồi sinh sau khi chết
	Speed     float64 // px/s khi đuổi player
	Attack    float64 // dame quái gây cho player (chưa dùng: quái chưa đánh lại)
	Aggro     float64 // tầm phát hiện player (px)
	AttackRng float64 // tầm tấn công của player (px) — vượt quá thì server từ chối
}

type Spawn struct {
	BaseID int
	MapID  string // khớp PlayerMove.MapId
	X      float64
	Y      float64
}

var Bases = []Base{
	// --- Quái thường ---
	{ID: 1, Name: "Nấm độc", Sprite: "quai/mushroom", Level: 1, HP: 120, Exp: 12, RespawnS: 15, Speed: 55, Attack: 8, Aggro: 220, AttackRng: 220},
	{ID: 2, Name: "Goblin rừng", Sprite: "quai/goblin", Level: 2, HP: 200, Exp: 20, RespawnS: 20, Speed: 70, Attack: 12, Aggro: 240, AttackRng: 220},
	{ID: 3, Name: "Sói sói", Sprite: "quai/werewolf", Level: 4, HP: 380, Exp: 36, RespawnS: 25, Speed: 90, Attack: 18, Aggro: 260, AttackRng: 220},
	{ID: 4, Name: "Sói băng", Sprite: "quai/ff_wolf", Level: 6, HP: 650, Exp: 60, RespawnS: 30, Speed: 85, Attack: 25, Aggro: 280, AttackRng: 220},
	{ID: 5, Name: "Quỷ lửa", Sprite: "quai/imp", Level: 8, HP: 900, Exp: 80, RespawnS: 35, Speed: 95, Attack: 30, Aggro: 280, AttackRng: 220},
	{ID: 6, Name: "Gnoll hoang", Sprite: "quai/ff_gnoll", Level: 10, HP: 1500, Exp: 150, RespawnS: 120, Speed: 60, Attack: 40, Aggro: 300, AttackRng: 220},
	{ID: 7, Name: "Xương khô", Sprite: "quai/ff_skeleton", Level: 12, HP: 2200, Exp: 220, RespawnS: 180, Speed: 50, Attack: 55, Aggro: 300, AttackRng: 220},
	{ID: 8, Name: "Hydra lửa", Sprite: "quai/hydra", Level: 15, HP: 3500, Exp: 350, RespawnS: 240, Speed: 75, Attack: 70, Aggro: 320, AttackRng: 220},
	{ID: 9, Name: "Troll đá", Sprite: "quai/troll", Level: 18, HP: 6000, Exp: 600, RespawnS: 300, Speed: 45, Attack: 80, Aggro: 340, AttackRng: 220},
	{ID: 16, Name: "Thú gai", Sprite: "quai/beast", Level: 16, HP: 4500, Exp: 450, RespawnS: 270, Speed: 60, Attack: 75, Aggro: 330, AttackRng: 220},
	{ID: 17, Name: "Sâu lửa", Sprite: "quai/fire_worm", Level: 9, HP: 1000, Exp: 90, RespawnS: 40, Speed: 90, Attack: 32, Aggro: 280, AttackRng: 220},
	{ID: 18, Name: "Slime xanh", Sprite: "quai/ff_slime", Level: 1, HP: 100, Exp: 10, RespawnS: 12, Speed: 40, Attack: 6, Aggro: 200, AttackRng: 220},
	// --- Quái bay ---
	{ID: 13, Name: "Mắt đỏ", Sprite: "quai/eye", Level: 3, HP: 160, Exp: 16, RespawnS: 18, Speed: 80, Attack: 10, Aggro: 240, AttackRng: 220},
	{ID: 14, Name: "Dơi đêm", Sprite: "quai/bat", Level: 5, HP: 300, Exp: 30, RespawnS: 22, Speed: 100, Attack: 14, Aggro: 260, AttackRng: 220},
	{ID: 15, Name: "Dơi ma", Sprite: "quai/ff_bat", Level: 8, HP: 500, Exp: 50, RespawnS: 25, Speed: 105, Attack: 18, Aggro: 280, AttackRng: 220},
	// --- Boss ---
	{ID: 10, Name: "Golem đá", Sprite: "quai/rock_golem", Level: 20, HP: 20000, Exp: 2000, IsBoss: true, RespawnS: 600, Speed: 55, Attack: 90, Aggro: 400, AttackRng: 220},
	{ID: 11, Name: "Lão thần chết", Sprite: "quai/reaper_boss", Level: 25, HP: 30000, Exp: 3000, IsBoss: true, RespawnS: 600, Speed: 55, Attack: 110, Aggro: 400, AttackRng: 220},
	{ID: 12, Name: "Rồng đen", Sprite: "quai/dragon", Level: 30, HP: 50000, Exp: 5000, IsBoss: true, RespawnS: 600, Speed: 60, Attack: 130, Aggro: 420, AttackRng: 220},
}

var Spawns = []Spawn{
	// Làng Aru (map 2) — mặt đất top 175, bay top+36=211.
	{BaseID: 1, MapID: "Làng Aru", X: 500, Y: 175},
	{BaseID: 2, MapID: "Làng Aru", X: 900, Y: 175},
	{BaseID: 3, MapID: "Làng Aru", X: 1200, Y: 175},
	{BaseID: 4, MapID: "Làng Aru", X: 1600, Y: 175},
	{BaseID: 13, MapID: "Làng Aru", X: 700, Y: 211},
	{BaseID: 14, MapID: "Làng Aru", X: 1400, Y: 211},
	// Đồi Hoa Cúc (map 3) — bậc đất 175 (x<864), 127 (864..1728), 223 (>1728).
	{BaseID: 1, MapID: "Đồi Hoa Cúc", X: 400, Y: 175},
	{BaseID: 2, MapID: "Đồi Hoa Cúc", X: 700, Y: 175},
	{BaseID: 3, MapID: "Đồi Hoa Cúc", X: 1000, Y: 127},
	{BaseID: 4, MapID: "Đồi Hoa Cúc", X: 1300, Y: 127},
	{BaseID: 5, MapID: "Đồi Hoa Cúc", X: 2100, Y: 223},
	{BaseID: 6, MapID: "Đồi Hoa Cúc", X: 2400, Y: 223},
	{BaseID: 14, MapID: "Đồi Hoa Cúc", X: 1200, Y: 163},
	// Map 39 keeps Lang Aru's ground geometry and uses its raised terrain profile.
	{BaseID: 1, MapID: "Map 39", X: 300, Y: 223},
	{BaseID: 2, MapID: "Map 39", X: 550, Y: 295},
	{BaseID: 13, MapID: "Map 39", X: 450, Y: 223},
	{BaseID: 3, MapID: "Map 40", X: 400, Y: 144},
	{BaseID: 4, MapID: "Map 40", X: 650, Y: 72},
	{BaseID: 15, MapID: "Map 40", X: 550, Y: 108},
	{BaseID: 5, MapID: "Map 41", X: 400, Y: 120},
	{BaseID: 6, MapID: "Map 41", X: 700, Y: 96},
	{BaseID: 17, MapID: "Map 41", X: 600, Y: 120},
	{BaseID: 7, MapID: "Map 147", X: 500, Y: 144},
	{BaseID: 8, MapID: "Map 147", X: 900, Y: 192},
	{BaseID: 15, MapID: "Map 147", X: 700, Y: 204},
	{BaseID: 8, MapID: "Map 153", X: 500, Y: 192},
	{BaseID: 16, MapID: "Map 153", X: 900, Y: 288},
	{BaseID: 7, MapID: "Map 153", X: 1300, Y: 408},
	{BaseID: 9, MapID: "Map 182", X: 700, Y: 168},
	{BaseID: 16, MapID: "Map 182", X: 1200, Y: 144},
	{BaseID: 8, MapID: "Map 182", X: 1000, Y: 168},
	// Boss — map 200.
	{BaseID: 10, MapID: "Map 200", X: 800, Y: 144},
	{BaseID: 16, MapID: "Map 200", X: 1000, Y: 120},
	{BaseID: 11, MapID: "Map 200", X: 1400, Y: 144},
	{BaseID: 12, MapID: "Map 200", X: 1800, Y: 168},
}

func baseByID(id int) (Base, bool) {
	for _, b := range Bases {
		if b.ID == id {
			return b, true
		}
	}
	return Base{}, false
}
