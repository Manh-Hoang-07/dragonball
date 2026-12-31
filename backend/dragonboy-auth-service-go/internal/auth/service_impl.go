package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/DANG-PH/auth-service-go/internal/auth/cache"
	"github.com/DANG-PH/auth-service-go/internal/auth/tokens"
	"github.com/DANG-PH/auth-service-go/internal/auth/mail"
	"github.com/DANG-PH/auth-service-go/internal/auth/redisqueue"
	"github.com/DANG-PH/auth-service-go/internal/auth/emailtemplate"
	"github.com/DANG-PH/auth-service-go/internal/config"
	userpb "github.com/DANG-PH/auth-service-go/internal/protocol/pb/user"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Deps — các dependency của service. Redis/RMQ/Mailer/JWT được truyền từ app;
// các client gRPC (pay/user) có thể nil khi URL trống.
type Deps struct {
	Repo     Repository
	JWT      *tokens.Manager
	Cache    *cache.Cache
	Mailer   *mail.Mailer
	EmailRMQ *redisqueue.Publisher
	UserRMQ  *redisqueue.Publisher
	Pay      PayClient
	User     UserClient
	Log      *slog.Logger
	Google   config.GoogleConfig
}

type service struct {
	d Deps
}

func NewService(d Deps) Service {
	if d.Log == nil {
		d.Log = slog.Default()
	}
	if d.Repo == nil {
		panic("auth: Repository required")
	}
	if d.JWT == nil {
		panic("auth: JWT Manager required")
	}
	return &service{d: d}
}

// ---------- helpers (khớp quirk TS) ----------

// sessionID — TS: Buffer.from(username).toString('base64'), chỉ là temp identifier.
func sessionID(username string) string {
	return base64.StdEncoding.EncodeToString([]byte(username))
}

func decodeSession(session string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(session)
	if err != nil {
		return "", fmt.Errorf("invalid sessionId: %w", err)
	}
	return string(b), nil
}

// generateOTP — TS: Math.floor(100000 + Math.random() * 900000).toString() (6 số).
func generateOTP() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "000000"
	}
	return strconv.Itoa(100000 + int(n.Int64()))
}

func hashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost) // genSalt(10)
	if err != nil {
		return "", err
	}
	return string(h), nil
}

func checkPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// generateStrongPassword khớp TS: bắt buộc đủ 4 loại, shuffle bằng Fisher-Yates.
func generateStrongPassword(length int) string {
	if length < 4 {
		length = 4
	}
	sets := []string{
		"abcdefghijklmnopqrstuvwxyz",
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		"0123456789",
		"!@#$%^&*()_+-=[]{};:,.<>?",
	}
	pick := func(s string) byte {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(s))))
		if err != nil {
			return s[0]
		}
		return s[n.Int64()]
	}
	password := make([]byte, 0, length)
	for _, s := range sets {
		password = append(password, pick(s))
	}
	all := ""
	for _, s := range sets {
		all += s
	}
	for len(password) < length {
		password = append(password, pick(all))
	}
	for i := len(password) - 1; i > 0; i-- {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			break
		}
		password[i], password[j.Int64()] = password[j.Int64()], password[i]
	}
	return string(password)
}

