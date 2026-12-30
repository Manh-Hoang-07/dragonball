package detu

import (
	"context"
	"errors"

	pb "github.com/DANG-PH/disciple-service-go/internal/protocol/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Handler implement pb.DeTuServiceServer (interface gen từ proto).
//
// Embed UnimplementedDeTuServiceServer là pattern bắt buộc của gRPC-Go
// (forward compatibility): khi proto thêm RPC mới mà handler chưa kịp implement,
// code vẫn compile được — RPC mới sẽ trả về codes.Unimplemented thay vì crash.
type Handler struct {
	pb.UnimplementedDeTuServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// SaveGameDeTu mirror bản TS: NOT_FOUND "Chưa có đệ tử", message thành công giữ nguyên.
func (h *Handler) SaveGameDeTu(ctx context.Context, req *pb.SaveGameDeTuRequest) (*pb.SaveGameDeTuResponse, error) {
	if err := h.svc.SaveGameDeTu(ctx, req.UserId, req.SucManh); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, status.Error(codes.NotFound, "Chưa có đệ tử")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.SaveGameDeTuResponse{Message: "Cập nhật dữ liệu đệ tử thành công"}, nil
}

// CreateDeTu mirror bản TS: ALREADY_EXISTS "User đã có đệ tử, không thể tạo mới".
func (h *Handler) CreateDeTu(ctx context.Context, req *pb.CreateDeTuRequest) (*pb.CreateDeTuResponse, error) {
	if err := h.svc.CreateDeTu(ctx, req.UserId, req.SucManh); err != nil {
		if errors.Is(err, ErrAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, "User đã có đệ tử, không thể tạo mới")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.CreateDeTuResponse{Message: "Tạo đệ tử mới thành công"}, nil
}

// GetDeTuByUserId mirror bản TS: không tìm thấy thì trả detu = nil (undefined),
// không throw. Proto3: field nil ở đây không phân biệt được với "chưa set".
func (h *Handler) GetDeTuByUserId(ctx context.Context, req *pb.GetDeTuRequest) (*pb.DeTuResponse, error) {
	d, err := h.svc.GetDeTuByUserID(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &pb.DeTuResponse{}
	if d != nil {
		resp.Detu = d.ToProto()
	}
	return resp, nil
}
