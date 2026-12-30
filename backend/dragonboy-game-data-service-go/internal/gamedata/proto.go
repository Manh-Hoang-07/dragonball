package gamedata

import pb "github.com/DANG-PH/game-data-service-go/internal/protocol/pb"

// Map domain model sang proto message. Handler chỉ gọi ToProto(),
// không tự map field — tránh lệch tên giữa các RPC.

func (m MapBase) ToProto() *pb.MapBase {
	return &pb.MapBase{Id: m.ID, Ten: m.Name}
}

func (n NpcBase) ToProto() *pb.NpcBase {
	return &pb.NpcBase{Id: n.ID, Ten: n.Name, Loai: n.Type}
}

func (s NpcSpawn) ToProto() *pb.NpcSpawn {
	return &pb.NpcSpawn{
		Id:        s.ID,
		NpcBaseId: s.NpcBaseID,
		TenNpc:    s.NpcName,
		LoaiNpc:   s.NpcType,
		MapId:     s.MapID,
		TenMap:    s.MapName,
		X:         s.X,
		Y:         s.Y,
		IsActive:  s.IsActive,
	}
}

func (it ItemBase) ToProto() *pb.ItemBase {
	return &pb.ItemBase{Id: it.ID, Ten: it.Name, Ma: it.Code}
}

func (it NpcShopItem) ToProto() *pb.NpcShopItem {
	m := &pb.NpcShopItem{
		Id:         it.ID,
		NpcBaseId:  it.NpcBaseID,
		TenNpc:     it.NpcName,
		ItemBaseId: it.ItemBaseID,
		TenItem:    it.ItemName,
		MaItem:     it.ItemCode,
		Gia:        it.Price,
		LoaiTien:   it.CurrencyType,
		Tab:        it.Tab,
		IsActive:   it.IsActive,
	}
	// Proto optional: chỉ set khi có giá trị, để client phân biệt được
	// "chưa đặt thời hạn" với "đặt 0".
	if it.StartAt != nil {
		v := *it.StartAt
		m.StartAt = &v
	}
	if it.EndAt != nil {
		v := *it.EndAt
		m.EndAt = &v
	}
	return m
}

func (m Music) ToProto() *pb.Music {
	return &pb.Music{
		Id:      m.ID,
		Name:    m.Name,
		FileUrl: m.FileURL,
		Hash:    m.Hash,
		Status:  m.Status,
	}
}
