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
