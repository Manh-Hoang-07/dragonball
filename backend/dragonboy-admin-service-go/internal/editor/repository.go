package editor

import "context"

// Repository là contract cho data access. Implementation cụ thể ở postgres/.
// FindByID trả (nil, nil) khi không tồn tại — service quyết định throw hay không.
type Repository interface {
	Create(ctx context.Context, p *Post) error
	FindByID(ctx context.Context, id int32) (*Post, error)
	FindActive(ctx context.Context) ([]*Post, error)
	FindByEditor(ctx context.Context, editorID int32) ([]*Post, error)
	Update(ctx context.Context, p *Post) error
	Delete(ctx context.Context, id int32) error
}
