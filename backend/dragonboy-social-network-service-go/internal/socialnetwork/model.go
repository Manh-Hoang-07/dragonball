package socialnetwork

import "time"

// Domain models — không có DB tag, không biết gì về GORM/proto.
// Layer khác (handler / repository) sẽ map qua/lại với type cụ thể của họ.
// Tên trường và trạng thái giữ nguyên bản TS.

const (
	// FriendStatus — khớp enum FriendStatus trong proto.
	FriendStatusPending  = int32(0)
	FriendStatusAccepted = int32(1)
	FriendStatusBlocked  = int32(2)
)

// Relation — bảng social_network. Một cặp user chỉ có tối đa một record
// (Unique(userId, friendId) ở DB), hướng do userId/friendId quy định.
type Relation struct {
	ID        int32
	UserID    int32
	FriendID  int32
	Status    int32
	CreatedAt time.Time
}

// ChatMessage — bảng chat.
type ChatMessage struct {
	ID        int32
	RoomID    string
	UserID    int32
	Content   string
	CreatedAt time.Time
}

// ChatGroup — bảng chat_groups.
type ChatGroup struct {
	ID          int32
	Name        string
	AvatarURL   string
	Description string
	OwnerID     int32
	MaxMember   int32
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// GroupMember — bảng chat_group_members.
type GroupMember struct {
	ID       int32
	GroupID  int32
	UserID   int32
	Role     int32
	JoinedAt time.Time
}

// Comment — bảng comments. Soft delete qua IsDelete.
type Comment struct {
	ID        int32
	PostID    int32
	ParentID  int32
	UserID    int32
	LikeCount int32
	IsDelete  bool
	Content   string
	CreatedAt time.Time
}

// CommentLike — bảng comment_likes, Unique(commentId, userId).
type CommentLike struct {
	ID        int32
	CommentID int32
	UserID    int32
	CreatedAt time.Time
}

// Notification — bảng notification.
type Notification struct {
	ID        int32
	UserID    int32
	Title     string
	Content   string
	CreatedAt time.Time
}

// RealnameAvatar — thông tin lấy từ auth service qua gRPC.
type RealnameAvatar struct {
	UserID    int32
	Realname  string
	AvatarURL string
}
