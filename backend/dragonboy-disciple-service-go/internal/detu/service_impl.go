package detu

import (
	"context"
)

// service là implementation của Service interface.
// Chữ thường (unexported) — bên ngoài chỉ thấy interface qua NewService.
type service struct {
	repo Repository
}

// NewService trả về interface, không trả về *service.
// Constructor pattern này giúp caller (app.go) chỉ depend vào contract.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetDeTuByUserID(ctx context.Context, userID int32) (*DeTu, error) {
	return s.repo.FindByUserID(ctx, userID)
}

// SaveGameDeTu mirror bản TS: không có đệ tử thì NOT_FOUND;
// chỉ cập nhật sucManh, các field khác giữ nguyên.
func (s *service) SaveGameDeTu(ctx context.Context, userID int32, sucManh int64) error {
	existing, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	existing.SucManh = sucManh
	return s.repo.Save(ctx, existing)
}

// CreateDeTu mirror bản TS: đã có đệ tử thì ALREADY_EXISTS;
// sucManh mặc định 2000 (khớp @Column({default: 2000}) và `data.sucManh ?? 2000`).
func (s *service) CreateDeTu(ctx context.Context, userID int32, sucManh int64) error {
	existing, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if existing != nil {
		return ErrAlreadyExists
	}
	newDeTu := DeTu{
		UserId:  userID,
		SucManh: sucManh,
	}
	return s.repo.Save(ctx, &newDeTu)
}
