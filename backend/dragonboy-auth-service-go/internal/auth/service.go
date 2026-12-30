package auth

import (
	"errors"
)

// Sentinel errors — handler map sang gRPC codes (giữ nguyên thông điệp tiếng Việt của TS).
var (
	ErrUnauthenticated    = errors.New("unauthenticated")
	ErrNotFound           = errors.New("not found")
	ErrAlreadyExists      = errors.New("already exists")
	ErrPermissionDenied   = errors.New("permission denied")
	ErrInvalidArgument    = errors.New("invalid argument")
	ErrInternal           = errors.New("internal error")
	ErrFailedPrecondition = errors.New("failed precondition")
	ErrLocked             = errors.New("locked") // LOCK: / sai mật khẩu quá nhiều
	ErrTooManyAttempts    = errors.New("too many attempts")
)

// Service — interface domain (gRPC handler chỉ gọi qua đây).
// Input dùng struct domain (không phụ thuộc proto), output struct domain.
// platform lấy từ gRPC metadata (controller TS: metadata.get('platform')[0]).
type Service interface {
	Register(req RegisterInput) (*RegisterResult, error)
	Login(req LoginInput, platform string) (*LoginResult, error)
	VerifyOTP(req VerifyOTPInput, platform string) (*VerifyOTPResult, error)
	Logout(refreshToken string) error
	Refresh(refreshToken, platform string) (*TokenPair, error)
	ChangePassword(req ChangePasswordInput, platform string) error
	SystemChangePassword(req SystemChangePasswordInput) error
	ResetPassword(req ResetPasswordInput, platform string) error
	RequestResetPassword(req RequestResetPasswordInput) error
	ChangeEmail(req ChangeEmailInput) error
	ChangeAvatar(req ChangeAvatarInput) error
	ChangeRole(req ChangeRoleInput) error
	BanUser(req BanUserInput) (*BanUserResult, error)
	UnbanUser(req UnbanUserInput) error
	ChangeRolePartner(req ChangeRolePartnerInput) error
	GetEmailUser(id int64) (string, error)
	GetEmailUserByUsername(username string) (string, error)
	GetProfile(id int64) (*ProfileResult, error)
	GetTokenVersion(userID int64) (int64, error)
	SetTokenVersion(username string) error
	GetBan(userID int64) (bool, error) // success = !biBan
	GetRealnameAvatar(userIDs []int64) ([]RealnameAvatarInfo, error)
	GetAllUser() ([]UserSummary, error)
	SendEmailToUser(req SendEmailToUserInput) error
	CheckAccount(req LoginInput) (*LoginResult, error)
	LoginWithGoogle(tokenFromGoogle, platform string) (*GoogleLoginResult, error)

	// Cron outbox (TS ScheduleModule): poll mỗi 5s, recover stuck mỗi 30s.
	PollOutbox()
	RecoverStuckProcessing()
}

type RegisterInput struct {
	Username string
	Password string
	Email    string
	Realname string
	GameName string
}

type RegisterResult struct {
	Success bool
	AuthID  int64
}

type LoginInput struct {
	Username string
	Password string
}

type LoginResult struct {
	SessionID    string // base64(username) — temp identifier, không phải session thật (giữ quirk TS)
	AccessToken  string
	RefreshToken string
	AuthID       int64
	Role         string
}

type VerifyOTPInput struct {
	SessionID string
	OTP       string
}

type VerifyOTPResult struct {
	AccessToken  string
	RefreshToken string
	AuthID       int64
	Role         string
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type ChangePasswordInput struct {
	SessionID   string
	OldPassword string
	NewPassword string
}

type SystemChangePasswordInput struct {
	SessionID      string
	NewPassword    string
	IdempotencyKey string
}

type ResetPasswordInput struct {
	Username    string
	OTP         string
	NewPassword string
}

type RequestResetPasswordInput struct {
	Username string
}

type ChangeEmailInput struct {
	SessionID      string
	NewEmail       string
	IdempotencyKey string
}

type ChangeAvatarInput struct {
	UserID    int64
	AvatarURL string
}

type ChangeRoleInput struct {
	Username string
	NewRole  string
}

type BanUserInput struct {
	Username string
}

type BanUserResult struct {
	Success bool
	UserID  int64
}

type UnbanUserInput struct {
	Username string
}

type ChangeRolePartnerInput struct {
	Username string
}

type ProfileResult struct {
	IsBanned     bool
	Role      string
	AvatarURL string
	Username  string
}

type RealnameAvatarInfo struct {
	UserID    int64
	Realname  string
	AvatarURL string
}

type UserSummary struct {
	UserID    int64
	Realname  string
	AvatarURL string
}

type SendEmailToUserInput struct {
	Who     string
	Title   string
	Content string
}

type GoogleLoginResult struct {
	AccessToken  string
	RefreshToken string
	AuthID       int64
	Role         string
	Register     bool
}
