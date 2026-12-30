package socialnetwork

import "context"

// Repository là contract cho data access. Implementation cụ thể ở mysql/.
// Service consume repo nên service package sở hữu interface.
type Repository interface {
	// --- Quan hệ bạn bè (social_network) ---
	// FindRelationByPair tìm record theo bất kỳ hướng nào giữa cặp user.
	FindRelationByPair(ctx context.Context, userID, friendID int32) (*Relation, error)
	// FindRelationByIDAndStatus tìm theo id và status (Accept/Reject chỉ với PENDING).
	FindRelationByIDAndStatus(ctx context.Context, id, status int32) (*Relation, error)
	// FindAcceptedByPair tìm quan hệ ACCEPTED theo bất kỳ hướng nào.
	FindAcceptedByPair(ctx context.Context, userID, friendID int32) (*Relation, error)
	// ListSent: status PENDING mà user gửi, createdAt DESC.
	ListSent(ctx context.Context, userID int32) ([]Relation, error)
	// ListIncoming: status PENDING mà user nhận, createdAt DESC.
	ListIncoming(ctx context.Context, userID int32) ([]Relation, error)
	// ListAccepted: status ACCEPTED, user xuất hiện ở cả hai phía.
	ListAccepted(ctx context.Context, userID int32) ([]Relation, error)
	// SaveRelation insert khi ID==0, cập nhật khi có ID.
	SaveRelation(ctx context.Context, r *Relation) error
	DeleteRelation(ctx context.Context, id int32) error

	// --- Chat 1-1 (chat) ---
	SaveMessage(ctx context.Context, m *ChatMessage) error
	// ListMessagesByRoom trả về theo createdAt ASC.
	ListMessagesByRoom(ctx context.Context, roomID string) ([]ChatMessage, error)

	// --- Group (chat_groups / chat_group_members) ---
	SaveGroup(ctx context.Context, g *ChatGroup) error
	FindGroupByID(ctx context.Context, id int32) (*ChatGroup, error)
	CountGroupMembers(ctx context.Context, groupID int32) (int64, error)
	FindGroupMember(ctx context.Context, groupID, userID int32) (*GroupMember, error)
	// ListGroupMembersByUserIDs lọc theo groupId + userId IN (...).
	ListGroupMembersByUserIDs(ctx context.Context, groupID int32, userIDs []int32) ([]GroupMember, error)
	SaveGroupMembers(ctx context.Context, members []GroupMember) error
	// ListMembershipsByUser trả về các membership của user (dùng lấy groupId).
	ListMembershipsByUser(ctx context.Context, userID int32) ([]GroupMember, error)
	ListGroupsByIDs(ctx context.Context, groupIDs []int32) ([]ChatGroup, error)

	// --- Comment (comments / comment_likes) ---
	FindCommentByID(ctx context.Context, id int32) (*Comment, error)
	SaveComment(ctx context.Context, c *Comment) error
	// ListCommentsByPost trả về theo createdAt ASC.
	ListCommentsByPost(ctx context.Context, postID int32) ([]Comment, error)
	// FindLikedCommentIDs trả về commentId mà user đã like trong danh sách.
	FindLikedCommentIDs(ctx context.Context, userID int32, commentIDs []int32) ([]int32, error)
	SaveCommentLike(ctx context.Context, l *CommentLike) error
	DeleteCommentLike(ctx context.Context, commentID, userID int32) error
	// AdjustLikeCount cộng/trừ likeCount (delta +1 like, -1 unlike).
	AdjustLikeCount(ctx context.Context, commentID, delta int32) error

	// --- Notification ---
	SaveNotification(ctx context.Context, n *Notification) error
	// ListNotificationsByUser trả về theo createdAt ASC.
	ListNotificationsByUser(ctx context.Context, userID int32) ([]Notification, error)
}
