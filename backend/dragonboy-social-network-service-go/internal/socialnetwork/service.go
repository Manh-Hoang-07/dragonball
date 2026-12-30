package socialnetwork

import (
	"context"
	"errors"
)

// Sentinel errors để handler map sang đúng mã gRPC như bản TS.
// Tách riêng để service không cần biết gì về gRPC status code.
var (
	ErrNotFound     = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrInvalidArgument   = errors.New("invalid argument")
)

// NotFoundError giữ thông điệp tiếng Việt của bản TS.
type NotFoundError struct{ Msg string }

func (e *NotFoundError) Error() string { return e.Msg }

func (e *NotFoundError) Is(target error) bool { return target == ErrNotFound }

// AlreadyExistsError giữ thông điệp tiếng Việt của bản TS.
type AlreadyExistsError struct{ Msg string }

func (e *AlreadyExistsError) Error() string { return e.Msg }

func (e *AlreadyExistsError) Is(target error) bool { return target == ErrAlreadyExists }

// InvalidArgumentError giữ thông điệp tiếng Việt của bản TS.
type InvalidArgumentError struct{ Msg string }

func (e *InvalidArgumentError) Error() string { return e.Msg }

func (e *InvalidArgumentError) Is(target error) bool { return target == ErrInvalidArgument }

// PermissionDeniedError — bản TS dùng status.PERMISSION_DENIED ở Accept/Reject,
// GetMessage (dm/group không thuộc về user), Update/DeleteComment.
type PermissionDeniedError struct{ Msg string }

func (e *PermissionDeniedError) Error() string { return e.Msg }

func (e *PermissionDeniedError) Is(target error) bool { return target == ErrPermissionDenied }

var ErrPermissionDenied = errors.New("permission denied")

// FailedPreconditionError — bản TS dùng status.FAILED_PRECONDITION khi reply
// comment đã xóa hoặc update comment đã xóa.
type FailedPreconditionError struct{ Msg string }

func (e *FailedPreconditionError) Error() string { return e.Msg }

func (e *FailedPreconditionError) Is(target error) bool { return target == ErrFailedPrecondition }

var ErrFailedPrecondition = errors.New("failed precondition")

// ResourceExhaustedError — bản TS dùng status.RESOURCE_EXHAUSTED khi nhóm
// đã đạt maxMember.
type ResourceExhaustedError struct{ Msg string }

func (e *ResourceExhaustedError) Error() string { return e.Msg }

func (e *ResourceExhaustedError) Is(target error) bool { return target == ErrResourceExhausted }

var ErrResourceExhausted = errors.New("resource exhausted")

// AuthClient là contract gọi auth service qua gRPC (GetRealnameAvatar).
// Bản TS: AuthService.handleGetRealnameAvatar, client lấy từ AUTH_URL.
// Tách interface để service không phụ thuộc trực tiếp vào generated client.
type AuthClient interface {
	GetRealnameAvatar(ctx context.Context, userIDs []int32) ([]RealnameAvatar, error)
}

// FriendStatus / GroupRole — giữ nguyên số trị proto.
const (
	GroupRoleAdmin  = int32(0)
	GroupRoleMember = int32(1)
)

// CommentNode là cây comment đã build (mirror getAllComment của TS).
type CommentNode struct {
	ID                   int32
	PostID               int32
	ParentID             int32
	UserID               int32
	Content              string
	CreatedAt            string // ISO-8601 (toISOString)
	LikeCount            int32
	IsLikedByCurrentUser bool
	IsDelete             bool
	Realname             string
	AvatarURL            string
	Children             []*CommentNode
}

// Service là contract của business logic layer.
// Handler depend vào interface này, không depend trực tiếp vào implementation.
type Service interface {
	// --- Bạn bè (social_network.service.ts) ---
	AddFriend(ctx context.Context, userID, friendID int32) (*Relation, error)
	GetSentFriend(ctx context.Context, userID int32) ([]Relation, []RealnameAvatar, error)
	GetIncomingFriend(ctx context.Context, userID int32) ([]Relation, []RealnameAvatar, error)
	AcceptFriend(ctx context.Context, relationID, userID int32) (*Relation, error)
	RejectFriend(ctx context.Context, relationID, userID int32) error
	GetAllFriend(ctx context.Context, userID int32) ([]Relation, []RealnameAvatar, error)
	Unfriend(ctx context.Context, userID, friendID int32) error
	BlockUser(ctx context.Context, userID, friendID int32) error
	CanChat(ctx context.Context, userID, friendID int32) error

	// --- Chat / Group (chat.service.ts) ---
	SaveMessage(ctx context.Context, roomID string, userID int32, content string) error
	GetMessage(ctx context.Context, userID int32, roomID string) ([]ChatMessage, []RealnameAvatar, error)
	CreateGroup(ctx context.Context, name, avatarURL, description string, ownerID, maxMember int32, memberIDs []int32) error
	AddUserToGroup(ctx context.Context, userID, groupID, role int32) error
	// AddUsersToGroup là helper nội bộ của CreateGroup (bản TS addUsersToGroup).
	AddUsersToGroup(ctx context.Context, userIDs []int32, groupID int32) error
	CheckGroupUser(ctx context.Context, userID, groupID int32) (bool, error)
	GetAllGroup(ctx context.Context, userID int32) ([]ChatGroup, error)

	// --- Comment (comment.service.ts) ---
	CreateComment(ctx context.Context, postID, parentID, userID int32, content string) (*Comment, RealnameAvatar, error)
	GetAllComment(ctx context.Context, postID, userID int32) ([]*CommentNode, error)
	GetComment(ctx context.Context, commentID int32) (*Comment, error)
	UpdateComment(ctx context.Context, commentID, userID int32, content string) error
	DeleteComment(ctx context.Context, commentID, userID int32) error
	LikeComment(ctx context.Context, commentID, userID int32) error
	UnlikeComment(ctx context.Context, commentID, userID int32) error

	// --- Notification (notification.service.ts) ---
	CreateNotification(ctx context.Context, userID int32, title, content string) error
	GetNotificationByUser(ctx context.Context, userID int32) ([]Notification, error)
}