func (s *service) findUser(ctx context.Context, db *gorm.DB, username string) (*User, error) {
	u, err := s.d.Repo.FindByUsername(ctx, db, username)
	if errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("%w: User not found", ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) findUserByID(ctx context.Context, db *gorm.DB, id int64) (*User, error) {
	u, err := s.d.Repo.FindByID(ctx, db, id)
	if errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("%w: User not found", ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// incrementLoginAttempt — TS: cache LOGIN_FAIL:<username>, TTL 15 phút, tăng 1.
func (s *service) incrementLoginAttempt(ctx context.Context, username string) (int, error) {
	attempts, err := s.d.Cache.GetInt(ctx, "LOGIN_FAIL:"+username)
	if err != nil {
		return 0, err
	}
	attempts++
	if err := s.d.Cache.SetInt(ctx, "LOGIN_FAIL:"+username, attempts, 15*time.Minute); err != nil {
		return 0, err
	}
	return attempts, nil
}

func (s *service) setTokenVersion(ctx context.Context, db *gorm.DB, userID int64) error {
	u, err := s.d.Repo.FindByID(ctx, db, userID)
	if errors.Is(err, ErrNotFound) {
		return fmt.Errorf("%w: User not found", ErrNotFound)
	}
	if err != nil {
		return err
	}
	u.TokenVersion++
	if err := s.d.Repo.Save(ctx, db, u); err != nil {
		return err
	}
	// TS: cacheManager.set(TOKEN_VER:<id>, tokenVersion, 10 phút). Cache lỗi -> chỉ log.
	if err := s.d.Cache.Set(ctx, "TOKEN_VER:"+strconv.FormatInt(userID, 10), strconv.FormatInt(u.TokenVersion, 10), 10*time.Minute); err != nil {
		s.d.Log.Warn("setTokenVersion cache failed", "userId", userID, "err", err)
	}
	return nil
}

func (s *service) issueTokens(ctx context.Context, u *User, platform string) (*TokenPair, error) {
	access, err := s.d.JWT.SignAccess(tokens.AccessClaims{
		UserID:       u.ID,
		Username:     u.Username,
		Role:         u.Role,
		Platform:     platform,
		TokenVersion: u.TokenVersion,
	})
	if err != nil {
		return nil, err
	}
	refresh, err := s.d.JWT.SignRefresh(tokens.RefreshClaims{
		Username: u.Username,
		JTI:      uuid.NewString(),
	})
	if err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

// callUserService — TS: userService.handleRegister({ id: authId, gameName }).
func (s *service) callUserService(ctx context.Context, authID int64, gameName string) error {
	if s.d.User == nil {
		return errUserUnavailable
	}
	resp, err := s.d.User.HandleRegister(ctx, &userpb.RegisterRequest{Id: int32(authID), GameName: gameName})
	if err != nil {
		return err
	}
	if resp == nil || !resp.Success {
		return fmt.Errorf("User service trả về success: false")
	}
	return nil
}

// ---------- Register / outbox saga ----------

func (s *service) Register(req RegisterInput) (*RegisterResult, error) {
	ctx := context.Background()
	if strings.Contains(req.Username, "@gmail.com") {
		return nil, fmt.Errorf("%w: Username không thể là email", ErrUnauthenticated)
	}
	exists, err := s.d.Repo.ExistsByUsername(ctx, s.d.Repo.DB(), req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: Đã tồn tại User", ErrUnauthenticated)
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &User{
		Username: req.Username,
		Password: hash,
		Email:    req.Email,
		Realname: req.Realname,
		Role:     RoleUser,
		Type:     TypeNormal,
		IsBanned:    false,
	}

	// 1 transaction: auth + outbox (khớp registerSaga TS).
	tx := s.d.Repo.Begin()
	if err := s.d.Repo.Save(ctx, tx, user); err != nil {
		_ = s.d.Repo.Rollback(tx)
		if errors.Is(err, ErrDuplicate) {
			return nil, fmt.Errorf("%w: Đã tồn tại User", ErrUnauthenticated)
		}
		return nil, err
	}
	if err := s.d.Repo.CreateOutbox(ctx, tx, &OutboxEvent{
		ID: uuid.NewString(),
		Payload: RegisterPayload{
			Username: req.Username, Password: req.Password,
			Email: req.Email, Realname: req.Realname, GameName: req.GameName,
			AuthID: user.ID,
		},
		Status:      OutboxPending,
		Retries:     0,
		MaxRetries:  3,
		NextRetryAt: time.Now(),
	}); err != nil {
		_ = s.d.Repo.Rollback(tx)
		return nil, err
	}
	if err := s.d.Repo.Commit(tx); err != nil {
		return nil, err
	}

	// Fast path: gọi user service ngay, đồng bộ.
	if err := s.callUserService(ctx, user.ID, req.GameName); err != nil {
		s.d.Log.Error("[register] fast path fail → compensate", "authId", user.ID, "err", err)
		_ = s.d.Repo.DeleteByID(ctx, s.d.Repo.DB(), user.ID)
		return nil, fmt.Errorf("%w: Đăng ký thất bại, vui lòng thử lại", ErrInternal)
	}
	if err := s.d.Repo.MarkOutboxDoneByAuthID(ctx, s.d.Repo.DB(), user.ID); err != nil {
		s.d.Log.Warn("[register] mark outbox DONE failed", "authId", user.ID, "err", err)
	}
	return &RegisterResult{Success: true, AuthID: user.ID}, nil
}

// PollOutbox — cron 5 giây (TS: @Cron(EVERY_5_SECONDS)), take 20.
func (s *service) PollOutbox() {
	ctx := context.Background()
	for {
		event, ok, err := s.d.Repo.ClaimNextOutbox(ctx, s.d.Repo.DB(), 20)
		if err != nil {
			s.d.Log.Error("[cron] claim outbox failed", "err", err)
			return
		}
		if !ok {
			return
		}
		if err := s.processOutboxEvent(ctx, event); err != nil {
			s.d.Log.Error("[cron] process outbox failed", "id", event.ID, "err", err)
		}
	}
}

// RecoverStuckProcessing — cron */30 * * * * * (TS): PROCESSING quá 5 phút -> PENDING.
func (s *service) RecoverStuckProcessing() {
	ctx := context.Background()
	if err := s.d.Repo.RecoverStuckProcessing(ctx, s.d.Repo.DB(), time.Now().Add(-5*time.Minute)); err != nil {
		s.d.Log.Error("[cron] recover stuck processing failed", "err", err)
	}
}

func (s *service) processOutboxEvent(ctx context.Context, event *OutboxEvent) error {
	// Auth còn tồn tại không? Không -> fast path đã compensate xóa -> FAILED.
	if _, err := s.d.Repo.FindByID(ctx, s.d.Repo.DB(), event.Payload.AuthID); errors.Is(err, ErrNotFound) {
		event.Status = OutboxFailed
		event.LastError = "auth not found — đã compensate ở fast path"
		return s.d.Repo.UpdateOutbox(ctx, s.d.Repo.DB(), event)
	} else if err != nil {
		return err
	}
	if err := s.callUserService(ctx, event.Payload.AuthID, event.Payload.GameName); err != nil {
		return s.handleFailure(ctx, event, err)
	}
	event.Status = OutboxDone
	return s.d.Repo.UpdateOutbox(ctx, s.d.Repo.DB(), event)
}

func (s *service) handleFailure(ctx context.Context, event *OutboxEvent, err error) error {
	if event.Retries < event.MaxRetries {
		// Exponential backoff: 10s -> 20s -> 40s (TS: 2^retries * 10000).
		delay := time.Duration(math.Pow(2, float64(event.Retries))) * 10 * time.Second
		event.Status = OutboxPending
		event.Retries++
		event.NextRetryAt = time.Now().Add(delay)
		event.LastError = err.Error()
		s.d.Log.Warn("[register] retry", "retries", event.Retries, "maxRetries", event.MaxRetries, "outbox", event.ID)
		return s.d.Repo.UpdateOutbox(ctx, s.d.Repo.DB(), event)
	}
	// Hết retry -> compensate xóa auth.
	s.d.Log.Error("[register] DEAD LETTER", "authId", event.Payload.AuthID)
	_ = s.d.Repo.DeleteByID(ctx, s.d.Repo.DB(), event.Payload.AuthID)
	event.Status = OutboxFailed
	event.LastError = err.Error()
	return s.d.Repo.UpdateOutbox(ctx, s.d.Repo.DB(), event)
}

// ---------- Login / OTP / JWT ----------

func (s *service) Login(req LoginInput, platform string) (*LoginResult, error) {
	ctx := context.Background()
	user, err := s.findUser(ctx, s.d.Repo.DB(), req.Username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%w: User not found", ErrUnauthenticated)
		}
		return nil, err
	}

	if locked, err := s.d.Cache.Get(ctx, "LOCK:"+req.Username); err != nil {
		return nil, err
	} else if locked != "" {
		return nil, fmt.Errorf("%w: Tài khoản bị vô hiệu 10 phút do sai thông tin đăng nhập quá nhiều.", ErrPermissionDenied)
	}

	if !checkPassword(req.Password, user.Password) {
		attempts, err := s.incrementLoginAttempt(ctx, req.Username)
		if err != nil {
			return nil, err
		}
		if attempts > 5 {
			if err := s.d.Cache.Set(ctx, "LOCK:"+user.Username, "1", 10*time.Minute); err != nil {
				return nil, err
			}
			s.emitEmail("send_email", map[string]any{
				"to":      user.Email,
				"subject": "Cảnh báo bảo mật – Tài khoản bị khóa tạm thời",
				"html":    emailtemplate.SecurityAlertEmailTemplate(user.Realname, user.Username),
			})
			return nil, fmt.Errorf("%w: Sai mật khẩu quá nhiều. Tài khoản bị vô hiệu 10 phút", ErrUnauthenticated)
		}
		return nil, fmt.Errorf("%w: Sai mật khẩu, vui lòng thử lại", ErrUnauthenticated)
	}

	if user.IsBanned {
		return nil, fmt.Errorf("%w: Tài khoản đã bị khóa, vui lòng liên hệ Admin", ErrPermissionDenied)
	}

	// Đăng nhập không qua OTP nữa: check mật khẩu xong cấp thẳng token, không gửi
	// email OTP và không lưu OTP vào cache. VerifyOTP vẫn giữ cho client cũ (web).
	pair, err := s.issueTokens(ctx, user, platform)
	if err != nil {
		return nil, err
	}
	return &LoginResult{
		SessionID:    sessionID(user.Username),
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		AuthID:       user.ID,
		Role:         user.Role,
	}, nil
}

func (s *service) CheckAccount(req LoginInput) (*LoginResult, error) {
	ctx := context.Background()
	user, err := s.findUser(ctx, s.d.Repo.DB(), req.Username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%w: Tài khoản không tồn tại trong hệ thống", ErrNotFound)
		}
		return nil, err
	}
	if user.IsBanned {
		return nil, fmt.Errorf("%w: Tài khoản đã bị khóa, không thể đăng bán", ErrPermissionDenied)
	}
	if !checkPassword(req.Password, user.Password) {
		return nil, fmt.Errorf("%w: Sai mật khẩu, vui lòng thử lại", ErrUnauthenticated)
	}
	return &LoginResult{SessionID: sessionID(user.Username)}, nil
}

func (s *service) VerifyOTP(req VerifyOTPInput, platform string) (*VerifyOTPResult, error) {
	ctx := context.Background()
	username, err := decodeSession(req.SessionID)
	if err != nil {
		return nil, fmt.Errorf("%w: User not found", ErrUnauthenticated)
	}
	user, err := s.findUser(ctx, s.d.Repo.DB(), username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%w: User not found", ErrUnauthenticated)
		}
		return nil, err
	}
	otpInCache, err := s.d.Cache.Get(ctx, "OTP:"+username)
	if err != nil {
		return nil, err
	}
	if otpInCache == "" || otpInCache != req.OTP {
		return nil, fmt.Errorf("%w: OTP sai hoặc hết hạn", ErrUnauthenticated)
	}
	if err := s.d.Cache.Del(ctx, "OTP:"+username); err != nil {
		return nil, err
	}
	pair, err := s.issueTokens(ctx, user, platform)
	if err != nil {
		return nil, err
	}
	return &VerifyOTPResult{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		AuthID:       user.ID,
		Role:         user.Role,
	}, nil
}

func (s *service) Logout(refreshToken string) error {
	ctx := context.Background()
	// TS: jwtService.verify -> ttl = exp - now; redis.set(blacklist:refresh:<jti>, '1', 'EX', ttl>0?ttl:0).
	claims, err := s.d.JWT.VerifyRefresh(refreshToken)
	if err != nil {
		return err
	}
	ttl := int64(0)
	if exp, err := s.d.JWT.ExpOf(refreshToken); err == nil && exp-time.Now().Unix() > 0 {
		ttl = exp - time.Now().Unix()
	}
	// TS dùng redis.set với EX ttl (ttl có thể 0 -> redis EX 0 là lỗi, nhưng bản TS
	// giữ nguyên cách này; Go dùng SetNXTTL giống refresh guard, chỉ ghi khi ttl > 0).
	if ttl > 0 {
		if err := s.d.Cache.Set(ctx, "blacklist:refresh:"+claims.JTI, "1", time.Duration(ttl)*time.Second); err != nil {
			return err
		}
	}
	return nil
}

func (s *service) Refresh(refreshToken, platform string) (*TokenPair, error) {
	ctx := context.Background()
	claims, err := s.d.JWT.VerifyRefresh(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("%w: Invalid refresh token", ErrUnauthenticated)
	}
	// Lua script TS: SETNX key '1' EX ttl, ttl <= 0 hoặc key đã tồn tại -> 0 (token reused/revoked).
	ttl := int64(0)
	if exp, err := s.d.JWT.ExpOf(refreshToken); err == nil {
		ttl = exp - time.Now().Unix()
	}
	allowed, err := s.d.Cache.SetNXTTL(ctx, "blacklist:refresh:"+claims.JTI, ttl)
	if err != nil {
		return nil, fmt.Errorf("%w: Invalid refresh token", ErrUnauthenticated)
	}
	if !allowed {
		return nil, fmt.Errorf("%w: Invalid refresh token", ErrUnauthenticated)
	}
	user, err := s.findUser(ctx, s.d.Repo.DB(), claims.Username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%w: User not allowed", ErrUnauthenticated)
		}
		return nil, err
	}
	if user.IsBanned {
		return nil, fmt.Errorf("%w: User not allowed", ErrUnauthenticated)
	}
	// TS: refresh ký access mới với payload userId/username/role/platform/tokenVersion.
	return s.issueTokens(ctx, user, platform)
}

// ---------- Password / email ----------

func (s *service) ChangePassword(req ChangePasswordInput, platform string) error {
	ctx := context.Background()
	username, err := decodeSession(req.SessionID)
	if err != nil {
		return fmt.Errorf("%w: User not found", ErrNotFound)
	}
	user, err := s.findUser(ctx, s.d.Repo.DB(), username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return err
	}
	if !checkPassword(req.OldPassword, user.Password) {
		return fmt.Errorf("%w: Mật khẩu cũ không đúng, không thể đổi mật khẩu", ErrUnauthenticated)
	}
	hash, err := hashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	user.Password = hash
	if err := s.d.Repo.Save(ctx, s.d.Repo.DB(), user); err != nil {
		return err
	}
	return s.setTokenVersion(ctx, s.d.Repo.DB(), user.ID)
}

// idempotentChange giữ đúng thứ tự TS systemChangePassword/changeEmail:
// claim key (duplicate -> bỏ qua) -> lock row -> trả cache response nếu đã xử lý
// -> decode session -> lock user (pessimistic_write) -> apply -> cache response.
func (s *service) SystemChangePassword(req SystemChangePasswordInput) error {
	ctx := context.Background()
	if req.IdempotencyKey == "" {
		return fmt.Errorf("%w: Thiếu idempotency key", ErrInvalidArgument)
	}
	tx := s.d.Repo.Begin()
	err := s.idempotentChange(ctx, tx, req.IdempotencyKey, req.SessionID, func(user *User) error {
		hash, err := hashPassword(req.NewPassword)
		if err != nil {
			return err
		}
		user.Password = hash
		if err := s.d.Repo.Save(ctx, tx, user); err != nil {
			return err
		}
		return s.setTokenVersion(ctx, tx, user.ID)
	})
	if err != nil {
		_ = s.d.Repo.Rollback(tx)
		return err
	}
	return s.d.Repo.Commit(tx)
}

func (s *service) ChangeEmail(req ChangeEmailInput) error {
	ctx := context.Background()
	if req.IdempotencyKey == "" {
		return fmt.Errorf("%w: Thiếu idempotency key", ErrInvalidArgument)
	}
	tx := s.d.Repo.Begin()
	var changedUser *User
	err := s.idempotentChange(ctx, tx, req.IdempotencyKey, req.SessionID, func(user *User) error {
		user.Email = req.NewEmail
		if err := s.d.Repo.Save(ctx, tx, user); err != nil {
			return err
		}
		changedUser = user
		return nil
	})
	if err != nil {
		_ = s.d.Repo.Rollback(tx)
		return err
	}
	if err := s.d.Repo.Commit(tx); err != nil {
		return err
	}
	// TS: setImmediate -> mail fire-and-forget sau commit (đổi email mới).
	if changedUser != nil && s.d.Mailer != nil {
		go func() {
			if err := s.d.Mailer.SendMail(req.NewEmail, "Email đã được cập nhật",
				emailtemplate.ChangeEmailConfirmationTemplate(emailtemplate.UserInfo{
					Realname: changedUser.Realname, Username: changedUser.Username,
				}, req.NewEmail)); err != nil {
				s.d.Log.Warn("changeEmail confirmation mail failed", "err", err)
			}
		}()
	}
	return nil
}

func (s *service) idempotentChange(ctx context.Context, tx *gorm.DB, key, sessionID string, apply func(*User) error) error {
	_ = s.d.Repo.ClaimKey(ctx, tx, key) // duplicate key -> bỏ qua, rồi lock row
	idem, err := s.d.Repo.FindKeyForUpdate(ctx, tx, key)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: Không tìm thấy idempotency key", ErrInternal)
		}
		return err
	}
	if len(idem.Response) > 0 {
		return nil // đã xử lý xong -> trả cache response (TS: return idem.response)
	}
	username, err := decodeSession(sessionID)
	if err != nil {
		return fmt.Errorf("%w: User not found", ErrNotFound)
	}
	user, err := s.d.Repo.FindByUsernameForUpdate(ctx, tx, username)
	if errors.Is(err, ErrNotFound) {
		return fmt.Errorf("%w: User not found", ErrNotFound)
	}
	if err != nil {
		return err
	}
	if err := apply(user); err != nil {
		return err
	}
	// Cache response để request duplicate trả về ngay (TS: idem.response = { success: true }).
	response, err := json.Marshal(map[string]bool{"success": true})
	if err != nil {
		return err
	}
	idem.Response = response
	return s.d.Repo.SaveKey(ctx, tx, idem)
}

