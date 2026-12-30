package finance

import (
	"time"

	pb "github.com/DANG-PH/pay-service-go/internal/protocol/pb"
)

func (f *Finance) ToProto() *pb.Finance {
	if f == nil {
		return nil
	}
	return &pb.Finance{
		Id:       f.ID,
		UserId:   f.UserID,
		Type:     f.Type,
		Amount:   f.Amount,
		CreateAt: f.CreatedAt.Format(time.RFC3339Nano),
	}
}
