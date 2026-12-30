package saga

import "context"

// Repository là contract cho data access. Implementation cụ thể ở postgres/.
// FindByID trả (nil, nil) khi chưa có state — executeSagaSteps khởi tạo.
type Repository interface {
	FindByID(ctx context.Context, sagaID string) (*State, error)
	Create(ctx context.Context, s *State) error
	UpdatePhase(ctx context.Context, sagaID string, phase Phase) error
	UpdateCompletedSteps(ctx context.Context, sagaID string, steps []string) error
	// ResetForRetry mirror compensation hoàn tất: phase=FORWARD,
	// attempt+1, completed_steps=[].
	ResetForRetry(ctx context.Context, sagaID string) error
}
