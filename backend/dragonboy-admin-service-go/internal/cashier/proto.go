package cashier

import (
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
)

// ToProto convert domain → proto message (request_at/success_at dạng ISO
// string, success_at rỗng khi chưa có — khớp TS).
func (w *Withdraw) ToProto() *pb.Withdraw {
	if w == nil {
		return nil
	}
	successAt := ""
	if w.SuccessAt != nil {
		successAt = w.SuccessAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	return &pb.Withdraw{
		Id: w.ID, UserId: w.UserID, Amount: float64(w.Amount),
		BankName: w.BankName, BankNumber: w.BankNumber, BankOwner: w.BankOwner,
		Status: w.Status, FinanceId: w.FinanceID,
		RequestAt: w.RequestAt.Format("2006-01-02T15:04:05.000Z07:00"),
		SuccessAt: successAt,
	}
}

func toWithdrawProtos(ws []*Withdraw) []*pb.Withdraw {
	out := make([]*pb.Withdraw, 0, len(ws))
	for _, w := range ws {
		out = append(out, w.ToProto())
	}
	return out
}
