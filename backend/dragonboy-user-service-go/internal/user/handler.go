package user

import (
	"context"
	"errors"
	"strings"

	pb "github.com/DANG-PH/user-service-go/internal/protocol/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Handler implement pb.UserServiceServer.
// Embed UnimplementedUserServiceServer để forward-compatible với proto mới.
type Handler struct {
	pb.UnimplementedUserServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

// mapErr chuyển sentinel error của service sang gRPC code, giữ nguyên
// thông điệp tiếng Việt của bản TS. Bản TS dùng status.UNAUTHENTICATED
// (16) cho hầu hết lỗi; FAILED_PRECONDITION (9) cho thiếu balance/item.
// GetPosition/SavePosition của TS throw plain Error → Go map sang Internal.
func mapErr(err error) error {
	switch {
	case errors.Is(err, ErrUserNotFound):
		return status.Error(codes.Unauthenticated, "User không tồn tại")
	case errors.Is(err, ErrInvalidAmount):
		return status.Error(codes.Unauthenticated, "Số tiền phải lớn hơn 0")
	case errors.Is(err, ErrInvalidBalanceType):
		return status.Error(codes.Unauthenticated, "Loại balance không hợp lệ")
	case errors.Is(err, ErrInvalidRequest):
		return status.Error(codes.Unauthenticated, "Username hoặc itemId không tìm thấy")
	case errors.Is(err, ErrInsufficientBalance):
		return status.Error(codes.FailedPrecondition, "Số dư không đủ để mua đồ")
	case errors.Is(err, ErrPositionNotFound):
		return status.Error(codes.Internal, "User position not found")
	}
	// Lỗi thiếu vàng/ngọc nạp + thiếu item: đã chứa thông điệp đầy đủ từ service.
	if strings.HasPrefix(err.Error(), "Không đủ vàng nạp") ||
		strings.HasPrefix(err.Error(), "Không đủ ngọc nạp") ||
		strings.HasPrefix(err.Error(), "vàng bị trừ phải > 0") ||
		strings.HasPrefix(err.Error(), "ngọc bị trừ phải > 0") {
		return status.Error(codes.Unauthenticated, err.Error())
	}
	if strings.HasPrefix(err.Error(), "User không đủ item") {
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	return status.Error(codes.Internal, err.Error())
}

func (h *Handler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	if err := h.svc.Register(ctx, req.Id, req.GameName); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.RegisterResponse{Success: true}, nil
}

func (h *Handler) GetProfile(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {
	u, err := h.svc.GetProfile(ctx, req.Id)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.UserResponse{User: u.ToProto()}, nil
}

func (h *Handler) SaveGame(ctx context.Context, req *pb.SaveGameRequest) (*pb.SaveGameResponse, error) {
	if err := h.svc.SaveGame(ctx, FromProtoSaveGame(req.User)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.SaveGameResponse{Message: "Lưu dữ liệu game thành công!"}, nil
}

func (h *Handler) GetBalance(ctx context.Context, req *pb.UsernameRequest) (*pb.BalanceResponse, error) {
	s, err := h.svc.GetBalance(ctx, req.Id)
	if err != nil {
		return nil, mapErr(err)
	}
	return balanceResp(s), nil
}

func (h *Handler) UseVangNapTuWeb(ctx context.Context, req *pb.UseBalanceRequest) (*pb.BalanceResponse, error) {
	s, err := h.svc.UseVangNapTuWeb(ctx, req.Id, int64(req.Amount))
	if err != nil {
		return nil, mapErr(err)
	}
	return balanceResp(s), nil
}

func (h *Handler) UseNgocNapTuWeb(ctx context.Context, req *pb.UseBalanceRequest) (*pb.BalanceResponse, error) {
	s, err := h.svc.UseNgocNapTuWeb(ctx, req.Id, int64(req.Amount))
	if err != nil {
		return nil, mapErr(err)
	}
	return balanceResp(s), nil
}

func (h *Handler) UpdateBalance(ctx context.Context, req *pb.UpdateBalanceRequest) (*pb.BalanceResponse, error) {
	s, err := h.svc.UpdateBalance(ctx, req.Id, req.Type, req.Amount)
	if err != nil {
		return nil, mapErr(err)
	}
	return balanceResp(s), nil
}

func (h *Handler) AddVangNapTuWeb(ctx context.Context, req *pb.AddBalanceRequest) (*pb.BalanceResponse, error) {
	s, err := h.svc.AddVangNapTuWeb(ctx, req.Id, req.Amount)
	if err != nil {
		return nil, mapErr(err)
	}
	return balanceResp(s), nil
}

func (h *Handler) AddNgocNapTuWeb(ctx context.Context, req *pb.AddBalanceRequest) (*pb.BalanceResponse, error) {
	s, err := h.svc.AddNgocNapTuWeb(ctx, req.Id, req.Amount)
	if err != nil {
		return nil, mapErr(err)
	}
	return balanceResp(s), nil
}

func (h *Handler) GetTop10BySucManh(ctx context.Context, _ *pb.Empty) (*pb.UserListResponse, error) {
	entries, err := h.svc.GetTop10BySucManh(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &pb.UserListResponse{}
	for _, e := range entries {
		resp.Users = append(resp.Users, e.ToProto())
	}
	return resp, nil
}

func (h *Handler) GetTop10ByVang(ctx context.Context, _ *pb.Empty) (*pb.UserListResponse, error) {
	entries, err := h.svc.GetTop10ByVang(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &pb.UserListResponse{}
	for _, e := range entries {
		resp.Users = append(resp.Users, e.ToProto())
	}
	return resp, nil
}

func (h *Handler) AddItemWeb(ctx context.Context, req *pb.AddItemRequest) (*pb.MessageResponse, error) {
	msg, err := h.svc.AddItemWeb(ctx, req.Id, req.ItemId)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.MessageResponse{Message: msg}, nil
}

func (h *Handler) GetItemsWeb(ctx context.Context, req *pb.UsernameRequest) (*pb.ItemListResponse, error) {
	items, err := h.svc.GetItemsWeb(ctx, req.Id)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.ItemListResponse{}
	for _, it := range items {
		resp.ItemWebs = append(resp.ItemWebs, &pb.ItemWeb{ItemId: int32(it.ItemID), Price: it.Price})
	}
	return resp, nil
}

func (h *Handler) UseItemWeb(ctx context.Context, req *pb.UseItemRequest) (*pb.UseItemResponse, error) {
	if err := h.svc.UseItemWeb(ctx, req.Id, req.ItemIds); err != nil {
		return nil, mapErr(err)
	}
	// TS trả lại đúng list itemIds đã dùng.
	return &pb.UseItemResponse{SuccessItemIds: req.ItemIds}, nil
}

func (h *Handler) GetPosition(ctx context.Context, req *pb.GetPositionRequest) (*pb.GetPositionResponse, error) {
	pos, gameName, err := h.svc.GetPosition(ctx, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.GetPositionResponse{
		X: int32(pos.X), Y: int32(pos.Y), Map: pos.MapHienTai, GameName: gameName,
	}, nil
}

func (h *Handler) SavePosition(ctx context.Context, req *pb.SavePositionRequest) (*pb.SavePositionResponse, error) {
	if err := h.svc.SavePosition(ctx, req.UserId, req.X, req.Y, req.Map); err != nil {
		return nil, mapErr(err)
	}
	return &pb.SavePositionResponse{Success: true}, nil
}
