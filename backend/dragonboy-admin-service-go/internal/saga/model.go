package saga

import "time"

// Phase của saga BUY_ACCOUNT (TS enum SagaPhase + saga-state.entity.ts).
type Phase string

const (
	PhaseForward      Phase = "FORWARD"
	PhaseCompensating Phase = "COMPENSATING"
	PhaseDone         Phase = "DONE"
	PhaseFailed       Phase = "FAILED"
)

// State là domain model — mirror @Entity('saga_state') (saga-state.entity.ts).
type State struct {
	SagaID           string
	Phase            Phase
	Attempt          int
	CompletedSteps   []string
	OriginalPassword *string
	OriginalEmail    *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
