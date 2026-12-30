package monster

// Kênh quái dùng WebSocket TEXT JSON, song song với kênh binary Protobuf.
// Lý do: protoc không có trên máy dev, sửa game.proto sẽ không generate lại được
// cho cả Go lẫn Java. Kênh text chỉ mang combat (thang tần suất thấp hơn
// PlayerMove 20Hz), dùng encoding/json có sẵn. Khi nào cần scale thật thì
// chuyển sang proto (thêm message vào game.proto + regenerate).

// Client -> server
const (
	TypeAttack      = "monster_attack" // player tấn công 1 con quái (đòn thường)
	TypeSkillAttack = "monster_skill"  // player đánh quái bằng 1 skill (slot 1..9)
	TypeRequestSync = "monster_sync"   // xin snapshot toàn bộ quái của map
	TypeMove        = "player_move"   // client gửi vị trí mỗi lần di chuyển
)

// Server -> client
const (
	TypeSnapshot   = "monster_snapshot" // toàn bộ quái của 1 map
	TypeUpdate     = "monster_update"   // HP / vị trí / trạng thái 1 con quái
	TypeCombat     = "monster_combat"   // kết quả 1 đòn tấn công (dame, chết, exp)
	TypePlayerHit  = "player_hit"       // quái đánh trúng player (dame, HP còn lại)
	TypePlayerSync = "player_hp_sync"  // đồng bộ HP player (đầy khi vào map, hồi sinh)
)

// EventEnvelope là khung mọi message text JSON trên kênh quái.
type EventEnvelope struct {
	Type string `json:"type"`
	// UserID chỉ server set khi gửi xuống, client không gửi.
	UserID int32 `json:"userId,omitempty"`
	// MapID dạng chuỗi khớp PlayerMove.MapId: "Nhà Gôhan", "Làng Aru",
	// "Đồi Hoa Cúc", "Map 39", ... (xem MapIdHelper client).
	MapID string `json:"mapId,omitempty"`
	// Payload theo từng loại message.
	Attack     *AttackPayload     `json:"attack,omitempty"`
	Skill      *SkillAttackPayload `json:"skill,omitempty"`
	Snapshot   *SnapshotPayload   `json:"snapshot,omitempty"`
	Update     *MonsterView       `json:"monster,omitempty"`
	Combat     *CombatPayload     `json:"combat,omitempty"`
	PlayerHit  *PlayerHitPayload  `json:"playerHit,omitempty"`
	PlayerHP   *PlayerHPView      `json:"playerHp,omitempty"`
	Move       *PlayerMovePayload `json:"move,omitempty"`
}

// PlayerMovePayload: vị trí player qua kênh text (dự phòng cho AI quái).
type PlayerMovePayload struct {
	UserID int32   `json:"userId"`
	MapID  string  `json:"mapId"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Dir    int8    `json:"dir"`
}

// AttackPayload: client báo 1 đòn đánh. Server tự tính lại dame từ bảng quái,
// không tin client (chống gian lận dame).
type AttackPayload struct {
	MonsterID string `json:"monsterId"`
	// DamageRaw là sức đánh client báo (NhanVat.getSucDanhNhanVat()).
	// Server dùng nó để tính dame nhưng vẫn kẹp trong khoảng hợp lệ.
	DamageRaw float64 `json:"damageRaw"`
	// X, Y là vị trí player lúc đánh (chống đánh xuyên tường, kiểm tra tầm).
	X float64 `json:"x"`
	Y float64 `json:"y"`
	// Dir: -1 (quay trái) hoặc 1 (quay phải).
	Dir int8 `json:"dir"`
}

// SkillAttackPayload: player dùng skill đánh quái. Slot 1..9, server tra
// hệ số dame theo bảng (skill hệ số, không tin client). MonsterID rỗng
// nghĩa là đánh quái gần nhất trong tầm skill.
type SkillAttackPayload struct {
	MonsterID string  `json:"monsterId,omitempty"`
	Slot      int     `json:"slot"`
	// DamageRaw là sức đánh client báo, server vẫn kẹp.
	DamageRaw float64 `json:"damageRaw"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Dir       int8    `json:"dir"`
}

// SnapshotPayload: danh sách toàn bộ quái hiện có của map.
type SnapshotPayload struct {
	Monsters []*MonsterView `json:"monsters"`
}

// MonsterView là hình ảnh công khai của 1 con quái, gửi xuống client.
type MonsterView struct {
	ID        string  `json:"id"`
	BaseID    int     `json:"baseId"`
	Name      string  `json:"name"`
	MapID     string  `json:"mapId"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	SpawnX    float64 `json:"spawnX"`
	SpawnY    float64 `json:"spawnY"`
	HP        float64 `json:"hp"`
	MaxHP     float64 `json:"maxHp"`
	Level     int     `json:"level"`
	Exp       int     `json:"exp"`
	IsBoss    bool    `json:"isBoss"`
	Alive     bool    `json:"alive"`
	// Sprite là đường dẫn texture client dùng để vẽ (nhanvat/npc/dui_ga/1.png).
	Sprite string `json:"sprite"`
	// RespawnLeft giây còn lại trước khi hồi sinh (chỉ khi chết).
	RespawnLeft int `json:"respawnLeft,omitempty"`
	// ServerTime unix milli khi snapshot/update được tạo.
	ServerTime int64 `json:"serverTime"`
}

// CombatPayload: kết quả 1 đòn tấn công, gửi về chính attacker.
type CombatPayload struct {
	MonsterID string `json:"monsterId"`
	Damage    float64 `json:"damage"`
	HP        float64 `json:"hp"`
	MaxHP     float64 `json:"maxHp"`
	Killed    bool    `json:"killed"`
	Exp       int     `json:"exp,omitempty"`
}

// PlayerHitPayload: quái đánh trúng player, gửi về chính player đó.
// HP là HP còn lại SAU đòn đánh; client đồng bộ HpHienTai theo giá trị này.
type PlayerHitPayload struct {
	MonsterID string  `json:"monsterId"`
	Damage    float64 `json:"damage"`
	HP        float64 `json:"hp"`
	MaxHP     float64 `json:"maxHp"`
	Dead      bool    `json:"dead"`
}

// PlayerHPView: trạng thái HP của 1 player, gửi khi vào map hoặc hồi sinh.
type PlayerHPView struct {
	UserID int32   `json:"userId"`
	HP     float64 `json:"hp"`
	MaxHP  float64 `json:"maxHp"`
	Dead   bool    `json:"dead"`
}
