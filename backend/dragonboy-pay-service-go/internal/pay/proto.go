package pay

import (
	"time"

	pb "github.com/DANG-PH/pay-service-go/internal/protocol/pb"
)

// Map domain model sang proto. Handler chỉ gọi ToProto(), không tự map field.
func (p *Pay) ToProto() *pb.Pay {
	if p == nil {
		return nil
	}
	return &pb.Pay{
		Id:        p.ID,
		UserId:    p.UserID,
		Balance:   p.Balance,
		Status:    p.Status,
		UpdatedAt: p.UpdatedAt.Format(time.RFC3339Nano),
	}
}

func (r *PayResult) ToProto() *pb.PayResponse {
	return &pb.PayResponse{Pay: r.Pay.ToProto(), Message: r.Message}
}
