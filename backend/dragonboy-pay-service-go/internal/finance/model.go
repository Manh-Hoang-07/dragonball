package finance

import "time"

// Finance â€” báº£ng cash_flows (DB-STANDARDS.md; cũ: @Entity('cash-flow-management') của TS):
// id PK, userId (index), type (NAP/RUT), amount, create_at.
// Backup PostgreSQL không chứa bảng này — schema lấy theo @Entity TS,
// đối chiếu DDL MySQL cùng ngày: amount int NOT NULL, create_at datetime(6).
type Finance struct {
	ID       int32
	UserID   int32
	Type     string
	Amount   int64 // proto vẫn double; map tại biên handler/proto
	CreatedAt time.Time
}