func (s *service) RequestResetPassword(req RequestResetPasswordInput) error {
	ctx := context.Background()
	user, err := s.findUser(ctx, s.d.Repo.DB(), req.Username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return err
	}
	otp := generateOTP()
	if err := s.d.Cache.Set(ctx, "RESET_OTP:"+user.Username, otp, 5*time.Minute); err != nil {
		return err
	}
	// TS: mailerService.sendMail trực tiếp (không qua RMQ).
	if s.d.Mailer != nil {
		if err := s.d.Mailer.SendMail(user.Email, "OTP reset mật khẩu",
			emailtemplate.OTPResetPassTemplate(user.Realname, user.Username, otp)); err != nil {
			s.d.Log.Warn("reset password OTP mail failed", "err", err)
		}
	}
	return nil
}

func (s *service) ResetPassword(req ResetPasswordInput, platform string) error {
	ctx := context.Background()
	user, err := s.findUser(ctx, s.d.Repo.DB(), req.Username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return err
	}
	otpInCache, err := s.d.Cache.Get(ctx, "RESET_OTP:"+user.Username)
	if err != nil {
		return err
	}
	if otpInCache == "" || otpInCache != req.OTP {
		return fmt.Errorf("%w: OTP sai hoặc hết hạn", ErrUnauthenticated)
	}
	hash, err := hashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	user.Password = hash
	if err := s.d.Repo.Save(ctx, s.d.Repo.DB(), user); err != nil {
		return err
	}
	if err := s.d.Cache.Del(ctx, "RESET_OTP:"+user.Username); err != nil {
		return err
	}
	if err := s.setTokenVersion(ctx, s.d.Repo.DB(), user.ID); err != nil {
		return err
	}
	// TS: mailerService.sendMail fire-and-forget sau reset.
	if s.d.Mailer != nil {
		go func() {
			if err := s.d.Mailer.SendMail(user.Email, "Mật khẩu đã được đặt lại",
				emailtemplate.ResetPasswordEmailTemplate(emailtemplate.UserInfo{
					Realname: user.Realname, Username: user.Username,
				})); err != nil {
				s.d.Log.Warn("reset password confirmation mail failed", "err", err)
			}
		}()
	}
	return nil
}

