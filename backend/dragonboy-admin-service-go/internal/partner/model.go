package partner

import "time"

// Account là domain model — mirror @Entity('accounts_sell') (partner.entity.ts).
// Lưu ý: dump pg có price integer; entity TS price number. Proto dùng double.
type Account struct {
	ID          int32
	Username    string
	Password    string
	Url         string
	Description string
	Price       float64
	Status      string // ACTIVE, PENDING, SOLD
	PartnerID   int32
	BuyerID     *int32 // nil khi chưa bán (TS nullable)
	CreatedAt   time.Time
	Version     int32 // @VersionColumn optimistic lock
}

// BuyAccountPayload là payload JSON lưu trong outbox_events.payload
// (TS: {...payload, accountPrice, newPassword, idemKeys}).
type BuyAccountPayload struct {
	ID           int32    `json:"id"`
	UserID       int32    `json:"userId"`
	Username     string   `json:"username"`
	AccountPrice float64  `json:"accountPrice"`
	NewPassword  string   `json:"newPassword"`
	IdemKeys     IdemKeys `json:"idemKeys"`
}

type IdemKeys struct {
	ChangePass    string `json:"changePass"`
	ChangeEmail   string `json:"changeEmail"`
	DeductBuyer   string `json:"deductBuyer"`
	CreditPartner string `json:"creditPartner"`
}
