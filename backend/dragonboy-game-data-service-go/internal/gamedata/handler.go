package gamedata

import (
	"context"
	"errors"

	pb "github.com/DANG-PH/game-data-service-go/internal/protocol/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Handler implement pb.GameDataServiceServer. Embed Unimplemented... để
// proto thêm RPC mới không làm build vỡ (RPC mới trả Unimplemented).
type Handler struct {
	pb.UnimplementedGameDataServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// mapErr map sentinel của service layer sang mã gRPC, giữ nguyên thông điệp.
// Nhờ Is() của typed error, message tiếng Việt vẫn tới được gateway.
func mapErr(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

// --- Map base ---

func (h *Handler) GetAllMap(ctx context.Context, _ *pb.Empty) (*pb.GetAllMapResponse, error) {
	rows, err := h.svc.ListMaps(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.GetAllMapResponse{Maps: make([]*pb.MapBase, 0, len(rows))}
	for _, m := range rows {
		resp.Maps = append(resp.Maps, m.ToProto())
	}
	return resp, nil
}

func (h *Handler) ThemMap(ctx context.Context, req *pb.ThemMapRequest) (*pb.MapBase, error) {
	m, err := h.svc.CreateMap(ctx, req.Ten)
	if err != nil {
		return nil, mapErr(err)
	}
	return m.ToProto(), nil
}

func (h *Handler) SuaMap(ctx context.Context, req *pb.SuaMapRequest) (*pb.MapBase, error) {
	m, err := h.svc.UpdateMap(ctx, req.Id, req.Ten)
	if err != nil {
		return nil, mapErr(err)
	}
	return m.ToProto(), nil
}

func (h *Handler) XoaMap(ctx context.Context, req *pb.XoaMapRequest) (*pb.Empty, error) {
	if err := h.svc.DeleteMap(ctx, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return &pb.Empty{}, nil
}

func (h *Handler) GetNpcTheoMap(ctx context.Context, req *pb.GetNpcTheoMapRequest) (*pb.GetNpcTheoMapResponse, error) {
	rows, err := h.svc.GetNpcTheoMap(ctx, req.MapId)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.GetNpcTheoMapResponse{Npcs: make([]*pb.NpcSpawn, 0, len(rows))}
	for _, s := range rows {
		resp.Npcs = append(resp.Npcs, s.ToProto())
	}
	return resp, nil
}

// --- Npc base ---

func (h *Handler) GetAllNpcBase(ctx context.Context, _ *pb.Empty) (*pb.GetAllNpcBaseResponse, error) {
	rows, err := h.svc.ListNpcBases(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.GetAllNpcBaseResponse{Npcs: make([]*pb.NpcBase, 0, len(rows))}
	for _, n := range rows {
		resp.Npcs = append(resp.Npcs, n.ToProto())
	}
	return resp, nil
}

func (h *Handler) ThemNpcBase(ctx context.Context, req *pb.ThemNpcBaseRequest) (*pb.NpcBase, error) {
	n, err := h.svc.CreateNpcBase(ctx, req.Ten, req.Loai)
	if err != nil {
		return nil, mapErr(err)
	}
	return n.ToProto(), nil
}

func (h *Handler) SuaNpcBase(ctx context.Context, req *pb.SuaNpcBaseRequest) (*pb.NpcBase, error) {
	n, err := h.svc.UpdateNpcBase(ctx, req.Id, req.Ten, req.Loai)
	if err != nil {
		return nil, mapErr(err)
	}
	return n.ToProto(), nil
}

func (h *Handler) XoaNpcBase(ctx context.Context, req *pb.XoaNpcBaseRequest) (*pb.Empty, error) {
	if err := h.svc.DeleteNpcBase(ctx, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return &pb.Empty{}, nil
}

// --- Npc spawn ---

func (h *Handler) ThemNpcSpawn(ctx context.Context, req *pb.ThemNpcSpawnRequest) (*pb.NpcSpawn, error) {
	s, err := h.svc.CreateNpcSpawn(ctx, req.NpcBaseId, req.MapId, req.X, req.Y, req.IsActive)
	if err != nil {
		return nil, mapErr(err)
	}
	return s.ToProto(), nil
}

func (h *Handler) SuaNpcSpawn(ctx context.Context, req *pb.SuaNpcSpawnRequest) (*pb.NpcSpawn, error) {
	s, err := h.svc.UpdateNpcSpawn(ctx, req.Id, req.MapId, req.X, req.Y, req.IsActive)
	if err != nil {
		return nil, mapErr(err)
	}
	return s.ToProto(), nil
}

func (h *Handler) XoaNpcSpawn(ctx context.Context, req *pb.XoaNpcSpawnRequest) (*pb.Empty, error) {
	if err := h.svc.DeleteNpcSpawn(ctx, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return &pb.Empty{}, nil
}

// --- Item base ---

func (h *Handler) GetAllItemBase(ctx context.Context, _ *pb.GetAllItemBaseRequest) (*pb.GetAllItemBaseResponse, error) {
	rows, err := h.svc.ListItemBases(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.GetAllItemBaseResponse{Items: make([]*pb.ItemBase, 0, len(rows))}
	for _, it := range rows {
		resp.Items = append(resp.Items, it.ToProto())
	}
	return resp, nil
}

func (h *Handler) ThemItemBase(ctx context.Context, req *pb.ThemItemBaseRequest) (*pb.ThemItemBaseResponse, error) {
	it, err := h.svc.CreateItemBase(ctx, req.Ten, req.Ma)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.ThemItemBaseResponse{Item: it.ToProto()}, nil
}

func (h *Handler) SuaItemBase(ctx context.Context, req *pb.SuaItemBaseRequest) (*pb.SuaItemBaseResponse, error) {
	it, err := h.svc.UpdateItemBase(ctx, req.Id, req.Ten, req.Ma)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.SuaItemBaseResponse{Item: it.ToProto()}, nil
}

func (h *Handler) XoaItemBase(ctx context.Context, req *pb.XoaItemBaseRequest) (*pb.Empty, error) {
	if err := h.svc.DeleteItemBase(ctx, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return &pb.Empty{}, nil
}

// --- Npc shop item ---

func (h *Handler) GetShopTheoNpc(ctx context.Context, req *pb.GetShopTheoNpcRequest) (*pb.GetShopTheoNpcResponse, error) {
	rows, err := h.svc.GetShopTheoNpc(ctx, req.NpcBaseId)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.GetShopTheoNpcResponse{Items: make([]*pb.NpcShopItem, 0, len(rows))}
	for _, it := range rows {
		resp.Items = append(resp.Items, it.ToProto())
	}
	return resp, nil
}

// ThemShopItem: is_active chưa gửi → true (mirror `?? true` của bản TS).
func (h *Handler) ThemShopItem(ctx context.Context, req *pb.ThemShopItemRequest) (*pb.NpcShopItem, error) {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	it := NpcShopItem{
		NpcBaseID:  req.NpcBaseId,
		ItemBaseID: req.ItemBaseId,
		Price:        req.Gia,
		CurrencyType:   req.LoaiTien,
		Tab:        req.Tab,
		IsActive:   isActive,
		StartAt:    req.StartAt,
		EndAt:      req.EndAt,
	}
	saved, err := h.svc.CreateShopItem(ctx, it)
	if err != nil {
		return nil, mapErr(err)
	}
	return saved.ToProto(), nil
}

// SuaShopItem: optional field của proto3 giữ phân biệt "không gửi" vs "gửi nil".
// proto optional int64/bool/string: nil = không gửi; *v = gửi (kể cả *0).
// Convert StartAt/EndAt sang **int64 theo ShopItemPatch.
func (h *Handler) SuaShopItem(ctx context.Context, req *pb.SuaShopItemRequest) (*pb.NpcShopItem, error) {
	patch := ShopItemPatch{
		ID:         req.Id,
		ItemBaseID: req.ItemBaseId,
		Price:        req.Gia,
		CurrencyType:   req.LoaiTien,
		Tab:        req.Tab,
		IsActive:   req.IsActive,
	}
	if req.StartAt != nil {
		v := req.StartAt
		patch.StartAt = &v
	}
	if req.EndAt != nil {
		v := req.EndAt
		patch.EndAt = &v
	}
	// Lưu ý: proto optional không truyền được giá trị "null" tường minh qua
	// gRPC (nil = không gửi). Bản TS xử lý null bằng `data.start_at != null`,
	// nhưng qua gateway hiện tại cũng chỉ truyền được số hoặc không truyền,
	// nên hành vi giữ nguyên.
	saved, err := h.svc.UpdateShopItem(ctx, patch)
	if err != nil {
		return nil, mapErr(err)
	}
	return saved.ToProto(), nil
}

func (h *Handler) XoaShopItem(ctx context.Context, req *pb.XoaShopItemRequest) (*pb.XoaShopItemResponse, error) {
	npcID, err := h.svc.DeleteShopItem(ctx, req.Id)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.XoaShopItemResponse{NpcId: npcID}, nil
}

// --- Music ---

func (h *Handler) GetAllMusic(ctx context.Context, _ *pb.Empty) (*pb.GetAllMusicResponse, error) {
	rows, err := h.svc.ListMusic(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.GetAllMusicResponse{Musics: make([]*pb.Music, 0, len(rows))}
	for _, m := range rows {
		resp.Musics = append(resp.Musics, m.ToProto())
	}
	return resp, nil
}

func (h *Handler) ThemMusic(ctx context.Context, req *pb.ThemMusicRequest) (*pb.Music, error) {
	m, err := h.svc.CreateMusic(ctx, req.Name, req.FileUrl, req.Hash)
	if err != nil {
		return nil, mapErr(err)
	}
	return m.ToProto(), nil
}

func (h *Handler) SuaMusic(ctx context.Context, req *pb.SuaMusicRequest) (*pb.Music, error) {
	patch := MusicPatch{
		ID:      req.Id,
		Name:    req.Name,
		FileURL: req.FileUrl,
		Hash:    req.Hash,
		Status:  req.Status,
	}
	m, err := h.svc.UpdateMusic(ctx, patch)
	if err != nil {
		return nil, mapErr(err)
	}
	return m.ToProto(), nil
}

func (h *Handler) XoaMusic(ctx context.Context, req *pb.XoaMusicRequest) (*pb.Empty, error) {
	if err := h.svc.DeleteMusic(ctx, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return &pb.Empty{}, nil
}
