package finance

import "context"

// Repository là contract cho data access. Implementation cụ thể ở postgres/.
type Repository interface {
	Create(ctx context.Context, f *Finance) error
	FindByUserID(ctx context.Context, userID int32) ([]Finance, error)
	ListAll(ctx context.Context) ([]Finance, error)
}
