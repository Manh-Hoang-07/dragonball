package partner

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/DANG-PH/admin-service-go/internal/alerts"
	"github.com/DANG-PH/admin-service-go/internal/clients/auth"
	"github.com/DANG-PH/admin-service-go/internal/clients/pay"
	"github.com/DANG-PH/admin-service-go/internal/errs"
	"github.com/DANG-PH/admin-service-go/internal/outbox"
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
	"github.com/DANG-PH/admin-service-go/internal/redis"
	"github.com/DANG-PH/admin-service-go/internal/saga"
)

// pendingPayload — JSON lưu tạm ACCOUNT:SELL:PENDING:<username> (TS).
type pendingPayload struct {
	Token       string  `json:"token"`
	Username    string  `json:"username"`
	Password    string  `json:"password"`
	Url         string  `json:"url"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	PartnerID   int32   `json:"partner_id"`
}

const (
	getDelScript = `
local val = redis.call("GET", KEYS[1])
if not val then
  return nil
end
redis.call("DEL", KEYS[1])
return val
`
	pendingTTL  = 600 * time.Second // EX 600 (10 phút)
	sagaLockTTL = 600 * time.Second
	sagaDoneTTL = 24 * time.Hour // EX 86400
)

type service struct {
	repo          Repository
	outbox        outbox.Repository
	sagaRepo      saga.Repository
	auth          auth.Client
	pay           pay.Client
	redis         redis.Store
	discord       *alerts.Discord
	domainBackend string
}

func NewService(
	repo Repository,
	outboxRepo outbox.Repository,
	sagaRepo saga.Repository,
	authClient auth.Client,
	payClient pay.Client,
	redisStore redis.Store,
	discord *alerts.Discord,
	domainBackend string,
) Service {
	return &service{
		repo: repo, outbox: outboxRepo, sagaRepo: sagaRepo,
		auth: authClient, pay: payClient, redis: redisStore,
		discord: discord, domainBackend: domainBackend,
	}
}

// ─── Tạo account sell ────────────────────────────────────────────────────────

func (s *service) CreateAccountSell(ctx context.Context, req *pb.CreateAccountSellRequest) error {
	if req.PartnerUsername == req.Username {
		return errs.Cancelled("Không thể tự bán acc của chính mình")
	}
	existing, err := s.repo.FindByUsername(ctx, req.Username)
	if err != nil {
		return err
	}
	if existing != nil && existing.Status == "ACTIVE" {
		return errs.AlreadyExists("Account đã tồn tại")
	}
	pendingKey := "ACCOUNT:SELL:PENDING:" + req.Username
	if _, err := s.redis.Get(ctx, pendingKey); err == nil {
		return errs.AlreadyExists("Yêu cầu bán đã gửi, check email")
	} else if !errors.Is(err, redis.ErrNil) {
		return err
	}

	check, err := s.auth.HandleCheckAccount(ctx, &pb.LoginRequest{Username: req.Username, Password: req.Password})
	if err != nil {
		return err
	}
	if check.GetSessionId() == "" {
		return errs.AlreadyExists("Account không khả dụng")
	}

	token := newUUID()
	// SET ... EX 600 NX (TS: redis.set(..., 'EX', 600, 'NX')).
	if _, err := s.redis.Set(ctx, pendingKey, mustJSON(pendingPayload{
		Token: token, Username: req.Username, Password: req.Password,
		Url: req.Url, Description: req.Description, Price: req.Price, PartnerID: req.PartnerId,
	}), pendingTTL, true); err != nil {
		return err
	}
	if _, err := s.redis.Set(ctx, "ACCOUNT:SELL:TOKEN:"+token, req.Username, pendingTTL, false); err != nil {
		return err
	}

	confirmLink := fmt.Sprintf("%s/partner/confirm-sell?token=%s", s.domainBackend, token)
	content := fmt.Sprintf(`Chúng tôi nhận được yêu cầu đăng bán tài khoản của bạn trên hệ thống.
<br><br>
Để hoàn tất quá trình này, vui lòng xác nhận bằng cách nhấn vào liên kết bên dưới:
<br><br>
👉 <b>
  <a href="%s" target="_blank" rel="noopener noreferrer">
    Xác nhận đăng bán tài khoản
  </a>
</b>
<br><br>
Liên kết này sẽ hết hạn sau 10 phút.
<br><br>
Nếu bạn không thực hiện yêu cầu này, vui lòng bỏ qua email này để đảm bảo an toàn cho tài khoản của bạn.`, confirmLink)
	if _, err := s.auth.HandleSendEmailToUser(ctx, &pb.SendEmailToUserRequest{
		Who: req.Username, Title: "Xác nhận đăng bán tài khoản", Content: content,
	}); err != nil {
		return err
	}
	return nil
}

// ─── Confirm ─────────────────────────────────────────────────────────────────

func (s *service) ConfirmAccountSell(ctx context.Context, token string) error {
	username, err := s.redis.Eval(ctx, getDelScript, []string{"ACCOUNT:SELL:TOKEN:" + token})
	if err != nil {
		if errors.Is(err, redis.ErrNil) {
			return errs.NotFound("Token không hợp lệ hoặc đã hết hạn")
		}
		return err
	}
	raw, err := s.redis.Eval(ctx, getDelScript, []string{"ACCOUNT:SELL:PENDING:" + username})
	if err != nil {
		if errors.Is(err, redis.ErrNil) {
			return errs.NotFound("Yêu cầu không còn tồn tại")
		}
		return err
	}
	var data pendingPayload
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return err
	}
	existing, err := s.repo.FindByUsername(ctx, data.Username)
	if err != nil {
		return err
	}
	if existing != nil && existing.Status == "ACTIVE" {
		return errs.AlreadyExists("Account đã được xác nhận trước đó")
	}
	if err := s.repo.Create(ctx, &Account{
		Username: data.Username, Password: data.Password, Url: data.Url,
		Description: data.Description, Price: data.Price, PartnerID: data.PartnerID,
		Status: "ACTIVE", CreatedAt: time.Now().UTC(),
	}); err != nil {
		return err
	}
	return nil
}

// ─── CRUD ────────────────────────────────────────────────────────────────────

func (s *service) UpdateAccountSell(ctx context.Context, req *pb.UpdateAccountSellRequest) (*Account, error) {
	a, err := s.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, errs.NotFound("Không tìm thấy account")
	}
	a.Url = req.Url
	a.Description = req.Description
	a.Price = req.Price
	if err := s.repo.Update(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *service) DeleteAccountSell(ctx context.Context, id int32) (*Account, error) {
	a, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, errs.NotFound("Không tìm thấy account")
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return nil, err
	}
	return a, nil
}

func parsePagination(p *pb.PaginationRequest) (page, itemPerPage int, search string) {
	page, itemPerPage, search = 1, 10, ""
	if p != nil {
		if v, err := strconv.Atoi(strings.TrimSpace(p.Page)); err == nil && v > 0 {
			page = v
		}
		if v, err := strconv.Atoi(strings.TrimSpace(p.ItemPerPage)); err == nil && v > 0 {
			itemPerPage = v
		}
		search = p.Search
	}
	return page, itemPerPage, search
}

func (s *service) GetAllActiveAccounts(ctx context.Context, req *pb.ListAccountSellRequest) ([]*Account, *pb.PaginationResponse, error) {
	var p *pb.PaginationRequest
	if req != nil {
		p = req.PaginationRequest
	}
	page, itemPerPage, search := parsePagination(p)
	accounts, total, err := s.repo.FindActivePaged(ctx, search, itemPerPage, (page-1)*itemPerPage)
	if err != nil {
		return nil, nil, err
	}
	return accounts, pagination(total, page, itemPerPage), nil
}

func (s *service) GetAccountsByPartner(ctx context.Context, req *pb.GetAccountsByPartnerRequest) ([]*Account, *pb.PaginationResponse, error) {
	page, itemPerPage, search := parsePagination(req.PaginationRequest)
	accounts, total, err := s.repo.FindByPartnerPaged(ctx, req.PartnerId, search, itemPerPage, (page-1)*itemPerPage)
	if err != nil {
		return nil, nil, err
	}
	return accounts, pagination(total, page, itemPerPage), nil
}

func (s *service) GetAccountByID(ctx context.Context, id int32) (*Account, error) {
	a, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, errs.NotFound("Không tìm thấy account")
	}
	return a, nil
}

func (s *service) GetAllAccountByBuyer(ctx context.Context, buyerID int32) ([]*Account, error) {
	return s.repo.FindSoldByBuyer(ctx, buyerID)
}

// ─── BuyAccount (saga) ──────────────────────────────────────────────────────
// admin.controller.ts: @GrpcMethod(PARTNER_SERVICE_NAME, 'BuyAccount')
//   → partnerService.buyAccountSaga(payload). Legacy buyAccount (transaction
// không outbox, các bước downstream đã comment) không còn route — port giữ
// buyAccountSaga làm đường duy nhất, như TS hiện tại.

func (s *service) BuyAccount(ctx context.Context, req *pb.BuyAccountRequest) (string, error) {
	account, err := s.repo.FindByID(ctx, req.Id)
	if err != nil {
		return "", err
	}
	if account == nil {
		return "", errs.NotFound("Không tìm thấy account")
	}
	if account.Username == req.Username {
		return "", errs.FailedPrecondition("Không thể tự mua acc chính mình")
	}
	if account.Status == "SOLD" {
		return "", errs.FailedPrecondition("Tài khoản đã được bán")
	}
	payResp, err := s.pay.GetPay(ctx, &pb.GetPayByUserIdRequest{UserId: req.UserId})
	if err != nil {
		return "", err
	}
	userBalance := parseTien(payResp.GetPay().GetTien())
	if account.Price > userBalance {
		return "", errs.FailedPrecondition("Số dư không đủ")
	}

	payload := BuyAccountPayload{
		ID: req.Id, UserID: req.UserId, Username: req.Username,
		AccountPrice: account.Price, NewPassword: generateStrongPassword(14),
		IdemKeys: IdemKeys{
			ChangePass:    fmt.Sprintf("%d:%d:changePass", req.Id, req.UserId),
			ChangeEmail:   fmt.Sprintf("%d:%d:changeEmail", req.Id, req.UserId),
			DeductBuyer:   fmt.Sprintf("%d:%d:deductBuyer", req.Id, req.UserId),
			CreditPartner: fmt.Sprintf("%d:%d:creditPartner", req.Id, req.UserId),
		},
	}
	outboxID, err := s.repo.BeginBuyAccountSaga(ctx, payload)
	if err != nil {
		if errors.Is(err, ErrSagaNotAvailable) {
			return "", errs.FailedPrecondition("Tài khoản không còn khả dụng")
		}
		return "", err
	}
	// TS: eventEmitter.emit('outbox.created', outbox) → handleOutbox →
	// processOutboxEvent. Go: xử lý realtime async (redis lock saga:lock
	// bảo vệ race với poller), poller 5s là fallback nếu goroutine fail.
	go func() {
		_ = s.ProcessOutboxEvent(context.Background(), outboxID)
	}()
	return "Đơn hàng đang được xử lý", nil
}

// ─── STEP 2: Cron job — poll outbox và xử lý ─────────────────────────────────

func (s *service) PollOutbox(ctx context.Context) error {
	events, err := s.outbox.PollPending(ctx, time.Now(), 20)
	if err != nil {
		return err
	}
	for _, event := range events {
		ok, err := s.outbox.Claim(ctx, event.ID)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if err := s.processOutboxEvent(ctx, event); err != nil {
			// handleSagaFailure đã xử lý retry/dead-letter nếu lỗi saga;
			// vào đây là DB lỗi nghiêm trọng — log như TS.
			slog.Error("Unexpected error processing outbox", "id", event.ID, "err", err)
		}
	}
	return nil
}

func (s *service) RecoverStuck(ctx context.Context) error {
	threshold := time.Now().Add(-5 * time.Minute)
	return s.outbox.RecoverStuck(ctx, threshold)
}

// ProcessOutboxEvent xử lý 1 event theo ID (dùng cho poller / test).
func (s *service) ProcessOutboxEvent(ctx context.Context, eventID string) error {
	event, err := s.outbox.FindByID(ctx, eventID)
	if err != nil {
		return err
	}
	if event == nil {
		return nil
	}
	return s.processOutboxEvent(ctx, event)
}

// ─── STEP 3: Consumer — xử lý saga với idempotency + retry + compensation ────

func (s *service) processOutboxEvent(ctx context.Context, event *outbox.Event) error {
	lockKey := "saga:lock:" + event.ID
	doneKey := "saga:done:" + event.ID

	if _, err := s.redis.Get(ctx, doneKey); err == nil {
		_ = s.outbox.UpdateFields(ctx, event.ID, outbox.StatusDone, nil, nil, nil)
		return nil
	}
	acquired, err := s.redis.Set(ctx, lockKey, "1", sagaLockTTL, true)
	if err != nil {
		return err
	}
	if !acquired {
		return nil // consumer khác đang xử lý
	}
	defer func() { _ = s.redis.Del(ctx, lockKey) }()

	if err := s.executeSagaSteps(ctx, event); err != nil {
		return s.handleSagaFailure(ctx, event, err)
	}
	if err := s.outbox.UpdateFields(ctx, event.ID, outbox.StatusDone, nil, nil, nil); err != nil {
		return err
	}
	_, _ = s.redis.Set(ctx, doneKey, "1", sagaDoneTTL, false)
	return nil
}

// ─── STEP 3a: Thực thi các bước saga ─────────────────────────────────────────

func (s *service) executeSagaSteps(ctx context.Context, event *outbox.Event) error {
	slog.Info("[SAGA START]", "sagaId", event.ID, "retries", event.Retries, "maxRetries", event.MaxRetries)
	var payload BuyAccountPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return err
	}

	state, err := s.sagaRepo.FindByID(ctx, event.ID)
	if err != nil {
		return err
	}
	if state == nil {
		// Khởi tạo saga state (TS: Promise.all getEmailByUsername + findOne).
		emailResp, err1 := s.auth.HandleGetEmailByUsername(ctx, &pb.GetEmailUserByUsernameRequest{Username: payload.Username})
		account, err2 := s.repo.FindByID(ctx, payload.ID)
		if err1 != nil || err2 != nil || account == nil {
			if err1 != nil {
				return err1
			}
			if err2 != nil {
				return err2
			}
			return fmt.Errorf("Account %d not found", payload.ID)
		}
		origPass, origEmail := account.Password, emailResp.GetEmail()
		state = &saga.State{
			SagaID: event.ID, Phase: saga.PhaseForward, Attempt: 1,
			CompletedSteps: []string{}, OriginalPassword: &origPass, OriginalEmail: &origEmail,
		}
		if err := s.sagaRepo.Create(ctx, state); err != nil {
			// TS: catch duplicate → fetch lại.
			if again, ferr := s.sagaRepo.FindByID(ctx, event.ID); ferr == nil && again != nil {
				state = again
			} else {
				return err
			}
		}
	}
	if state == nil {
		return fmt.Errorf("Cannot initialize saga state %s", event.ID)
	}
	slog.Info("[SAGA STATE]", "sagaId", event.ID, "phase", state.Phase, "attempt", state.Attempt, "completed", state.CompletedSteps)

	if state.Phase == saga.PhaseDone {
		return nil
	}
	if state.Phase == saga.PhaseCompensating {
		// Crash giữa compensation → tiếp tục compensation, tuyệt đối không forward.
		if err := s.runCompensation(ctx, payload, state); err != nil {
			return err
		}
		return errors.New("Compensation complete, needs forward retry")
	}
	// phase === FORWARD
	if err := s.runForward(ctx, payload, state); err != nil {
		slog.Error("[SAGA ERROR]", "sagaId", event.ID, "phase", state.Phase, "attempt", state.Attempt,
			"completed", state.CompletedSteps, "err", err)
		if errs.IsBusinessError(err) {
			// Persist phase trước — crash sau dòng này, retry vào COMPENSATING.
			if perr := s.sagaRepo.UpdatePhase(ctx, state.SagaID, saga.PhaseCompensating); perr != nil {
				return perr
			}
			state.Phase = saga.PhaseCompensating
			if cerr := s.runCompensation(ctx, payload, state); cerr != nil {
				return cerr
			}
		}
		return err
	}
	return nil
}

func (s *service) runForward(ctx context.Context, payload BuyAccountPayload, state *saga.State) error {
	key := func(step string) string {
		var base string
		switch step {
		case "changePass":
			base = payload.IdemKeys.ChangePass
		case "changeEmail":
			base = payload.IdemKeys.ChangeEmail
		case "deductBuyer":
			base = payload.IdemKeys.DeductBuyer
		case "creditPartner":
			base = payload.IdemKeys.CreditPartner
		}
		return fmt.Sprintf("%s:v%d", base, state.Attempt)
	}
	done := func(step string) bool { return contains(state.CompletedSteps, step) }

	account, err := s.repo.FindByID(ctx, payload.ID)
	if err != nil {
		return err
	}
	if account == nil {
		return fmt.Errorf("Account %d not found", payload.ID)
	}
	sessionID := base64.StdEncoding.EncodeToString([]byte(account.Username))

	emailBuyer, err := s.auth.HandleGetEmail(ctx, &pb.GetEmailUserRequest{Id: payload.UserID})
	if err != nil {
		return err
	}

	runStep := func(name string, fn func() error) error {
		if done(name) {
			slog.Info("[STEP SKIP]", "step", name)
			return nil
		}
		slog.Info("[STEP START]", "step", name, "attempt", state.Attempt, "key", key(name))
		start := time.Now()
		if err := fn(); err != nil {
			slog.Error("[STEP FAIL]", "step", name, "duration", time.Since(start), "err", err)
			return err
		}
		if err := s.markStep(ctx, state, name); err != nil {
			return err
		}
		slog.Info("[STEP OK]", "step", name, "duration", time.Since(start))
		return nil
	}

	// ĐẦU TIÊN: deductBuyer — fail-fast trước khi gây side effect.
	if err := runStep("deductBuyer", func() error {
		_, err := s.pay.UpdateMoney(ctx, &pb.UpdateMoneyRequest{
			UserId: payload.UserID, Amount: int64(-payload.AccountPrice), IdempotencyKey: key("deductBuyer"),
		})
		return err
	}); err != nil {
		return err
	}
	if err := runStep("changePass", func() error {
		_, err := s.auth.HandleSystemChangePassword(ctx, &pb.SystemChangePasswordRequest{
			SessionId: sessionID, NewPassword: payload.NewPassword, IdempotencyKey: key("changePass"),
		})
		return err
	}); err != nil {
		return err
	}
	if err := runStep("changeEmail", func() error {
		_, err := s.auth.HandleChangeEmail(ctx, &pb.ChangeEmailRequest{
			SessionId: sessionID, NewEmail: emailBuyer.GetEmail(), IdempotencyKey: key("changeEmail"),
		})
		return err
	}); err != nil {
		return err
	}
	if err := runStep("creditPartner", func() error {
		_, err := s.pay.UpdateMoney(ctx, &pb.UpdateMoneyRequest{
			UserId: account.PartnerID, Amount: int64(payload.AccountPrice * 0.98), IdempotencyKey: key("creditPartner"),
		})
		return err
	}); err != nil {
		return err
	}
	if err := runStep("markSold", func() error {
		if _, err := s.auth.HandleSetTokenVersion(ctx, &pb.SetTokenVersionRequest{Username: account.Username}); err != nil {
			return err
		}
		return s.repo.MarkSold(ctx, payload.ID, payload.NewPassword)
	}); err != nil {
		return err
	}
	if err := runStep("emailSent", func() error {
		_, err := s.auth.HandleSendEmailToUser(ctx, &pb.SendEmailToUserRequest{
			Who: payload.Username, Title: "Mua tài khoản thành công",
			Content: fmt.Sprintf("Username: %s | Password: %s", account.Username, payload.NewPassword),
		})
		return err
	}); err != nil {
		return err
	}

	return s.sagaRepo.UpdatePhase(ctx, state.SagaID, saga.PhaseDone)
}

func (s *service) runCompensation(ctx context.Context, payload BuyAccountPayload, state *saga.State) error {
	account, err := s.repo.FindByID(ctx, payload.ID)
	if err != nil {
		return err
	}
	if account == nil {
		return fmt.Errorf("Account %d not found", payload.ID)
	}
	sessionID := base64.StdEncoding.EncodeToString([]byte(account.Username))
	compKey := func(step string) string {
		var base string
		switch step {
		case "changePass":
			base = payload.IdemKeys.ChangePass
		case "changeEmail":
			base = payload.IdemKeys.ChangeEmail
		case "deductBuyer":
			base = payload.IdemKeys.DeductBuyer
		case "creditPartner":
			base = payload.IdemKeys.CreditPartner
		}
		return fmt.Sprintf("%s:v%d:compensate", base, state.Attempt)
	}
	shouldComp := func(step string) bool { return contains(state.CompletedSteps, step) }
	doneComp := func(step string) bool { return contains(state.CompletedSteps, "comp:"+step) }

	// Sequential — KHÔNG Promise.allSettled: cần biết chính xác bước nào đã
	// compensate để persist, crash ở đâu retry từ đó.
	if shouldComp("creditPartner") && !doneComp("creditPartner") {
		if _, err := s.pay.UpdateMoney(ctx, &pb.UpdateMoneyRequest{
			UserId: account.PartnerID, Amount: int64(-(payload.AccountPrice * 0.98)), IdempotencyKey: compKey("creditPartner"),
		}); err != nil {
			return err
		}
		if err := s.markStep(ctx, state, "comp:creditPartner"); err != nil {
			return err
		}
	}
	if shouldComp("changeEmail") && !doneComp("changeEmail") {
		if state.OriginalEmail == nil {
			return errors.New("saga state missing original_email")
		}
		if _, err := s.auth.HandleChangeEmail(ctx, &pb.ChangeEmailRequest{
			SessionId: sessionID, NewEmail: *state.OriginalEmail, IdempotencyKey: compKey("changeEmail"),
		}); err != nil {
			return err
		}
		if err := s.markStep(ctx, state, "comp:changeEmail"); err != nil {
			return err
		}
	}
	if shouldComp("changePass") && !doneComp("changePass") {
		if state.OriginalPassword == nil {
			return errors.New("saga state missing original_password")
		}
		if _, err := s.auth.HandleSystemChangePassword(ctx, &pb.SystemChangePasswordRequest{
			SessionId: sessionID, NewPassword: *state.OriginalPassword, IdempotencyKey: compKey("changePass"),
		}); err != nil {
			return err
		}
		if err := s.markStep(ctx, state, "comp:changePass"); err != nil {
			return err
		}
	}
	if shouldComp("deductBuyer") && !doneComp("deductBuyer") {
		if _, err := s.pay.UpdateMoney(ctx, &pb.UpdateMoneyRequest{
			UserId: payload.UserID, Amount: int64(payload.AccountPrice), IdempotencyKey: compKey("deductBuyer"),
		}); err != nil {
			return err
		}
		if err := s.markStep(ctx, state, "comp:deductBuyer"); err != nil {
			return err
		}
	}

	// Compensation hoàn tất → tăng attempt, reset completedSteps, về FORWARD.
	return s.sagaRepo.ResetForRetry(ctx, state.SagaID)
}

func (s *service) markStep(ctx context.Context, state *saga.State, step string) error {
	state.CompletedSteps = append(state.CompletedSteps, step)
	return s.sagaRepo.UpdateCompletedSteps(ctx, state.SagaID, state.CompletedSteps)
}

// ─── STEP 3b: Xử lý failure — retry với exponential backoff hoặc dead-letter ──

func (s *service) handleSagaFailure(ctx context.Context, event *outbox.Event, err error) error {
	var payload BuyAccountPayload
	_ = json.Unmarshal(event.Payload, &payload)
	errMsg := err.Error()

	if event.Retries < event.MaxRetries {
		delayMs := int64(1<<uint(event.Retries)) * 30_000 // Math.pow(2, retries) * 30_000
		nextRetryAt := time.Now().Add(time.Duration(delayMs) * time.Millisecond)
		retries := event.Retries + 1
		if uerr := s.outbox.UpdateFields(ctx, event.ID, outbox.StatusPending, &retries, &nextRetryAt, &errMsg); uerr != nil {
			return uerr
		}
		s.discord.SagaWarn(event.ID, retries, event.MaxRetries, errMsg)
		slog.Warn("Saga retry", "sagaId", event.ID, "retry", retries, "maxRetries", event.MaxRetries)
		return err
	}

	if uerr := s.outbox.UpdateFields(ctx, event.ID, outbox.StatusFailed, nil, nil, &errMsg); uerr != nil {
		return uerr
	}

	sagaState, _ := s.sagaRepo.FindByID(ctx, event.ID)
	hasPartial := sagaState != nil && len(sagaState.CompletedSteps) > 0
	if hasPartial {
		slog.Error("CRITICAL: Saga FAILED with partial side effects", "sagaId", event.ID,
			"phase", sagaState.Phase, "completedSteps", sagaState.CompletedSteps, "attempt", sagaState.Attempt)
		s.discord.SagaCritical(event.ID, string(sagaState.Phase), sagaState.Attempt, sagaState.CompletedSteps, errMsg)
	} else {
		// Chưa có step nào chạy → an toàn reset account về ACTIVE.
		if rerr := s.repo.ResetToActive(ctx, payload.ID); rerr != nil {
			slog.Error("CRITICAL: cannot reset account", "accountId", payload.ID, "err", rerr)
		}
		s.discord.TaiKhoanResetVeActive(event.ID, strconv.FormatInt(int64(payload.ID), 10))
		slog.Error("Saga FAILED before any steps — account reset to ACTIVE", "sagaId", event.ID)
	}
	return err
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func parseTien(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

func mustJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// newUUID — randomUUID() của TS (crypto.randomUUID).
func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// generateStrongPassword mirror TS: 4 nhóm ký tự bắt buộc + phần còn lại,
// trộn ngẫu nhiên. Mặc định length 14.
func generateStrongPassword(length int) string {
	if length < 4 {
		length = 4
	}
	lower, upper, numbers, special := "abcdefghijklmnopqrstuvwxyz", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", "0123456789", "!@#$%^&*()_+-=[]{};:,.<>?"
	all := lower + upper + numbers + special
	pick := func(chars string) byte {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			return chars[0]
		}
		return chars[n.Int64()]
	}
	password := []byte{pick(lower), pick(upper), pick(numbers), pick(special)}
	for len(password) < length {
		password = append(password, pick(all))
	}
	// Trộn ngẫu nhiên (Fisher-Yates).
	for i := len(password) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			break
		}
		j := n.Int64()
		password[i], password[j] = password[j], password[i]
	}
	return string(password)
}
