package finance

import "time"

// Finance mirror @Entity('cash-flow-management') của TS:
// id PK, userId (index), type (NAP/RUT), amount, create_at.
// Backup PostgreSQL không chứa bảng này — schema lấy theo @Entity TS,
// đối chiếu DDL MySQL cùng ngày: amount int NOT NULL, create_at datetime(6).
type Finance struct {
	ID       int32
	UserID   int32
	Type     string
	Amount   float64 // proto: double; TS amount là number
	CreateAt time.Time
}
