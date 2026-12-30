package item

import (
	"strconv"
	"time"

	pb "github.com/DANG-PH/item-service-go/internal/protocol/pb"
)

// Item là domain model — không có DB tag, không biết gì về GORM/proto.
// Layer khác (handler / repository) sẽ map qua/lại với type cụ thể của họ.
type Item struct {
	ID                 int32
	ItemCode           string
	Name               string
	Type               string
	Description        string
	Quantity           int32
	Planet             string
	ActivationSet      string
	CrystalStars       int32
	CrystalStarsEnhance int32
	Level              int32
	// DB lưu float (bản TS @Column('float')), proto là int32.
	// Giữ float64 ở domain để không mất chính xác khi đọc/ghi DB,
	// việc ép int32 chỉ xảy ra ở biên proto ↔ domain.
	ExpiresAt     *time.Time
	RequiredPower int64
	TextureURL    string
	Position      string
	Stats         string
	UserID        int32
	Uuid          string
}

// parseInt64Lenient parse chuỗi số nguyên (rỗng/không hợp lệ -> 0).
func parseInt64Lenient(s string) int64 {
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

// expiresAtToInt32 map cột expires_at (timestamptz) sang proto int32 (giây kể từ Unix epoch).
func expiresAtToInt32(t *time.Time) int32 {
	if t == nil {
		return 0
	}
	return int32(t.Unix())
}

// FromProto convert proto message → domain.
func FromProto(p *pb.Item) Item {
	if p == nil {
		return Item{}
	}
	return Item{
		ID:                  p.Id,
		ItemCode:            p.MaItem,
		Name:                p.Ten,
		Type:                p.Loai,
		Description:         p.MoTa,
		Quantity:            p.SoLuong,
		Planet:              p.HanhTinh,
		ActivationSet:       p.SetKichHoat,
		CrystalStars:        p.SoSaoPhaLe,
		CrystalStarsEnhance: p.SoSaoPhaLeCuongHoa,
		Level:               p.SoCap,
		RequiredPower:       parseInt64Lenient(p.SucManhYeuCau),
		TextureURL:          p.LinkTexture,
		Position:            p.ViTri,
		Stats:               p.Chiso,
		UserID:              p.UserId,
		Uuid:                p.Uuid,
	}
}

// ToProto convert domain → proto message.
func (i Item) ToProto() *pb.Item {
	return &pb.Item{
		Id:                  i.ID,
		MaItem:              i.ItemCode,
		Ten:                 i.Name,
		Loai:                i.Type,
		MoTa:                i.Description,
		SoLuong:             i.Quantity,
		HanhTinh:            i.Planet,
		SetKichHoat:         i.ActivationSet,
		SoSaoPhaLe:          i.CrystalStars,
		SoSaoPhaLeCuongHoa:  i.CrystalStarsEnhance,
		SoCap:               i.Level,
		HanSuDung:           expiresAtToInt32(i.ExpiresAt),
		SucManhYeuCau:       strconv.FormatInt(i.RequiredPower, 10),
		LinkTexture:         i.TextureURL,
		ViTri:               i.Position,
		Chiso:               i.Stats,
		UserId:              i.UserID,
		Uuid:                i.Uuid,
	}
}
