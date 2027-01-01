package gamedata

// Domain models — không có DB tag, không biết gì về GORM/proto.
// Layer khác (handler / repository) sẽ map qua/lại với type cụ thể của họ.

type MapBase struct {
	ID  int32
	Name string
}

type NpcBase struct {
	ID   int32
	Name  string
	Type string // NGUOI, CAYDAU, RUONGDO, DUIGA
}

type NpcSpawn struct {
	ID        int32
	NpcBaseID int32
	NpcName    string
	NpcType   string
	MapID     int32
	MapName    string
	X         float32
	Y         float32
	IsActive  bool
}

// MapNpcOffline: NPC template + spawn tu du lieu offline (Dot 5).
// map_npcs chua head/body/leg/avatar theo npc_template cua mad.sql.
// Loai (NGUOI/CAYDAU/RUONGDO/DUIGA) KHONG co trong nguon offline nen
// service suy ra theo ten, mac dinh NGUOI.
type MapNpcOffline struct {
	ID     int32
	NpcID  int32
	Name   string
	Type   string
	Head   int32
	Body   int32
	Leg    int32
	Avatar int32
	MapID  int32
	X      float32
	Y      float32
}

// MapMobSpawn: 1 row cua map_mob_spawns (Dot E), spawn qua tu cot
// mobs cua map_template ([mobTemplate, level, hp, x, y]).
// Type/RangeMove/Speed la JOIN tu mob_templates (mad.sql mob_template).
type MapMobSpawn struct {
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

// MapWaypoint: 1 row cua map_waypoints (Dot 5), goMap/goX/goY la dinh
// dich khi player cham rect (minX,minY)-(maxX,maxY).
type MapWaypoint struct {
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

type ItemBase struct {
	ID  int32
	Name string
	Code  string
}

type NpcShopItem struct {
	ID         int32
	NpcBaseID  int32
	NpcName     string
	ItemBaseID int32
	ItemName    string
	ItemCode     string
	Price        int64
	CurrencyType   string
	Tab        string
	IsActive   bool
	// StartAt/EndAt là epoch millis. nil = chưa đặt (bán ngay / vô thời hạn),
	// khớp proto optional int64 và cột timestamp nullable của bản TS.
	StartAt *int64
	EndAt   *int64
}

type Music struct {
	ID      int32
	Name    string
	FileURL string
	Hash    string
	Status  int32 // MusicStatus: 0 unspecified, 1 PROCESSING, 2 ACTIVE, 3 INACTIVE, 4 FAILED
}
