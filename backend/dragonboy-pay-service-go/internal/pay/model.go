package pay

import (
	"encoding/json"
	"time"
)

// Domain models — không có DB tag, không biết gì về GORM/proto.
// Mirror TypeORM entities của bản TS:
//   Pay:            @Entity('pay') — id PK, tien string default '0',
//                   userId UNIQUE, status default 'open', updatedAt.
//   IdempotencyKey: @Entity('idempotency_keys') — key PK, response json nullable,
//                   created_at, expires_at datetime nullable.
//
// Lưu ý PG: backup PostgreSQL 2026-09-17 không chứa bảng pay/idempotency_keys
// (chỉ 5 bảng khác) nên schema lấy theo @Entity TS (đối chiếu DDL MySQL cùng
// ngày) — xem báo cáo. TableName() giữ nguyên tên bảng TS.

type Pay struct {
	ID        int32
	UserID    int32
	Balance   int64 // số dư (VND, nguyên). Proto wire vẫn là string `tien`; map tại biên ToProto.
	Status    string // "OPEN" hoặc "LOCKED"
	UpdatedAt time.Time
}

// IdempotencyKey.Response là bản proto PayResponse đã xử lý, lưu dạng JSON.
// TS lưu `idem.response` (object PayResponse) vào cột json của TypeORM;
// Go lưu bytes JSON tương đương, phục hồi qua decode.
type IdempotencyKey struct {
	Key       string
	Response  []byte // nil = chưa xử lý (TS: response null)
	CreatedAt time.Time
	ExpiresAt *time.Time
}

// CachedResponse là hình dạng JSON của PayResponse đã cache trong
// idempotency_keys.response (TS: trả thẳng object `idem.response`).
type CachedResponse struct {
	Pay     *CachedPay `json:"pay,omitempty"`
	Message string     `json:"message,omitempty"`
}

type CachedPay struct {
	ID        int32  `json:"id"`
	UserID    int32  `json:"userId"`
	Balance   int64  `json:"tien"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updatedAt"`
}

// EncodeCachedResponse serialize CachedResponse thành bytes JSON.
// Trả lỗi nếu Pay nil (không xảy ra trong luồng updateMoney).
func EncodeCachedResponse(resp CachedResponse) ([]byte, error) {
	return json.Marshal(resp)
}

func DecodeCachedResponse(b []byte) (*CachedResponse, error) {
	var resp CachedResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