func (s *service) ChangeAvatar(req ChangeAvatarInput) error {
	ctx := context.Background()
	user, err := s.findUserByID(ctx, s.d.Repo.DB(), req.UserID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return err
	}
	user.AvatarURL = req.AvatarURL
	if err := s.d.Repo.Save(ctx, s.d.Repo.DB(), user); err != nil {
		return err
	}
	// Event driven qua user queue (TS: userClient.emit('UserProfileUpdated', ...)).
	if s.d.UserRMQ != nil {
		s.d.UserRMQ.Emit("UserProfileUpdated", map[string]any{
			"userId":    user.ID,
			"avatarUrl": user.AvatarURL,
		})
	}
	return nil
}

// ---------- Admin ----------

func (s *service) ChangeRole(req ChangeRoleInput) error {
	ctx := context.Background()
	tx := s.d.Repo.Begin()
	user, err := s.d.Repo.FindByUsername(ctx, tx, req.Username)
	if errors.Is(err, ErrNotFound) {
		_ = s.d.Repo.Rollback(tx)
		return fmt.Errorf("%w: User not found", ErrNotFound)
	}
	if err != nil {
		_ = s.d.Repo.Rollback(tx)
		return err
	}
	oldRole := user.Role
	user.Role = req.NewRole
	if err := s.d.Repo.Save(ctx, tx, user); err != nil {
		_ = s.d.Repo.Rollback(tx)
		return err
	}
	// Invalidate token khi role thay đổi theo bất kỳ chiều nào.
	if oldRole != req.NewRole {
		if err := s.setTokenVersion(ctx, tx, user.ID); err != nil {
			_ = s.d.Repo.Rollback(tx)
			return err
		}
	}
	return s.d.Repo.Commit(tx)
}

