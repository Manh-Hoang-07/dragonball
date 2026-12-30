package editor

import (
	"context"

	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

// Service là contract của business logic layer (mirror editor.service.ts).
type Service interface {
	CreatePost(ctx context.Context, req *pb.CreatePostRequest) (*Post, error)
	GetAllPosts(ctx context.Context) ([]*Post, error)
	GetPostByID(ctx context.Context, id int32) (*Post, error)
	UpdatePost(ctx context.Context, req *pb.UpdatePostRequest) (*Post, error)
	DeletePost(ctx context.Context, id int32) (*Post, error)
	LockPost(ctx context.Context, id int32) (*Post, error)
	UnlockPost(ctx context.Context, id int32) (*Post, error)
	GetPostsByEditor(ctx context.Context, editorID int32) ([]*Post, error)
}
