package cashier

import "time"

// Withdraw là domain model — mirror @Entity('withdraw_money') (cashier.entity.ts).
type Withdraw struct {
	ID         int32
	UserID     int32
	Amount     float64
	BankName   string
	BankNumber string
	BankOwner  string
	Status     string // PENDING, SUCCESS, ERROR
	FinanceID  int32  // ai duyệt (0 khi chưa duyệt — TS nullable)
	RequestAt  time.Time
	SuccessAt  *time.Time // nil khi chưa thành công
}