func (s *service) BanUser(req BanUserInput) (*BanUserResult, error) {
	ctx := context.Background()
	user, err := s.findUser(ctx, s.d.Repo.DB(), req.Username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return nil, err
	}
	if user.Role == RoleAdmin {
		return nil, fmt.Errorf("%w: ADMIN không thể bị ban", ErrPermissionDenied)
	}
	user.IsBanned = true
	if err := s.d.Repo.Save(ctx, s.d.Repo.DB(), user); err != nil {
		return nil, err
	}
	return &BanUserResult{Success: true, UserID: user.ID}, nil
}

func (s *service) UnbanUser(req UnbanUserInput) error {
	ctx := context.Background()
	user, err := s.findUser(ctx, s.d.Repo.DB(), req.Username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return err
	}
	if user.Role == RoleAdmin {
		return fmt.Errorf("%w: User trên là ADMIN", ErrPermissionDenied)
	}
	user.IsBanned = false
	return s.d.Repo.Save(ctx, s.d.Repo.DB(), user)
}

func (s *service) ChangeRolePartner(req ChangeRolePartnerInput) error {
	ctx := context.Background()
	user, err := s.findUser(ctx, s.d.Repo.DB(), req.Username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return err
	}
	resp, err := s.d.Pay.GetPay(ctx, int32(user.ID))
	if err != nil {
		return err
	}
	if ParsePayBalance(resp) < 50000 {
		return fmt.Errorf("%w: Số dư không đủ để nâng role Partner", ErrFailedPrecondition)
	}
	if user.Role != RoleUser {
		return fmt.Errorf("%w: Bạn đã có role đặc biệt", ErrAlreadyExists)
	}
	user.Role = RolePartner
	if err := s.d.Repo.Save(ctx, s.d.Repo.DB(), user); err != nil {
		return err
	}
	// TS: updateMoney({ amount: -50000, idempotencyKey: "CHANGE_ROLE: "+randomUUID() }).
	_, err = s.d.Pay.UpdateMoney(ctx, int32(user.ID), -50000, "CHANGE_ROLE: "+uuid.NewString())
	return err
}

