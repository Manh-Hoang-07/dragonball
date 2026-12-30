package editor

import (
	"context"
	"time"

	"github.com/DANG-PH/admin-service-go/internal/errs"
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreatePost(ctx context.Context, req *pb.CreatePostRequest) (*Post, error) {
	now := time.Now().UTC()
	p := &Post{
		Title: req.Title, ImageURL: req.UrlAnh, Content: req.Content,
		EditorID: req.EditorId, EditorRealname: req.EditorRealname,
		Status: "ACTIVE", CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) GetAllPosts(ctx context.Context) ([]*Post, error) {
	return s.repo.FindActive(ctx)
}

func (s *service) GetPostByID(ctx context.Context, id int32) (*Post, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errs.NotFound("Không tìm thấy bài viết")
	}
	if p.Status == "LOCKED" {
		return nil, errs.PermissionDenied("Bài viết đã bị khóa")
	}
	return p, nil
}

func (s *service) UpdatePost(ctx context.Context, req *pb.UpdatePostRequest) (*Post, error) {
	p, err := s.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errs.NotFound("Không tìm thấy bài viết")
	}
	if p.Status == "LOCKED" {
		return nil, errs.PermissionDenied("Không thể sửa bài đã bị khóa")
	}
	// TS: payload.title ?? post.title (proto3 Go không phân biệt unset —
	// giữ nguyên semantics: chỉ ghi khi field khác rỗng, trừ content/url
	// vẫn vậy vì TS cũng chỉ ?? fallback).
	if req.Title != "" {
		p.Title = req.Title
	}
	if req.UrlAnh != "" {
		p.ImageURL = req.UrlAnh
	}
	if req.Content != "" {
		p.Content = req.Content
	}
	p.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) DeletePost(ctx context.Context, id int32) (*Post, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errs.NotFound("Không tìm thấy bài viết")
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) LockPost(ctx context.Context, id int32) (*Post, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errs.NotFound("Không tìm thấy bài viết")
	}
	p.Status = "LOCKED"
	p.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) UnlockPost(ctx context.Context, id int32) (*Post, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errs.NotFound("Không tìm thấy bài viết")
	}
	p.Status = "ACTIVE"
	p.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) GetPostsByEditor(ctx context.Context, editorID int32) ([]*Post, error) {
	return s.repo.FindByEditor(ctx, editorID)
}
