package cashier

import "context"

// Repository là contract cho data access. Implementation cụ thể ở postgres/.
// FindByID trả (nil, nil) khi không tồn tại.
type Repository interface {
	Create(ctx context.Context, w *Withdraw) error
	FindByID(ctx context.Context, id int32) (*Withdraw, error)
	FindByUser(ctx context.Context, userID int32) ([]*Withdraw, error)
	FindAll(ctx context.Context) ([]*Withdraw, error)
	Update(ctx context.Context, w *Withdraw) error
}