func (s *service) GetEmailUser(id int64) (string, error) {
	u, err := s.findUserByID(context.Background(), s.d.Repo.DB(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return "", err
	}
	return u.Email, nil
}

func (s *service) GetEmailUserByUsername(username string) (string, error) {
	u, err := s.findUser(context.Background(), s.d.Repo.DB(), username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return "", err
	}
	return u.Email, nil
}

func (s *service) GetProfile(id int64) (*ProfileResult, error) {
	u, err := s.findUserByID(context.Background(), s.d.Repo.DB(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return nil, err
	}
	return &ProfileResult{IsBanned: u.IsBanned, Role: u.Role, AvatarURL: u.AvatarURL, Username: u.Username}, nil
}

func (s *service) GetTokenVersion(userID int64) (int64, error) {
	u, err := s.findUserByID(context.Background(), s.d.Repo.DB(), userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return 0, fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return 0, err
	}
	return u.TokenVersion, nil
}

func (s *service) SetTokenVersion(username string) error {
	ctx := context.Background()
	u, err := s.findUser(ctx, s.d.Repo.DB(), username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return err
	}
	u.TokenVersion++
	if err := s.d.Repo.Save(ctx, s.d.Repo.DB(), u); err != nil {
		return err
	}
	if err := s.d.Cache.Set(ctx, "TOKEN_VER:"+strconv.FormatInt(u.ID, 10), strconv.FormatInt(u.TokenVersion, 10), 10*time.Minute); err != nil {
		s.d.Log.Warn("SetTokenVersion cache failed", "userId", u.ID, "err", err)
	}
	return nil
}

func (s *service) GetBan(userID int64) (bool, error) {
	u, err := s.findUserByID(context.Background(), s.d.Repo.DB(), userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, fmt.Errorf("%w: User not found", ErrNotFound)
		}
		return false, err
	}
	return !u.IsBanned, nil
}

func (s *service) GetRealnameAvatar(userIDs []int64) ([]RealnameAvatarInfo, error) {
	if len(userIDs) == 0 {
		return []RealnameAvatarInfo{}, nil
	}
	return s.d.Repo.FindRealnameAvatar(context.Background(), s.d.Repo.DB(), userIDs)
}

func (s *service) GetAllUser() ([]UserSummary, error) {
	return s.d.Repo.FindAllUser(context.Background(), s.d.Repo.DB())
}

func (s *service) SendEmailToUser(req SendEmailToUserInput) error {
	ctx := context.Background()
	switch strings.ToUpper(req.Who) {
	case "ALL":
		emails, err := s.d.Repo.FindEmails(ctx, s.d.Repo.DB(), "")
		if err != nil {
			return err
		}
		s.emitEmails(emails, req.Title, emailtemplate.ManagerEmailTemplate(req.Title, req.Content, "", ""))
	case "ADMIN":
		emails, err := s.d.Repo.FindEmails(ctx, s.d.Repo.DB(), RoleAdmin)
		if err != nil {
			return err
		}
		s.emitEmails(emails, req.Title, emailtemplate.ManagerEmailTemplate(req.Title, req.Content, "ADMIN", "HDGSTUDIO"))
	default:
		user, err := s.findUser(ctx, s.d.Repo.DB(), req.Who)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return fmt.Errorf("%w: User not found", ErrNotFound)
			}
			return err
		}
		s.emitEmail("send_email", map[string]any{
			"to":      user.Email,
			"subject": req.Title,
			"html":    emailtemplate.ManagerEmailTemplate(req.Title, req.Content, user.Realname, user.Username),
		})
	}
	return nil
}

