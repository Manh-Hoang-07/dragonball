package auth

import (
	"context"
	"errors"
	"strings"

	pb "github.com/DANG-PH/auth-service-go/internal/protocol/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Handler — gRPC layer. Map sentinel error của service sang gRPC codes, giữ
// nguyên thông điệp tiếng Việt. Controller TS đọc platform từ metadata
// ('platform' = 'web' | 'app' | 'game'); RPC không có metadata -> platform "".
type Handler struct {
	pb.UnimplementedAuthServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func platformFromMeta(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	vals := md.Get("platform")
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	switch {
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, stripSentinel(msg))
	case errors.Is(err, ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, stripSentinel(msg))
	case errors.Is(err, ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, stripSentinel(msg))
	case errors.Is(err, ErrPermissionDenied):
		return status.Error(codes.PermissionDenied, stripSentinel(msg))
	case errors.Is(err, ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, stripSentinel(msg))
	case errors.Is(err, ErrFailedPrecondition):
		return status.Error(codes.FailedPrecondition, stripSentinel(msg))
	case errors.Is(err, ErrInternal):
		return status.Error(codes.Internal, stripSentinel(msg))
	default:
		return status.Error(codes.Internal, stripSentinel(msg))
	}
}

// stripSentinel bỏ "unauthenticated: ", "not found: " ... khỏi message.
func stripSentinel(msg string) string {
	for _, p := range []string{"unauthenticated: ", "not found: ", "already exists: ", "permission denied: ", "invalid argument: ", "failed precondition: ", "internal error: "} {
		if strings.HasPrefix(msg, p) {
			return msg[len(p):]
		}
	}
	return msg
}

func (h *Handler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	res, err := h.svc.Register(toRegisterInput(req))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.RegisterResponse{Success: res.Success, AuthId: int32(res.AuthID)}, nil
}

func (h *Handler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	res, err := h.svc.Login(toLoginInput(req), platformFromMeta(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.LoginResponse{
		SessionId:    res.SessionID,
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
		AuthId:        int32(res.AuthID),
		Role:          res.Role,
	}, nil
}

func (h *Handler) VerifyOTP(ctx context.Context, req *pb.VerifyOtpRequest) (*pb.VerifyOtpResponse, error) {
	res, err := h.svc.VerifyOTP(toVerifyOTPInput(req), platformFromMeta(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.VerifyOtpResponse{
		AccessToken: res.AccessToken, RefreshToken: res.RefreshToken,
		AuthId: int32(res.AuthID), Role: res.Role,
	}, nil
}

func (h *Handler) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	if err := h.svc.Logout(req.RefreshToken); err != nil {
		return nil, mapErr(err)
	}
	return &pb.LogoutResponse{Success: true}, nil
}

func (h *Handler) Refresh(ctx context.Context, req *pb.RefreshRequest) (*pb.RefreshResponse, error) {
	pair, err := h.svc.Refresh(req.RefreshToken, platformFromMeta(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.RefreshResponse{AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken}, nil
}

func (h *Handler) ChangePassword(ctx context.Context, req *pb.ChangePasswordRequest) (*pb.ChangePasswordResponse, error) {
	if err := h.svc.ChangePassword(toChangePasswordInput(req), platformFromMeta(ctx)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.ChangePasswordResponse{Success: true}, nil
}

func (h *Handler) SystemChangePassword(ctx context.Context, req *pb.SystemChangePasswordRequest) (*pb.SystemChangePasswordResponse, error) {
	if err := h.svc.SystemChangePassword(toSystemChangePasswordInput(req)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.SystemChangePasswordResponse{Success: true}, nil
}

func (h *Handler) ResetPassword(ctx context.Context, req *pb.ResetPasswordRequest) (*pb.ResetPasswordResponse, error) {
	if err := h.svc.ResetPassword(toResetPasswordInput(req), platformFromMeta(ctx)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.ResetPasswordResponse{Success: true}, nil
}

func (h *Handler) RequestResetPassword(ctx context.Context, req *pb.RequestResetPasswordRequest) (*pb.RequestResetPasswordResponse, error) {
	if err := h.svc.RequestResetPassword(toRequestResetPasswordInput(req)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.RequestResetPasswordResponse{Success: true}, nil
}

func (h *Handler) ChangeEmail(ctx context.Context, req *pb.ChangeEmailRequest) (*pb.ChangeEmailResponse, error) {
	if err := h.svc.ChangeEmail(toChangeEmailInput(req)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.ChangeEmailResponse{Success: true}, nil
}

func (h *Handler) ChangeAvatar(ctx context.Context, req *pb.ChangeAvatarRequest) (*pb.ChangeAvatarResponse, error) {
	if err := h.svc.ChangeAvatar(toChangeAvatarInput(req)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.ChangeAvatarResponse{Success: true}, nil
}

func (h *Handler) ChangeRole(ctx context.Context, req *pb.ChangeRoleRequest) (*pb.ChangeRoleResponse, error) {
	if err := h.svc.ChangeRole(toChangeRoleInput(req)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.ChangeRoleResponse{Success: true}, nil
}

func (h *Handler) BanUser(ctx context.Context, req *pb.BanUserRequest) (*pb.BanUserResponse, error) {
	res, err := h.svc.BanUser(toBanUserInput(req))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.BanUserResponse{Success: res.Success, UserId: int32(res.UserID)}, nil
}

func (h *Handler) UnbanUser(ctx context.Context, req *pb.UnbanUserRequest) (*pb.UnbanUserResponse, error) {
	if err := h.svc.UnbanUser(toUnbanUserInput(req)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.UnbanUserResponse{Success: true}, nil
}

func (h *Handler) ChangeRolePartner(ctx context.Context, req *pb.ChangeRolePartnerRequest) (*pb.ChangeRolePartnerResponse, error) {
	if err := h.svc.ChangeRolePartner(toChangeRolePartnerInput(req)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.ChangeRolePartnerResponse{Success: true}, nil
}

func (h *Handler) GetEmailUser(ctx context.Context, req *pb.GetEmailUserRequest) (*pb.GetEmailUserResponse, error) {
	email, err := h.svc.GetEmailUser(int64(req.Id))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.GetEmailUserResponse{Email: email}, nil
}

func (h *Handler) GetEmailUserByUsername(ctx context.Context, req *pb.GetEmailUserByUsernameRequest) (*pb.GetEmailUserByUsernameResponse, error) {
	email, err := h.svc.GetEmailUserByUsername(req.Username)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.GetEmailUserByUsernameResponse{Email: email}, nil
}

func (h *Handler) GetProfile(ctx context.Context, req *pb.GetProfileRequest) (*pb.GetProfileReponse, error) {
	res, err := h.svc.GetProfile(int64(req.Id))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.GetProfileReponse{
		BiBan: res.IsBanned, Role: res.Role, AvatarUrl: res.AvatarURL, Username: res.Username,
	}, nil
}

func (h *Handler) GetTokenVersion(ctx context.Context, req *pb.GetTokenVersionRequest) (*pb.GetTokenVersionResponse, error) {
	v, err := h.svc.GetTokenVersion(int64(req.UserId))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.GetTokenVersionResponse{TokenVersion: int32(v)}, nil
}

func (h *Handler) SetTokenVersion(ctx context.Context, req *pb.SetTokenVersionRequest) (*pb.SetTokenVersionResponse, error) {
	if err := h.svc.SetTokenVersion(req.Username); err != nil {
		return nil, mapErr(err)
	}
	return &pb.SetTokenVersionResponse{Success: true}, nil
}

func (h *Handler) GetBan(ctx context.Context, req *pb.GetBanRequest) (*pb.GetBanResponse, error) {
	ok, err := h.svc.GetBan(int64(req.UserId))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.GetBanResponse{Success: ok}, nil
}

func (h *Handler) GetRealnameAvatar(ctx context.Context, req *pb.GetRealnameAvatarRequest) (*pb.GetRealnameAvatarResponse, error) {
	ids := make([]int64, len(req.UserIds))
	for i, id := range req.UserIds {
		ids[i] = int64(id)
	}
	infos, err := h.svc.GetRealnameAvatar(ids)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]*pb.RealnameAvatarInfo, 0, len(infos))
	for _, info := range infos {
		out = append(out, &pb.RealnameAvatarInfo{
			UserId: int32(info.UserID), Realname: info.Realname, AvatarUrl: info.AvatarURL,
		})
	}
	return &pb.GetRealnameAvatarResponse{RealnameAvatarInfo: out}, nil
}

func (h *Handler) GetAllUser(ctx context.Context, req *pb.GetAllUserRequest) (*pb.GetAllUserResponse, error) {
	users, err := h.svc.GetAllUser()
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]*pb.UserTraVe, 0, len(users))
	for _, u := range users {
		out = append(out, &pb.UserTraVe{UserId: int32(u.UserID), Realname: u.Realname, AvatarUrl: u.AvatarURL})
	}
	return &pb.GetAllUserResponse{UserTraVe: out}, nil
}

func (h *Handler) SendEmailToUser(ctx context.Context, req *pb.SendEmailToUserRequest) (*pb.SendemailToUserResponse, error) {
	if err := h.svc.SendEmailToUser(toSendEmailToUserInput(req)); err != nil {
		return nil, mapErr(err)
	}
	return &pb.SendemailToUserResponse{Success: true}, nil
}

func (h *Handler) CheckAccount(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	res, err := h.svc.CheckAccount(toLoginInput(req))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.LoginResponse{SessionId: res.SessionID}, nil
}

func (h *Handler) LoginWithGoogle(ctx context.Context, req *pb.LoginWithGoogleRequest) (*pb.LoginWithGoogleResponse, error) {
	res, err := h.svc.LoginWithGoogle(req.TokenFromGoogle, platformFromMeta(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.LoginWithGoogleResponse{
		AccessToken: res.AccessToken, RefreshToken: res.RefreshToken,
		AuthId: int32(res.AuthID), Role: res.Role, Register: res.Register,
	}, nil
}
