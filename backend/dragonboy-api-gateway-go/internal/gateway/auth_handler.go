package gateway

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net/http"

	authpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/auth"
	socialpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/socialnetwork"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

// Auth handler — port auth.controller.ts + auth.service.ts.
// Mọi route gọi auth gRPC qua grpcCall (map lỗi gRPC → HTTP, circuit breaker).
// platform: header x-platform (mặc định 'web') → metadata gRPC 'platform',
// giống controller TS. Register/login/verify-otp/refresh/reset-password/
// login-google/change-password truyền metadata; logout/change-email/
// change-avatar/change-role-partner/profile/all-user không truyền
// (TS chỉ set metadata ở các handler có metadata param).

func (h *Handler) authUnavailable() *HTTPError {
	if h.clients == nil || h.clients.Auth == nil {
		return &HTTPError{Status: 503, Message: "Auth service unavailable"}
	}
	return nil
}

func (h *Handler) callAuth(r *http.Request, fn func() (proto.Message, error)) (proto.Message, error) {
	if he := h.authUnavailable(); he != nil {
		return nil, he
	}
	return h.grpcCall("AuthService", fn)
}

func (h *Handler) platformMD(r *http.Request) metadata.MD {
	return metadata.Pairs("platform", platformFromHeader(r))
}

func (h *Handler) decodeBody(r *http.Request, v any) error {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return errf(400, "Bad Request")
	}
	if err := UnmarshalJSON(data, v.(proto.Message)); err != nil {
		return errf(400, "Bad Request: %v", err)
	}
	return nil
}

func (h *Handler) writeProto(w http.ResponseWriter, r *http.Request, msg proto.Message) {
	data, err := MarshalJSON(msg)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_, _ = w.Write(data)
}

// ---- Public ----

func (h *Handler) authRegister(w http.ResponseWriter, r *http.Request) {
	var req authpb.RegisterRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		return h.clients.Auth.Register(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authLogin(w http.ResponseWriter, r *http.Request) {
	var req authpb.LoginRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	md := h.platformMD(r)
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		ctx := metadata.NewOutgoingContext(r.Context(), md)
		return h.clients.Auth.Login(ctx, &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authLoginWithGoogle(w http.ResponseWriter, r *http.Request) {
	var req authpb.LoginWithGoogleRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	md := h.platformMD(r)
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		ctx := metadata.NewOutgoingContext(r.Context(), md)
		return h.clients.Auth.LoginWithGoogle(ctx, &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authVerifyOtp(w http.ResponseWriter, r *http.Request) {
	var req authpb.VerifyOtpRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	md := h.platformMD(r)
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		ctx := metadata.NewOutgoingContext(r.Context(), md)
		return h.clients.Auth.VerifyOTP(ctx, &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authLogout(w http.ResponseWriter, r *http.Request) {
	var req authpb.LogoutRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		return h.clients.Auth.Logout(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authRefresh(w http.ResponseWriter, r *http.Request) {
	var req authpb.RefreshRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	md := h.platformMD(r)
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		ctx := metadata.NewOutgoingContext(r.Context(), md)
		return h.clients.Auth.Refresh(ctx, &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authRequestResetPassword(w http.ResponseWriter, r *http.Request) {
	var req authpb.RequestResetPasswordRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		return h.clients.Auth.RequestResetPassword(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authResetPassword(w http.ResponseWriter, r *http.Request) {
	var req authpb.ResetPasswordRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	md := h.platformMD(r)
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		ctx := metadata.NewOutgoingContext(r.Context(), md)
		return h.clients.Auth.ResetPassword(ctx, &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

// ---- JWT-protected ----

func (h *Handler) authGetBan(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		return h.clients.Auth.GetBan(r.Context(), &authpb.GetBanRequest{UserId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req authpb.ChangePasswordRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	// TS: sessionId = base64(username)
	req.SessionId = base64.StdEncoding.EncodeToString([]byte(claims.Username))
	md := h.platformMD(r)
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		ctx := metadata.NewOutgoingContext(r.Context(), md)
		return h.clients.Auth.ChangePassword(ctx, &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if cr, ok := resp.(*authpb.ChangePasswordResponse); ok && cr.GetSuccess() {
		h.emitAuthRevoke(claims.UserID)
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authChangeEmail(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req authpb.ChangeEmailRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.SessionId = base64.StdEncoding.EncodeToString([]byte(claims.Username))
	req.IdempotencyKey = "API_GATEWAY: " + randomUUID()
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		return h.clients.Auth.ChangeEmail(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authChangeAvatar(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req authpb.ChangeAvatarRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		return h.clients.Auth.ChangeAvatar(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authChangeRolePartner(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	if he := h.requireRoles(claims, "USER"); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		return h.clients.Auth.ChangeRolePartner(r.Context(), &authpb.ChangeRolePartnerRequest{Username: claims.Username})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if cr, ok := resp.(*authpb.ChangeRolePartnerResponse); ok && cr.GetSuccess() {
		// TS: socialService.createNotification + wsChatGateway.sendCommentNotification
		// Notification best-effort — không block response.
		if h.clients.Social != nil {
			_, _ = h.clients.Social.CreateNotification(r.Context(), &socialpb.CreateNotificationRequest{
				Notification: &socialpb.Notification{
					UserId:  claims.UserID,
					Title:   "Đổi role thành công",
					Content: "Chúc mừng bạn đã đổi role thành Cộng Tác Viên thành công, vui lòng hợp tác vui vẻ với bạn trong tương lai!",
				},
			})
		}
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authProfile(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		return h.clients.Auth.GetProfile(r.Context(), &authpb.GetProfileRequest{Id: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) authGetAllUser(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAuth(r); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callAuth(r, func() (proto.Message, error) {
		return h.clients.Auth.GetAllUser(r.Context(), &authpb.GetAllUserRequest{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func randomUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b[:4]) + "-" + hex.EncodeToString(b[4:6]) + "-" + hex.EncodeToString(b[6:8]) + "-" + hex.EncodeToString(b[8:10]) + "-" + hex.EncodeToString(b[10:16])
}