func (s *service) emitEmail(pattern string, payload map[string]any) {
	if s.d.EmailRMQ != nil {
		s.d.EmailRMQ.Emit(pattern, payload)
	}
}

func (s *service) emitEmails(emails []string, subject, html string) {
	if s.d.EmailRMQ != nil {
		s.d.EmailRMQ.Emit("send_emails", map[string]any{
			"emails":  emails,
			"subject": subject,
			"html":    html,
		})
	}
}

// ---------- Google OAuth ----------

func (s *service) LoginWithGoogle(tokenFromGoogle, platform string) (*GoogleLoginResult, error) {
	ctx := context.Background()
	payload, err := s.verifyGoogleToken(tokenFromGoogle, platform)
	if err != nil {
		return nil, err
	}
	if !payload.EmailVerified {
		return nil, fmt.Errorf("%w: Email Google chưa được xác thực", ErrPermissionDenied)
	}
	if payload.Email == "" || payload.Name == "" || payload.Picture == "" {
		return nil, fmt.Errorf("%w: Token thiếu trường dữ liệu, vui lòng đăng nhập lại!", ErrPermissionDenied)
	}

	user, err := s.findUser(ctx, s.d.Repo.DB(), payload.Email)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	register := false
	if err != nil { // not found -> đăng ký mới
		register = true
		user, err = s.registerWithGoogle(ctx, payload)
		if err != nil {
			return nil, err
		}
	}
	if user.IsBanned {
		return nil, fmt.Errorf("%w: Tài khoản đã bị khóa, vui lòng liên hệ Admin", ErrPermissionDenied)
	}
	pair, err := s.issueTokens(ctx, user, platform)
	if err != nil {
		return nil, err
	}
	return &GoogleLoginResult{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		AuthID:       user.ID,
		Role:         user.Role,
		Register:     register,
	}, nil
}

