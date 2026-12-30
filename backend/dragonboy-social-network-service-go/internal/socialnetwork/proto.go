package socialnetwork

import (
	"time"

	pb "github.com/DANG-PH/social-network-service-go/internal/protocol/pb"
)

// Map domain model sang proto message. Handler chỉ gọi các hàm này,
// không tự map field — tránh lệch tên giữa các RPC.

// isoTime trả về dạng toISOString() như bản TS.
func isoTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z07:00")
}

func (r Relation) toProtoStatus() pb.FriendStatus {
	return pb.FriendStatus(r.Status)
}

// toRelationFriendInfo map quan hệ thành RelationFriendInfo.
// friendID là id của "người kia" (đối tác), name/avatar từ map auth.
func toRelationFriendInfo(r Relation, friendID int32, avatars map[int32]RealnameAvatar) *pb.RelationFriendInfo {
	av := avatars[friendID]
	return &pb.RelationFriendInfo{
		RelationId:     r.ID,
		FriendId:       friendID,
		FriendRealname: av.Realname,
		AvatarUrl:      av.AvatarURL,
		Status:         r.toProtoStatus(),
		CreateAt:       isoTime(r.CreatedAt),
	}
}

func (r Relation) toAddFriendResponse() *pb.AddFriendResponse {
	return &pb.AddFriendResponse{
		RelationId: r.ID,
		UserId:     r.UserID,
		FriendId:   r.FriendID,
		Status:     r.toProtoStatus(),
		CreateAt:   isoTime(r.CreatedAt),
	}
}

// toFriendInfo map quan hệ ACCEPTED thành FriendInfo.
func toFriendInfo(r Relation, userID int32, avatars map[int32]RealnameAvatar) *pb.FriendInfo {
	friendID := otherID(r, userID)
	av := avatars[friendID]
	return &pb.FriendInfo{
		FriendId:       friendID,
		FriendRealname: av.Realname,
		AvatarUrl:      av.AvatarURL,
		Status:         r.toProtoStatus(),
	}
}

func (m ChatMessage) toProto(avatars map[int32]RealnameAvatar) *pb.MessageTraVe {
	av := avatars[m.UserID]
	return &pb.MessageTraVe{
		RoomId:    m.RoomID,
		UserId:    m.UserID,
		AvatarUrl: av.AvatarURL,
		Realname:  av.Realname,
		Content:   m.Content,
		// Bản TS: toLocaleString('vi-VN', Asia/Ho_Chi_Minh).
		CreateAt: m.CreatedAt.In(time.FixedZone("Asia/Ho_Chi_Minh", 7*60*60)).Format("02/01/2006, 15:04:05"),
	}
}

func (g ChatGroup) toGroupInfo() *pb.GroupInfo {
	desc := g.Description
	return &pb.GroupInfo{
		GroupId:     g.ID,
		Name:        g.Name,
		AvatarUrl:   g.AvatarURL,
		Description: desc,
		OwnerId:     g.OwnerID,
	}
}

func (c *CommentNode) toProto() *pb.CommentNode {
	children := make([]*pb.CommentNode, 0, len(c.Children))
	for _, ch := range c.Children {
		children = append(children, ch.toProto())
	}
	return &pb.CommentNode{
		Id:                   c.ID,
		PostId:               c.PostID,
		ParentId:             c.ParentID,
		UserId:               c.UserID,
		Content:              c.Content,
		CreatedAt:            c.CreatedAt,
		LikeCount:            c.LikeCount,
		IsLikedByCurrentUser: c.IsLikedByCurrentUser,
		IsDelete:             c.IsDelete,
		Realname:             c.Realname,
		AvatarUrl:            c.AvatarURL,
		Children:             children,
	}
}

// commentToNodeProto map Comment (GetComment / CreateComment) thành CommentNode.
// Bản TS GetComment không gọi auth -> realname/avatar rỗng, children rỗng.
func commentToNodeProto(c *Comment, av RealnameAvatar, isLiked bool) *pb.CommentNode {
	content := c.Content
	if c.IsDelete {
		content = "Comment này đã bị xóa"
	}
	return &pb.CommentNode{
		Id:                   c.ID,
		PostId:               c.PostID,
		ParentId:             c.ParentID,
		UserId:               c.UserID,
		Content:              content,
		CreatedAt:            isoTime(c.CreatedAt),
		LikeCount:            c.LikeCount,
		IsLikedByCurrentUser: isLiked,
		IsDelete:             c.IsDelete,
		Realname:             av.Realname,
		AvatarUrl:            av.AvatarURL,
		Children:             []*pb.CommentNode{},
	}
}

func (n Notification) toProto() *pb.Notification {
	return &pb.Notification{
		UserId:  n.UserID,
		Title:   n.Title,
		Content: n.Content,
	}
}
