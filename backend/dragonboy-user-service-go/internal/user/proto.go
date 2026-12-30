package user

import pb "github.com/DANG-PH/user-service-go/internal/protocol/pb"

// Mapping domain <-> proto. Handler chỉ gọi các hàm này, không tự map.

func (u *User) ToProto() *pb.User {
	if u == nil {
		return nil
	}
	p := &pb.User{
		Id:       int32(u.ID),
		AuthId:   u.AuthID,
		GameName: u.GameName,
	}
	if u.Stats != nil {
		p.Vang = u.Stats.Vang
		p.Ngoc = u.Stats.Ngoc
		p.SucManh = u.Stats.SucManh
		p.VangNapTuWeb = u.Stats.VangNapTuWeb
		p.NgocNapTuWeb = u.Stats.NgocNapTuWeb
		p.DaVaoTaiKhoanLanDau = u.Stats.DaVaoTaiKhoanLanDau
		p.CoDeTu = u.Stats.CoDeTu
	}
	if u.Position != nil {
		p.X = int32(u.Position.X)
		p.Y = int32(u.Position.Y)
		p.MapHienTai = u.Position.MapHienTai
	}
	if u.Items != nil {
		for _, it := range u.Items {
			p.DanhSachVatPhamWeb = append(p.DanhSachVatPhamWeb, int32(it.ItemID))
		}
	}
	return p
}

// FromProtoSaveGame mirror bản TS: đọc các field từ req.user.
// Lưu ý proto User không có AvatarUrl/GameName (GetProfile spread 3 entity
// vào 1 object, nhưng proto User không chứa avatarUrl — TS trả thêm field
// thừa, client bỏ qua; Go chỉ map đúng field có trong proto).
func FromProtoSaveGame(p *pb.User) *User {
	if p == nil {
		return nil
	}
	return &User{
		AuthID: p.AuthId,
		Stats: &GameStats{
			Vang: p.Vang, Ngoc: p.Ngoc, SucManh: p.SucManh,
			DaVaoTaiKhoanLanDau: p.DaVaoTaiKhoanLanDau, CoDeTu: p.CoDeTu,
		},
		Position: &Position{X: float64(p.X), Y: float64(p.Y), MapHienTai: p.MapHienTai},
	}
}

func (t TopEntry) ToProto() *pb.UserBxh {
	return &pb.UserBxh{
		Vang: t.Vang, Ngoc: t.Ngoc, SucManh: t.SucManh,
		GameName: t.GameName, AvatarUrl: t.Avatar,
	}
}

func balanceResp(s *GameStats) *pb.BalanceResponse {
	if s == nil {
		return &pb.BalanceResponse{}
	}
	return &pb.BalanceResponse{
		VangNapTuWeb: uint64(s.VangNapTuWeb),
		NgocNapTuWeb: uint64(s.NgocNapTuWeb),
	}
}
