package gateway

import (
	"net/http"

	socialpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/socialnetwork"
	"google.golang.org/protobuf/proto"
)

// SocialNetwork handler — port social_network.controller.ts.
// userId luôn lấy từ JWT và ghi đè vào request (TS: ...body, userId: req.user.userId).
// create-comment: nếu parentId != 0 → lấy comment gốc và (TS) gửi WebSocket
// notification. WebSocket defer (PORTING.md); gRPC CreateComment vẫn chạy.
// notification: TS ghi đè notification.userId = req.user.userId.

func (h *Handler) callSocial(r *http.Request, fn func() (proto.Message, error)) (proto.Message, error) {
	if h.clients == nil || h.clients.Social == nil {
		return nil, &HTTPError{Status: 503, Message: "SocialNetwork service unavailable"}
	}
	return h.grpcCall("SocialNetworkService", fn)
}

func (h *Handler) socialAddFriend(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.AddFriendRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.AddFriend(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialSentFriend(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.GetSentFriend(r.Context(), &socialpb.GetSentFriendRequest{UserId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialIncomingFriend(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.GetIncomingFriend(r.Context(), &socialpb.GetIncomingFriendRequest{UserId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialAcceptFriend(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.AcceptFriendRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.AcceptFriend(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialRejectFriend(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.RejectFriendRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.RejectFriend(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialAllFriend(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.GetAllFriend(r.Context(), &socialpb.GetAllFriendRequest{UserId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialUnfriend(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.UnfriendRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.Unfriend(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialBlockUser(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.BlockUserRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.BlockUser(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialCreateComment(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.CreateCommentRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.CreateComment(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	// TS: parentId != 0 → GetComment gốc, rồi WS notify người được reply.
	// WS defer — vẫn gọi GetComment để giữ hành vi phụ (log/validate).
	if req.GetParentId() != 0 {
		if _, gerr := h.callSocial(r, func() (proto.Message, error) {
			return h.clients.Social.GetComment(r.Context(), &socialpb.GetCommentRequest{CommentId: req.GetParentId()})
		}); gerr != nil {
			h.log.Warn("get parent comment failed", "err", gerr)
		}
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialGetAllComment(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	req := &socialpb.GetAllCommentRequest{
		PostId: queryInt(r, "postId", 0),
		UserId: claims.UserID,
	}
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.GetAllComment(r.Context(), req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialUpdateComment(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.UpdateCommentRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.UpdateComment(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialDeleteComment(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.DeleteCommentRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.DeleteComment(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialLikeComment(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.LikeCommentRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.LikeComment(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialUnlikeComment(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.UnlikeCommentRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.UnlikeComment(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialCreateNotification(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req socialpb.CreateNotificationRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	if req.GetNotification() != nil {
		req.Notification.UserId = claims.UserID
	}
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.CreateNotification(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) socialGetNotification(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callSocial(r, func() (proto.Message, error) {
		return h.clients.Social.GetNotificationByUser(r.Context(), &socialpb.GetNotificationByUserRequest{UserId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}
