package detu

import (
	pb "github.com/DANG-PH/disciple-service-go/internal/protocol/pb"
)

// DeTu là domain model — không có DB tag, không biết gì về GORM/proto.
// Layer khác (handler / repository) sẽ map qua/lại với type cụ thể của họ.
type DeTu struct {
	ID      int32
	UserId  int32
	SucManh int64
}

// FromProto convert proto message → domain.
func FromProto(p *pb.DeTu) DeTu {
	if p == nil {
		return DeTu{}
	}
	return DeTu{
		ID:      p.Id,
		UserId:  p.UserId,
		SucManh: p.SucManh,
	}
}

// ToProto convert domain → proto message.
func (d DeTu) ToProto() *pb.DeTu {
	return &pb.DeTu{
		Id:      d.ID,
		UserId:  d.UserId,
		SucManh: d.SucManh,
	}
}