// verifyGoogleToken — TS: verifyIdToken({ idToken, audience: idCheck }).
// platform == "game" -> [GOOGLE_GAME_CLIENT_ID, "977963570920-...apps.googleusercontent.com"],
// ngược lại -> GOOGLE_CLIENT_ID. Go dùng golang.org/x/oauth2/google IDTokenVerifier
// qua http (chưa import package riêng — verify bằng JWK endpoint của Google).
func (s *service) verifyGoogleToken(idToken, platform string) (*GooglePayload, error) {
	audiences := []string{s.d.Google.ClientID}
	if platform == "game" {
		audiences = []string{s.d.Google.GameClientID, "977963570920-h0qat6jqr0j309m1326blhmu7516g0rj.apps.googleusercontent.com"}
	}
	payload, err := verifyGoogleIDToken(idToken, audiences)
	if err != nil {
		return nil, fmt.Errorf("%w: Google token không hợp lệ hoặc đã hết hạn", ErrUnauthenticated)
	}
	return payload, nil
}

func (s *service) registerWithGoogle(ctx context.Context, payload *GooglePayload) (*User, error) {
	passwordAccount := generateStrongPassword(14)
	hash, err := hashPassword(passwordAccount)
	if err != nil {
		return nil, err
	}
	user := &User{
		Username:  payload.Email,
		Password:  hash,
		Email:     payload.Email,
		Realname:  payload.Name,
		Role:      RoleUser,
		Type:      TypeGoogle,
		AvatarURL: payload.Picture,
		IsBanned:     false,
	}
	tx := s.d.Repo.Begin()
	if err := s.d.Repo.Save(ctx, tx, user); err != nil {
		_ = s.d.Repo.Rollback(tx)
		return nil, err
	}
	if err := s.d.Repo.CreateOutbox(ctx, tx, &OutboxEvent{
		ID:          uuid.NewString(),
		Payload:     RegisterPayload{AuthID: user.ID, GameName: payload.Name},
		Status:      OutboxPending,
		Retries:     0,
		MaxRetries:  3,
		NextRetryAt: time.Now(),
	}); err != nil {
		_ = s.d.Repo.Rollback(tx)
		return nil, err
	}
	if err := s.d.Repo.Commit(tx); err != nil {
		return nil, err
	}
	if err := s.callUserService(ctx, user.ID, payload.Name); err != nil {
		s.d.Log.Error("[google-register] fast path fail → compensate", "authId", user.ID, "err", err)
		_ = s.d.Repo.DeleteByID(ctx, s.d.Repo.DB(), user.ID)
		return nil, fmt.Errorf("%w: Đăng ký thất bại, vui lòng thử lại", ErrInternal)
	}
	if err := s.d.Repo.MarkOutboxDoneByAuthID(ctx, s.d.Repo.DB(), user.ID); err != nil {
		s.d.Log.Warn("[google-register] mark outbox DONE failed", "authId", user.ID, "err", err)
	}
	// Fire and forget — mail chào mừng (TS: mailerService.sendMail().catch).
	if s.d.Mailer != nil {
		savedUser := *user
		go func() {
			_ = s.d.Mailer.SendMail(savedUser.Email, "[NRO]Chào mừng tân thủ",
				emailtemplate.ManagerEmailTemplate(
					fmt.Sprintf("Chào mừng người chơi <br> %s", savedUser.Realname),
					fmt.Sprintf("Chào mừng bạn đã đến với thế giới Ngọc rồng online (thông qua cách đăng ký với google)<br><br>Đây là tài khoản đăng nhập game của bạn:<br><br><b>username</b>: %s<br><br><b>password</b>: %s<br><br>Vui lòng không chia sẻ thông tin trên cho bất kỳ ai<br><br><i>Lưu ý: Bạn có thể đổi mật khẩu tại website của game, bạn có thể dùng tài khoản này hoặc login bằng google trên website</i>.<br><br>Xin cảm ơn!", savedUser.Username, passwordAccount),
					savedUser.Realname, "",
				))
		}()
	}
	return user, nil
}
