package partner

import "context"

// Repository là contract cho data access. Implementation cụ thể ở postgres/.
// Find* trả (nil, nil) khi không tồn tại.
type Repository interface {
	FindByID(ctx context.Context, id int32) (*Account, error)
	FindByUsername(ctx context.Context, username string) (*Account, error)
	// FindActivePaged mirror getAllActiveAccounts: status='ACTIVE',
	// description LIKE %search%, order createdAt DESC, take/skip.
	FindActivePaged(ctx context.Context, search string, limit, offset int) ([]*Account, int64, error)
	FindByPartnerPaged(ctx context.Context, partnerID int32, search string, limit, offset int) ([]*Account, int64, error)
	FindSoldByBuyer(ctx context.Context, buyerID int32) ([]*Account, error)
	Create(ctx context.Context, a *Account) error
	Update(ctx context.Context, a *Account) error
	Delete(ctx context.Context, id int32) error
	// MarkSoldByID mirror runForward 'markSold': chỉ update khi status='PENDING'
	// → status='SOLD', password=newPassword.
	MarkSold(ctx context.Context, id int32, newPassword string) error
	// ResetToActive mirror handleSagaFailure: chỉ reset khi status='PENDING'
	// → status='ACTIVE', buyer_id=null.
	ResetToActive(ctx context.Context, id int32) error
	// BeginBuyAccountSaga mirror manager.transaction trong buyAccountSaga:
	// pessimistic lock (SELECT ... FOR UPDATE) → kiểm tra ACTIVE → mark PENDING
	// + ghi outbox row trong cùng transaction → commit. Trả (outboxID, error).
	BeginBuyAccountSaga(ctx context.Context, payload BuyAccountPayload) (string, error)
}
