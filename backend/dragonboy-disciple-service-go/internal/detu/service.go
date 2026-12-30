package detu

import (
	"context"
	"errors"
)

// ErrNotFound — sentinel error để handler nhận biết và convert sang
// codes.NotFound cho client gRPC. Tách riêng để service không cần
// biết gì về gRPC status code (layer separation).
var ErrNotFound = errors.New("detu not found")

// ErrAlreadyExists — tương tự, map sang codes.AlreadyExists.
var ErrAlreadyExists = errors.New("user already has a detu")

// Service là contract của business logic layer.
// Handler depend vào interface này, không depend trực tiếp vào implementation.
type Service interface {
	SaveGameDeTu(ctx context.Context, userID int32, sucManh int64) error
	CreateDeTu(ctx context.Context, userID int32, sucManh int64) error
	GetDeTuByUserID(ctx context.Context, userID int32) (*DeTu, error)
}
