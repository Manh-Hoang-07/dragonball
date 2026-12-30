package socialnetwork

import (
	"context"
	"errors"

	pb "github.com/DANG-PH/social-network-service-go/internal/protocol/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Handler implement pb.SocialNetworkServiceServer. Embed Unimplemented...
// để proto thêm RPC mới không làm build vỡ.
type Handler struct {
	pb.UnimplementedSocialNetworkServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// mapErr map sentinel của service layer sang mã gRPC, giữ nguyên thông điệp.
// Nhờ Is() của typed error, message tiếng Việt vẫn tới được gateway.
func mapErr(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, ErrPermissionDenied):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, ErrFailedPrecondition):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, ErrResourceExhausted):
		return status.Error(codes.ResourceExhausted, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

/* ================= BẠN BÈ ================= */

func (h *Handler) AddFriend(ctx context.Context, req *pb.AddFriendRequest) (*pb.AddFriendResponse, error) {
	r, err := h.svc.AddFriend(ctx, req.UserId, req.FriendId)
	if err != nil {
		return nil, mapErr(err)
	}
	return r.toAddFriendResponse(), nil
}

func (h *Handler) GetSentFriend(ctx context.Context, req *pb.GetSentFriendRequest) (*pb.GetSentFriendResponse, error) {
	rows, avatars, err := h.svc.GetSentFriend(ctx, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	avMap := avatarMapOf(avatars)
	resp := &pb.GetSentFriendResponse{RelationFriendInfo: make([]*pb.RelationFriendInfo, 0, len(rows))}
	for _, r := range rows {
		resp.RelationFriendInfo = append(resp.RelationFriendInfo, toRelationFriendInfo(r, r.FriendID, avMap))
	}
	return resp, nil
}

func (h *Handler) GetIncomingFriend(ctx context.Context, req *pb.GetIncomingFriendRequest) (*pb.GetIncomingFriendResponse, error) {
	rows, avatars, err := h.svc.GetIncomingFriend(ctx, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	avMap := avatarMapOf(avatars)
	resp := &pb.GetIncomingFriendResponse{RelationFriendInfo: make([]*pb.RelationFriendInfo, 0, len(rows))}
	for _, r := range rows {
		// Người gửi là userId của record, friendId trong response = người gửi.
		resp.RelationFriendInfo = append(resp.RelationFriendInfo, toRelationFriendInfo(r, r.UserID, avMap))
	}
	return resp, nil
}

func (h *Handler) AcceptFriend(ctx context.Context, req *pb.AcceptFriendRequest) (*pb.AcceptFriendResponse, error) {
	r, err := h.svc.AcceptFriend(ctx, req.RelationId, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	// Bản TS cố tình trả placeholder cho realname/avatar.
	return &pb.AcceptFriendResponse{RelationFriendInfo: &pb.RelationFriendInfo{
		RelationId:     r.ID,
		FriendId:       r.UserID,
		FriendRealname: "Vui lòng xem thông tin bạn bè",
		AvatarUrl:      "Vui lòng xem thông tin bạn bè",
		Status:         r.toProtoStatus(),
		CreateAt:       isoTime(r.CreatedAt),
	}}, nil
}

func (h *Handler) RejectFriend(ctx context.Context, req *pb.RejectFriendRequest) (*pb.RejectFriendResponse, error) {
	if err := h.svc.RejectFriend(ctx, req.RelationId, req.UserId); err != nil {
		return nil, mapErr(err)
	}
	return &pb.RejectFriendResponse{Success: true}, nil
}

func (h *Handler) GetAllFriend(ctx context.Context, req *pb.GetAllFriendRequest) (*pb.GetAllFriendResponse, error) {
	rows, avatars, err := h.svc.GetAllFriend(ctx, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	avMap := avatarMapOf(avatars)
	resp := &pb.GetAllFriendResponse{FriendInfo: make([]*pb.FriendInfo, 0, len(rows))}
	for _, r := range rows {
		resp.FriendInfo = append(resp.FriendInfo, toFriendInfo(r, req.UserId, avMap))
	}
	return resp, nil
}

func (h *Handler) Unfriend(ctx context.Context, req *pb.UnfriendRequest) (*pb.UnfriendResponse, error) {
	if err := h.svc.Unfriend(ctx, req.UserId, req.FriendId); err != nil {
		return nil, mapErr(err)
	}
	return &pb.UnfriendResponse{Success: true}, nil
}

func (h *Handler) BlockUser(ctx context.Context, req *pb.BlockUserRequest) (*pb.BlockUserResponse, error) {
	if err := h.svc.BlockUser(ctx, req.UserId, req.FriendId); err != nil {
		return nil, mapErr(err)
	}
	return &pb.BlockUserResponse{Success: true}, nil
}

func (h *Handler) CanChat(ctx context.Context, req *pb.CanChatRequest) (*pb.CanChatResponse, error) {
	if err := h.svc.CanChat(ctx, req.UserId, req.FriendId); err != nil {
		return nil, mapErr(err)
	}
	return &pb.CanChatResponse{CanChat: true}, nil
}

/* ================= CHAT / GROUP ================= */

func (h *Handler) SaveMessage(ctx context.Context, req *pb.SaveMessageRequest) (*pb.SaveMessageResponse, error) {
	var roomID, content string
	var userID int32
	if req.Message != nil {
		roomID, userID, content = req.Message.RoomId, req.Message.UserId, req.Message.Content
	}
	if err := h.svc.SaveMessage(ctx, roomID, userID, content); err != nil {
		return nil, mapErr(err)
	}
	return &pb.SaveMessageResponse{Success: true}, nil
}

func (h *Handler) GetMessage(ctx context.Context, req *pb.GetMessageRequest) (*pb.GetMessageResponse, error) {
	msgs, avatars, err := h.svc.GetMessage(ctx, req.UserId, req.RoomId)
	if err != nil {
		return nil, mapErr(err)
	}
	avMap := avatarMapOf(avatars)
	resp := &pb.GetMessageResponse{Message: make([]*pb.MessageTraVe, 0, len(msgs))}
	for _, m := range msgs {
		resp.Message = append(resp.Message, m.toProto(avMap))
	}
	return resp, nil
}

func (h *Handler) CreateGroup(ctx context.Context, req *pb.CreateGroupRequest) (*pb.CreateGroupResponse, error) {
	if err := h.svc.CreateGroup(ctx, req.Name, req.AvatarUrl, req.Description, req.OwnerId, req.MaxMember, req.UserId); err != nil {
		return nil, mapErr(err)
	}
	return &pb.CreateGroupResponse{Success: true}, nil
}

func (h *Handler) AddUserToGroup(ctx context.Context, req *pb.AddUserToGroupRequest) (*pb.AddUserToGroupResponse, error) {
	if err := h.svc.AddUserToGroup(ctx, req.UserId, req.GroupId, req.Role); err != nil {
		return nil, mapErr(err)
	}
	return &pb.AddUserToGroupResponse{Success: true}, nil
}

func (h *Handler) CheckGroupUser(ctx context.Context, req *pb.CheckGroupUserRequest) (*pb.CheckGroupUserResponse, error) {
	ok, err := h.svc.CheckGroupUser(ctx, req.UserId, req.GroupId)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.CheckGroupUserResponse{Success: ok}, nil
}

func (h *Handler) GetAllGroup(ctx context.Context, req *pb.GetAllGroupRequest) (*pb.GetAllGroupResponse, error) {
	groups, err := h.svc.GetAllGroup(ctx, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.GetAllGroupResponse{GroupInfo: make([]*pb.GroupInfo, 0, len(groups))}
	for _, g := range groups {
		resp.GroupInfo = append(resp.GroupInfo, g.toGroupInfo())
	}
	return resp, nil
}

/* ================= COMMENT ================= */

func (h *Handler) CreateComment(ctx context.Context, req *pb.CreateCommentRequest) (*pb.CreateCommentResponse, error) {
	c, av, err := h.svc.CreateComment(ctx, req.PostId, req.ParentId, req.UserId, req.Content)
	if err != nil {
		return nil, mapErr(err)
	}
	return &pb.CreateCommentResponse{Comment: commentToNodeProto(c, av, false)}, nil
}

func (h *Handler) GetAllComment(ctx context.Context, req *pb.GetAllCommentRequest) (*pb.GetAllCommentResponse, error) {
	nodes, err := h.svc.GetAllComment(ctx, req.PostId, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.GetAllCommentResponse{Comments: make([]*pb.CommentNode, 0, len(nodes))}
	for _, n := range nodes {
		resp.Comments = append(resp.Comments, n.toProto())
	}
	return resp, nil
}

func (h *Handler) GetComment(ctx context.Context, req *pb.GetCommentRequest) (*pb.GetCommentResponse, error) {
	c, err := h.svc.GetComment(ctx, req.CommentId)
	if err != nil {
		return nil, mapErr(err)
	}
	// Bản TS GetComment không gọi auth, không check like.
	return &pb.GetCommentResponse{Comment: commentToNodeProto(c, RealnameAvatar{}, false)}, nil
}

func (h *Handler) UpdateComment(ctx context.Context, req *pb.UpdateCommentRequest) (*pb.UpdateCommentResponse, error) {
	if err := h.svc.UpdateComment(ctx, req.CommentId, req.UserId, req.Content); err != nil {
		return nil, mapErr(err)
	}
	return &pb.UpdateCommentResponse{Success: true}, nil
}

func (h *Handler) DeleteComment(ctx context.Context, req *pb.DeleteCommentRequest) (*pb.DeleteCommentResponse, error) {
	if err := h.svc.DeleteComment(ctx, req.CommentId, req.UserId); err != nil {
		return nil, mapErr(err)
	}
	return &pb.DeleteCommentResponse{Success: true}, nil
}

func (h *Handler) LikeComment(ctx context.Context, req *pb.LikeCommentRequest) (*pb.LikeCommentResponse, error) {
	if err := h.svc.LikeComment(ctx, req.CommentId, req.UserId); err != nil {
		return nil, mapErr(err)
	}
	return &pb.LikeCommentResponse{Success: true}, nil
}

func (h *Handler) UnlikeComment(ctx context.Context, req *pb.UnlikeCommentRequest) (*pb.UnlikeCommentResponse, error) {
	if err := h.svc.UnlikeComment(ctx, req.CommentId, req.UserId); err != nil {
		return nil, mapErr(err)
	}
	return &pb.UnlikeCommentResponse{Success: true}, nil
}

/* ================= NOTIFICATION ================= */

func (h *Handler) CreateNotification(ctx context.Context, req *pb.CreateNotificationRequest) (*pb.CreateNotificationResponse, error) {
	if req.Notification == nil {
		return nil, mapErr(&InvalidArgumentError{Msg: "Thiếu trường dữ liệu"})
	}
	if err := h.svc.CreateNotification(ctx, req.Notification.UserId, req.Notification.Title, req.Notification.Content); err != nil {
		return nil, mapErr(err)
	}
	return &pb.CreateNotificationResponse{Success: true}, nil
}

func (h *Handler) GetNotificationByUser(ctx context.Context, req *pb.GetNotificationByUserRequest) (*pb.GetNotificationByUserResponse, error) {
	rows, err := h.svc.GetNotificationByUser(ctx, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &pb.GetNotificationByUserResponse{Notification: make([]*pb.Notification, 0, len(rows))}
	for _, n := range rows {
		resp.Notification = append(resp.Notification, n.toProto())
	}
	return resp, nil
}
