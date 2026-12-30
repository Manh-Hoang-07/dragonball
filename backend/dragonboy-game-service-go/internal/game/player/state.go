package player

// Trangthai enum - PHẢI khớp với Java enum TrangThai.java
// Thứ tự ordinal quan trọng vì lưu thành byte.
//
// THAY ĐỔI SO VỚI CUSTOM BINARY:
//   - byte → uint32 để khớp với kiểu proto (proto không có uint8/byte)
//   - Logic và giá trị string giữ nguyên hoàn toàn → NestJS/Redis không bị ảnh hưởng
const (
	StateIdle  uint32 = iota // 0
	StateMoving               // 1
	StateJumping                   // 2
	StateFalling                    // 3
	StateFlyingHorizontal               // 4
	StateAttacking                    // 5
	StateBlocking                   // 6
)

var stateToString = map[uint32]string{
	StateIdle:  "DUNG_YEN",
	StateMoving: "DI_CHUYEN",
	StateJumping:     "NHAY",
	StateFalling:      "ROI",
	StateFlyingHorizontal: "BAY_NGANG",
	StateAttacking:      "THU",
	StateBlocking:     "GONG",
}

var stringToState = map[string]uint32{
	"DUNG_YEN":  StateIdle,
	"DI_CHUYEN": StateMoving,
	"NHAY":      StateJumping,
	"ROI":       StateFalling,
	"BAY_NGANG": StateFlyingHorizontal,
	"THU":       StateAttacking,
	"GONG":      StateBlocking,
}

func StateToString(v uint32) string {
	if s, ok := stateToString[v]; ok {
		return s
	}
	return "DUNG_YEN"
}

func StringToState(s string) uint32 {
	if v, ok := stringToState[s]; ok {
		return v
	}
	return StateIdle
}
