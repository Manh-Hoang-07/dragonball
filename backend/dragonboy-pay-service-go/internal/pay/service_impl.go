package pay

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"net/url"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// service là implementation của Service interface (unexported — chỉ thấy
// interface qua NewService).
type service struct {
	repo    Repository
	finance FinanceRecorder // có thể nil nếu app chưa gắn; handleCasso skip log lỗi như TS catch
	log     *slog.Logger
}

func NewService(repo Repository, finance FinanceRecorder, log *slog.Logger) Service {
	if log == nil {
		log = slog.Default()
	}
	return &service{repo: repo, finance: finance, log: log}
}

// getPayByUserID mirror pay.service.ts#getPayByUserId (NOT_FOUND message).
func (s *service) GetPayByUserID(ctx context.Context, userID int32) (*PayResult, error) {
	p, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, &NotFoundError{Msg: "Không tìm thấy ví của user"}
	}
	return &PayResult{Pay: p, Message: "Lấy ví thành công"}, nil
}

// UpdateMoney mirror pay.service.ts#updateMoney — GIỮ NGUYÊN thứ tự:
//  0. thiếu key -> INVALID_ARGUMENT 'Thiếu idempotency key'
//     transaction READ COMMITTED:
//     STEP 1 claim key (insert response null, expires +24h), duplicate -> bỏ qua
//     STEP 2 lock row idempotency (FOR UPDATE); không có -> INTERNAL
//     STEP 3 đã có response -> trả cached response
//     STEP 4 lock ví (FOR UPDATE); không có -> NOT_FOUND; locked -> PERMISSION_DENIED
//     STEP 5 tính số dư mới; không finite -> INVALID_ARGUMENT; <0 -> FAILED_PRECONDITION
//     STEP 6 update ví (tien = String(newMoney), updatedAt = now)
//     STEP 7 build response 'Cập nhật số dư thành công'
//     STEP 8 cache response vào idempotency row
func (s *service) UpdateMoney(ctx context.Context, userID int32, amount int64, idempotencyKey string) (*PayResult, error) {
	if idempotencyKey == "" {
		return nil, &InvalidArgumentError{Msg: "Thiếu idempotency key"}
	}

	var result *PayResult
	err := s.repo.UpdateMoneyTransaction(ctx, func(tx *gorm.DB) error {
		// STEP 1: claim key trước. Duplicate => request trước đã tạo row, bỏ qua.
		expiresAt := time.Now().Add(24 * time.Hour)
		if err := s.repo.ClaimIdempotencyKey(ctx, tx, idempotencyKey, expiresAt); err != nil && !errors.Is(err, ErrDuplicateKey) {
			return err
		}

		// STEP 2: lock row idempotency; request cùng key khác phải chờ.
		idem, err := s.repo.LockIdempotencyKey(ctx, tx, idempotencyKey)
		if err != nil {
			return err
		}
		if idem == nil {
			return &InternalError{Msg: "Không tìm thấy idempotency key"}
		}

		// STEP 3: đã xử lý trước đó -> trả cached response.
		if len(idem.Response) > 0 {
			cached, derr := DecodeCachedResponse(idem.Response)
			if derr != nil {
				return fmt.Errorf("decode cached idempotency response: %w", derr)
			}
			if cached.Pay != nil {
				// Cập nhật lại UpdatedAt: TS trả thẳng cached object (giữ nguyên),
				// nên không sửa field nào ở đây.
				result = &PayResult{
					Pay: &Pay{
						ID:        cached.Pay.ID,
						UserID:    cached.Pay.UserID,
						Tien:      cached.Pay.Tien,
						Status:    cached.Pay.Status,
						UpdatedAt: parseRFC3339(cached.Pay.UpdatedAt),
					},
					Message: cached.Message,
				}
			}
			return nil
		}

		// STEP 4: lock ví user.
		p, err := s.repo.LockPayByUserID(ctx, tx, userID)
		if err != nil {
			return err
		}
		if p == nil {
			return &NotFoundError{Msg: "Không tìm thấy ví của user"}
		}
		if p.Status == "locked" {
			return &PermissionDeniedError{Msg: "Ví của bạn đã bị khóa"}
		}

		// STEP 5: tính số dư mới. TS: Number(pay.tien), Number(data.amount),
		// kiểm tra Number.isFinite cả hai. Ở Go amount là int64 (finite),
		// nên chỉ tien có thể không parse được -> INVALID_ARGUMENT.
		currentMoney, perr := strconv.ParseFloat(p.Tien, 64)
		if perr != nil || math.IsNaN(currentMoney) || math.IsInf(currentMoney, 0) {
			return &InvalidArgumentError{Msg: "Giá trị tiền không hợp lệ"}
		}
		delta := float64(amount)
		if !finite64(delta) {
			return &InvalidArgumentError{Msg: "Giá trị tiền không hợp lệ"}
		}
		newMoney := currentMoney + delta
		if newMoney < 0 {
			return &FailedPreconditionError{Msg: "Số dư không đủ"}
		}

		// STEP 6: update ví. TS: pay.tien = String(newMoney) — giữ nguyên
		// định dạng số của JS (vd 100000 -> "100000", 1.5 -> "1.5").
		p.Tien = jsNumberString(newMoney)
		p.UpdatedAt = time.Now()
		if err := s.repo.SavePayInTx(ctx, tx, p); err != nil {
			return err
		}

		// STEP 7: build response.
		resp := &PayResult{Pay: p, Message: "Cập nhật số dư thành công"}

		// STEP 8: cache response vào idempotency row.
		idem.Response, _ = EncodeCachedResponse(CachedResponse{
			Pay: &CachedPay{
				ID:        p.ID,
				UserID:    p.UserID,
				Tien:      p.Tien,
				Status:    p.Status,
				UpdatedAt: p.UpdatedAt.Format(time.RFC3339Nano),
			},
			Message: resp.Message,
		})
		if err := s.repo.SaveIdempotencyKeyInTx(ctx, tx, idem); err != nil {
			return err
		}

		result = resp
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func finite64(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// jsNumberString mirror JS String(number): số nguyên thì không có ".0",
// số thập phân thì dùng decimal ngắn nhất (như strconv.FormatFloat 'g' -1).
func jsNumberString(v float64) string {
	if v == math.Trunc(v) && !math.IsInf(v, 0) && !math.IsNaN(v) {
		// FormatFloat 'f' để tránh 1e+06 của 'g' với số nguyên lớn.
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func parseRFC3339(s string) time.Time {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return time.Time{}
}

// UpdateStatus mirror pay.service.ts#updateStatus: không lock, không kiểm
// tra locked; message `Đã khóa ví` / `Đã mở khóa ví` theo status.
func (s *service) UpdateStatus(ctx context.Context, userID int32, status string) (*PayResult, error) {
	p, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, &NotFoundError{Msg: "Không tìm thấy ví của user"}
	}
	p.Status = status
	p.UpdatedAt = time.Now()
	if err := s.repo.Save(ctx, p); err != nil {
		return nil, err
	}
	msg := "Đã mở khóa ví"
	if status == "locked" {
		msg = "Đã khóa ví"
	}
	return &PayResult{Pay: p, Message: msg}, nil
}

// CreatePay mirror pay.service.ts#createPay: đã tồn tại -> ALREADY_EXISTS;
// mới tạo tien='0', status='open'.
func (s *service) CreatePay(ctx context.Context, userID int32) (*PayResult, error) {
	existed, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if existed != nil {
		return nil, &AlreadyExistsError{Msg: "Ví đã tồn tại"}
	}
	p := &Pay{UserID: userID, Tien: "0", Status: "open", UpdatedAt: time.Now()}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return &PayResult{Pay: p, Message: "Tạo ví thành công"}, nil
}

// CreatePayOrder mirror pay.service.ts#createPayOrder: chọn template ngẫu
// nhiên, addInfo = encodeURIComponent(`HDG STUDIO ${userId} ${username} ${amount}`),
// VietQR URL với accountName=Pham+Hai+Dang.
func (s *service) CreatePayOrder(ctx context.Context, userID int32, amount int64, username string) (string, error) {
	p, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return "", err
	}
	if p == nil {
		return "", &NotFoundError{Msg: "Không tìm thấy ví của user"}
	}
	if amount < 0 {
		return "", &InvalidArgumentError{Msg: "Số tiền không hợp lệ"}
	}
	templates := []string{"UMdcQhV", "Jot2fKT", "0yWfPjD", "TmyuxXw"}
	selected := templates[rand.Intn(len(templates))]
	addInfo := url.PathEscape(fmt.Sprintf("HDG STUDIO %d %s %d", userID, username, amount))
	// TS dùng encodeURIComponent: PathEscape giống encodeURIComponent
	// ngoại trừ nó escape " (")' " ! ( ) * ~ — Go PathEscape không escape
	// !'()*~ như JS; addInfo ở đây không chứa các ký tự đó ngoài space
	// (space -> %20 cả hai), nên URL giữ tương đương.
	qr := fmt.Sprintf("https://img.vietqr.io/image/ocb-CASS99999-%s.jpg?amount=%d&addInfo=%s&accountName=Pham+Hai+Dang",
		selected, amount, addInfo)
	return qr, nil
}

// HandleCassoTransaction mirror pay.service.ts#handleCassoTransaction:
// parse description sau từ "STUDIO" (từ đó + 3 phần tử), dùng amount từ
// body.data.amount (không phải phần tử cuối của description), gọi
// updateMoney(idempotencyKey = transaction id), rồi finance NAP.
// Các trường hợp thiếu dữ liệu chỉ log và return (không throw).
func (s *service) HandleCassoTransaction(ctx context.Context, body map[string]any) error {
	data, ok := body["data"].(map[string]any)
	if !ok || data == nil {
		s.log.Info("Webhook không có dữ liệu giao dịch hoặc sai cấu trúc.")
		return nil
	}

	description, _ := data["description"].(string)
	tid, _ := data["id"].(float64) // JSON numbers decode sang float64
	// TS: id lấy nguyên giá trị của giao dịch; dùng int64 để giữ idempotency key.
	var tidStr string
	if v, ok := data["id"]; ok {
		tidStr = jsonNumberString(v)
	} else {
		tidStr = strconv.FormatFloat(tid, 'f', -1, 64)
	}
	amount, _ := data["amount"].(float64)
	_ = tid

	s.log.Info("Nhận giao dịch", "tid", tidStr, "description", description)

	if description == "" {
		s.log.Info("⚠️ Thiếu nội dung giao dịch.")
		return nil
	}

	// Chuẩn hóa ND: thay % bằng space, trim, split whitespace.
	normalized := strings.ReplaceAll(description, "%", " ")
	parts := strings.Fields(normalized)
	studioIndex := -1
	for i, p := range parts {
		if strings.EqualFold(p, "STUDIO") {
			studioIndex = i
			break
		}
	}
	if studioIndex == -1 || len(parts) < studioIndex+4 {
		s.log.Info("⚠️ ND thiếu dữ liệu hợp lệ sau 'STUDIO':", "description", description)
		return nil
	}

	userID, uerr := strconv.ParseInt(parts[studioIndex+1], 10, 32)
	username := parts[studioIndex+2]
	inputAmount := int64(amount) // TS: inputAmount = amount (từ body, không parse từ ND)
	if uerr != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
		s.log.Info("⚠️ Dữ liệu không hợp lệ (ID hoặc số tiền):", "description", description)
		return nil
	}

	if _, err := s.UpdateMoney(ctx, int32(userID), inputAmount, tidStr); err != nil {
		// TS: catch toàn bộ -> throw RpcException INTERNAL 'Lỗi xử lý webhook'
		return &InternalError{Msg: "Lỗi xử lý webhook"}
	}
	if s.finance != nil {
		if err := s.finance.RecordNap(ctx, int32(userID), inputAmount); err != nil {
			return &InternalError{Msg: "Lỗi xử lý webhook"}
		}
	}
	s.log.Info("Đã cộng tiền cho user", "amount", inputAmount, "userId", userID, "username", username)
	return nil
}

func jsonNumberString(v any) string {
	switch n := v.(type) {
	case float64:
		return strconv.FormatFloat(n, 'f', -1, 64)
	case string:
		return n
	case int64:
		return strconv.FormatInt(n, 10)
	case jsonInt:
		return strconv.FormatInt(int64(n), 10)
	default:
		return fmt.Sprint(v)
	}
}

type jsonInt int64
