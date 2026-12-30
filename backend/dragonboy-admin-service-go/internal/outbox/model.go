package outbox

import (
	"encoding/json"
	"time"
)

// Status của outbox_events (TS: 'PENDING' | 'PROCESSING' | 'DONE' | 'FAILED').
type Status string

const (
	StatusPending    Status = "PENDING"
	StatusProcessing Status = "PROCESSING"
	StatusDone       Status = "DONE"
	StatusFailed     Status = "FAILED"
)

// Event là domain model — mirror @Entity('outbox_events') (outbox-event.entity.ts).
// Payload giữ nguyên JSON (TS: jsonb Record<string, any>) — partner service
// decode thành BuyAccountPayload khi xử lý saga.
type Event struct {
	ID          string
	SagaType    string // 'BUY_ACCOUNT'
	Payload     json.RawMessage
	Status      Status
	Retries     int
	MaxRetries  int
	NextRetryAt *time.Time
	LastError   *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
