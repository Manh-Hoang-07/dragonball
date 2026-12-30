package editor

import (
	"context"

	"github.com/DANG-PH/admin-service-go/internal/errs"
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

// Handler implement pb.EditorServiceServer (gen từ proto/admin.proto).
type Handler struct {
	pb.UnimplementedEditorServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreatePost(ctx context.Context, req *pb.CreatePostRequest) (*pb.PostResponse, error) {
	p, err := h.svc.CreatePost(ctx, req)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.PostResponse{Post: p.ToProto()}, nil
}

func (h *Handler) GetAllPosts(ctx context.Context, _ *pb.Empty) (*pb.ListPostResponse, error) {
	posts, err := h.svc.GetAllPosts(ctx)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.ListPostResponse{Posts: toPostProtos(posts)}, nil
}

func (h *Handler) GetPostById(ctx context.Context, req *pb.GetPostByIdRequest) (*pb.PostResponse, error) {
	p, err := h.svc.GetPostByID(ctx, req.Id)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.PostResponse{Post: p.ToProto()}, nil
}

func (h *Handler) UpdatePost(ctx context.Context, req *pb.UpdatePostRequest) (*pb.PostResponse, error) {
	p, err := h.svc.UpdatePost(ctx, req)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.PostResponse{Post: p.ToProto()}, nil
}

func (h *Handler) DeletePost(ctx context.Context, req *pb.DeletePostRequest) (*pb.PostResponse, error) {
	p, err := h.svc.DeletePost(ctx, req.Id)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.PostResponse{Post: p.ToProto()}, nil
}

func (h *Handler) LockPost(ctx context.Context, req *pb.UpdatePostStatusRequest) (*pb.PostResponse, error) {
	p, err := h.svc.LockPost(ctx, req.Id)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.PostResponse{Post: p.ToProto()}, nil
}

func (h *Handler) UnlockPost(ctx context.Context, req *pb.UpdatePostStatusRequest) (*pb.PostResponse, error) {
	p, err := h.svc.UnlockPost(ctx, req.Id)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.PostResponse{Post: p.ToProto()}, nil
}

func (h *Handler) GetPostsByEditor(ctx context.Context, req *pb.GetPostsByEditorRequest) (*pb.ListPostResponse, error) {
	posts, err := h.svc.GetPostsByEditor(ctx, req.EditorId)
	if err != nil {
		return nil, errs.Translate(err)
	}
	return &pb.ListPostResponse{Posts: toPostProtos(posts)}, nil
}
