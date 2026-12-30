// Package postgres là implementation của socialnetwork.Repository dùng GORM
// với driver PostgreSQL (gorm.io/driver/postgres, pgx/v5 stdlib).
//
// Lưu ý nguồn DDL: pg dump 2026-09-17_0400.sql.gz KHÔNG chứa các bảng social
// (chỉ có accounts_sell, outbox_events, posts, saga_state, withdraw_money của
// admin_db). Do đó tên bảng/cột lấy từ entity TypeORM của bản TS, đối chiếu
// với MySQL dump 2026-09-17 (cùng tên bảng/cột, không quote camelCase ở PG —
// GORM sẽ lưu tên cột đúng nhờ tag column:; PG tự chuyển về lowercase, vì vậy
// các cột camelCase userId/friendId/... phải được quote khi AutoMigrate tạo
// bảng: dùng tag column:"userId" thì GORM sẽ quote khi cần — thực tế với
// Postgres driver, GORM quote mọi identifier nên tên được giữ nguyên).
// Không chạy AutoMigrate trong app.go: TS dùng synchronize:true nhưng bản Go
// giữ schema do DBA quản lý; repo chỉ truy vấn.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/DANG-PH/social-network-service-go/internal/socialnetwork"

	"gorm.io/gorm"
)

// DB models — chỉ sống trong package postgres. Domain model (socialnetwork.*)
// sạch, không biết gì về GORM. Tên bảng giữ nguyên bản TS (@Entity).
//
// id: serial primary key (PG tương đương autoIncrement). createdAt/joinedAt:
// timestamp(6) DEFAULT now() — GORM điền time.Now() khi Create.

// RelationModel — bảng social_network.
// Unique(userId, friendId); index (userId,status), (friendId,status).
type RelationModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	UserID    int32     `gorm:"column:user_id;not null"`
	FriendID  int32     `gorm:"column:friend_id;not null"`
	Status    string    `gorm:"column:status;not null;default:'PENDING'"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (RelationModel) TableName() string { return "friendships" }

// ChatMessageModel — bảng chat. Index (roomId, createdAt).
type ChatMessageModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	RoomID    string    `gorm:"column:room_id;not null"`
	UserID    int32     `gorm:"column:user_id;not null"`
	Content   string    `gorm:"column:content;type:text;not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (ChatMessageModel) TableName() string { return "chat_messages" }

// ChatGroupModel — bảng chat_groups.
// avatarUrl nullable, description default ”, maxMember default 500.
type ChatGroupModel struct {
	ID          int32     `gorm:"primaryKey;autoIncrement;column:id"`
	Name        string    `gorm:"column:name;not null"`
	AvatarURL   *string   `gorm:"column:avatar_url"`
	Description string    `gorm:"column:description;default:''"`
	OwnerID     int32     `gorm:"column:owner_id;not null"`
	MaxMember   int32     `gorm:"column:max_member;not null;default:500"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (ChatGroupModel) TableName() string { return "chat_groups" }

// GroupMemberModel — bảng chat_group_members.
// Unique(groupId, userId); index (userId); FK groupId -> chat_groups.id ON DELETE CASCADE.
type GroupMemberModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	GroupID   int32     `gorm:"column:chat_group_id;not null"`
	UserID    int32     `gorm:"column:user_id;not null;index"`
	Role      string    `gorm:"column:role;not null;default:'MEMBER'"`
	JoinedAt  time.Time `gorm:"column:joined_at;autoCreateTime;not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (GroupMemberModel) TableName() string { return "chat_group_members" }

// CommentModel — bảng comments. Index (postId).
type CommentModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	PostID    int32     `gorm:"column:post_id;not null;index"`
	ParentID  int32     `gorm:"column:parent_id;not null"`
	UserID    int32     `gorm:"column:user_id;not null"`
	LikeCount int32     `gorm:"column:like_count;not null;default:0"`
	IsDelete  bool      `gorm:"column:is_deleted;not null;default:false"`
	Content   string    `gorm:"column:content;not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (CommentModel) TableName() string { return "comments" }

// CommentLikeModel — bảng comment_likes. Unique(commentId, userId).
type CommentLikeModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	CommentID int32     `gorm:"column:comment_id;not null"`
	UserID    int32     `gorm:"column:user_id;not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (CommentLikeModel) TableName() string { return "comment_likes" }

// NotificationModel — bảng notification. Index (userId).
type NotificationModel struct {
	ID        int32     `gorm:"primaryKey;autoIncrement;column:id"`
	UserID    int32     `gorm:"column:user_id;not null;index"`
	Title     string    `gorm:"column:title;not null"`
	Content   string    `gorm:"column:content;type:text;not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

func (NotificationModel) TableName() string { return "notifications" }

// Repository implement socialnetwork.Repository.
type Repository struct {
	db *gorm.DB
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&RelationModel{}, &ChatMessageModel{}, &ChatGroupModel{}, &GroupMemberModel{}, &CommentModel{}, &CommentLikeModel{}, &NotificationModel{})
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) findRelationByPair(ctx context.Context, userID, friendID int32) (*RelationModel, error) {
	var m RelationModel
	err := r.db.WithContext(ctx).
		Where("(user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)", userID, friendID, friendID, userID).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) FindRelationByPair(ctx context.Context, userID, friendID int32) (*socialnetwork.Relation, error) {
	m, err := r.findRelationByPair(ctx, userID, friendID)
	if err != nil || m == nil {
		return nil, err
	}
	return toRelation(m), nil
}

func (r *Repository) FindRelationByIDAndStatus(ctx context.Context, id, status int32) (*socialnetwork.Relation, error) {
	var m RelationModel
	err := r.db.WithContext(ctx).Where("id = ? AND status = ?", id, statusDB(status)).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toRelation(&m), nil
}

func (r *Repository) FindAcceptedByPair(ctx context.Context, userID, friendID int32) (*socialnetwork.Relation, error) {
	var m RelationModel
	err := r.db.WithContext(ctx).
		Where("status = ? AND ((user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?))",
			statusDB(socialnetwork.FriendStatusAccepted), userID, friendID, friendID, userID).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toRelation(&m), nil
}

func (r *Repository) ListSent(ctx context.Context, userID int32) ([]socialnetwork.Relation, error) {
	var rows []RelationModel
	if err := r.db.WithContext(ctx).Where("user_id = ? AND status = ?", userID, statusDB(socialnetwork.FriendStatusPending)).Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return toRelations(rows), nil
}

func (r *Repository) ListIncoming(ctx context.Context, userID int32) ([]socialnetwork.Relation, error) {
	var rows []RelationModel
	if err := r.db.WithContext(ctx).Where("friend_id = ? AND status = ?", userID, statusDB(socialnetwork.FriendStatusPending)).Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return toRelations(rows), nil
}

func (r *Repository) ListAccepted(ctx context.Context, userID int32) ([]socialnetwork.Relation, error) {
	var rows []RelationModel
	if err := r.db.WithContext(ctx).
		Where("status = ? AND (user_id = ? OR friend_id = ?)", statusDB(socialnetwork.FriendStatusAccepted), userID, userID).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return toRelations(rows), nil
}

// SaveRelation: ID==0 -> INSERT (driver Postgres tự RETURNING id), ngược lại UPDATE.
// createdAt chỉ được set khi insert.
func (r *Repository) SaveRelation(ctx context.Context, rel *socialnetwork.Relation) error {
	m := fromRelation(rel)
	if m.ID == 0 {
		if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
			return err
		}
		rel.ID = m.ID
		rel.CreatedAt = m.CreatedAt
		return nil
	}
	if err := r.db.WithContext(ctx).Model(&RelationModel{}).Where("id = ?", m.ID).
		Updates(map[string]any{"user_id": m.UserID, "friend_id": m.FriendID, "status": m.Status}).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repository) DeleteRelation(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Delete(&RelationModel{}, "id = ?", id).Error
}

func (r *Repository) SaveMessage(ctx context.Context, m *socialnetwork.ChatMessage) error {
	row := ChatMessageModel{RoomID: m.RoomID, UserID: m.UserID, Content: m.Content, CreatedAt: m.CreatedAt}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return err
	}
	m.ID = row.ID
	m.CreatedAt = row.CreatedAt
	return nil
}

func (r *Repository) ListMessagesByRoom(ctx context.Context, roomID string) ([]socialnetwork.ChatMessage, error) {
	var rows []ChatMessageModel
	if err := r.db.WithContext(ctx).Where("room_id = ?", roomID).Order("created_at ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]socialnetwork.ChatMessage, 0, len(rows))
	for _, row := range rows {
		out = append(out, socialnetwork.ChatMessage{ID: row.ID, RoomID: row.RoomID, UserID: row.UserID, Content: row.Content, CreatedAt: row.CreatedAt})
	}
	return out, nil
}

func (r *Repository) SaveGroup(ctx context.Context, g *socialnetwork.ChatGroup) error {
	var avatar *string
	if g.AvatarURL != "" {
		avatar = &g.AvatarURL
	}
	row := ChatGroupModel{
		Name: g.Name, AvatarURL: avatar, Description: g.Description,
		OwnerID: g.OwnerID, MaxMember: g.MaxMember, CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return err
	}
	g.ID = row.ID
	return nil
}

func (r *Repository) FindGroupByID(ctx context.Context, id int32) (*socialnetwork.ChatGroup, error) {
	var m ChatGroupModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toChatGroup(&m), nil
}

func (r *Repository) CountGroupMembers(ctx context.Context, groupID int32) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&GroupMemberModel{}).Where("chat_group_id = ?", groupID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *Repository) FindGroupMember(ctx context.Context, groupID, userID int32) (*socialnetwork.GroupMember, error) {
	var m GroupMemberModel
	err := r.db.WithContext(ctx).Where("chat_group_id = ? AND user_id = ?", groupID, userID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toGroupMember(&m), nil
}

func (r *Repository) ListGroupMembersByUserIDs(ctx context.Context, groupID int32, userIDs []int32) ([]socialnetwork.GroupMember, error) {
	if len(userIDs) == 0 {
		return []socialnetwork.GroupMember{}, nil
	}
	var rows []GroupMemberModel
	if err := r.db.WithContext(ctx).Where("chat_group_id = ? AND user_id IN ?", groupID, userIDs).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]socialnetwork.GroupMember, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toGroupMember(&row))
	}
	return out, nil
}

func (r *Repository) SaveGroupMembers(ctx context.Context, members []socialnetwork.GroupMember) error {
	if len(members) == 0 {
		return nil
	}
	rows := make([]GroupMemberModel, 0, len(members))
	for _, m := range members {
		rows = append(rows, GroupMemberModel{GroupID: m.GroupID, UserID: m.UserID, Role: roleDB(m.Role), JoinedAt: m.JoinedAt})
	}
	return r.db.WithContext(ctx).Create(&rows).Error
}

func (r *Repository) ListMembershipsByUser(ctx context.Context, userID int32) ([]socialnetwork.GroupMember, error) {
	var rows []GroupMemberModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]socialnetwork.GroupMember, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toGroupMember(&row))
	}
	return out, nil
}

func (r *Repository) ListGroupsByIDs(ctx context.Context, groupIDs []int32) ([]socialnetwork.ChatGroup, error) {
	if len(groupIDs) == 0 {
		return []socialnetwork.ChatGroup{}, nil
	}
	var rows []ChatGroupModel
	if err := r.db.WithContext(ctx).Where("id IN ?", groupIDs).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]socialnetwork.ChatGroup, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toChatGroup(&row))
	}
	return out, nil
}

func (r *Repository) FindCommentByID(ctx context.Context, id int32) (*socialnetwork.Comment, error) {
	var m CommentModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toComment(&m), nil
}

func (r *Repository) SaveComment(ctx context.Context, c *socialnetwork.Comment) error {
	if c.ID == 0 {
		row := CommentModel{
			PostID: c.PostID, ParentID: c.ParentID, UserID: c.UserID,
			LikeCount: c.LikeCount, IsDelete: c.IsDelete, Content: c.Content, CreatedAt: c.CreatedAt,
		}
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
		c.ID = row.ID
		c.CreatedAt = row.CreatedAt
		return nil
	}
	// Cập nhật nội dung / soft-delete. Không ghi đè likeCount qua SaveComment
	// để không phá counter được AdjustLikeCount duy trì.
	if err := r.db.WithContext(ctx).Model(&CommentModel{}).Where("id = ?", c.ID).
		Updates(map[string]any{"content": c.Content, "is_deleted": c.IsDelete}).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repository) ListCommentsByPost(ctx context.Context, postID int32) ([]socialnetwork.Comment, error) {
	var rows []CommentModel
	if err := r.db.WithContext(ctx).Where("post_id = ?", postID).Order("created_at ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]socialnetwork.Comment, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toComment(&row))
	}
	return out, nil
}

func (r *Repository) FindLikedCommentIDs(ctx context.Context, userID int32, commentIDs []int32) ([]int32, error) {
	if len(commentIDs) == 0 {
		return []int32{}, nil
	}
	var rows []CommentLikeModel
	if err := r.db.WithContext(ctx).Where("user_id = ? AND comment_id IN ?", userID, commentIDs).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]int32, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.CommentID)
	}
	return out, nil
}

func (r *Repository) SaveCommentLike(ctx context.Context, l *socialnetwork.CommentLike) error {
	row := CommentLikeModel{CommentID: l.CommentID, UserID: l.UserID, CreatedAt: l.CreatedAt}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return err
	}
	l.ID = row.ID
	return nil
}

func (r *Repository) DeleteCommentLike(ctx context.Context, commentID, userID int32) error {
	return r.db.WithContext(ctx).Delete(&CommentLikeModel{}, "comment_id = ? AND user_id = ?", commentID, userID).Error
}

// AdjustLikeCount: UPDATE comments SET likeCount = likeCount + delta.
// Không dùng GORM increment để delta âm dùng đúng (PG chấp nhận UpdateColumn).
func (r *Repository) AdjustLikeCount(ctx context.Context, commentID, delta int32) error {
	return r.db.WithContext(ctx).Model(&CommentModel{}).Where("id = ?", commentID).
		UpdateColumn("like_count", gorm.Expr("like_count + ?", delta)).Error
}

func (r *Repository) SaveNotification(ctx context.Context, n *socialnetwork.Notification) error {
	row := NotificationModel{UserID: n.UserID, Title: n.Title, Content: n.Content, CreatedAt: n.CreatedAt}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return err
	}
	n.ID = row.ID
	n.CreatedAt = row.CreatedAt
	return nil
}

func (r *Repository) ListNotificationsByUser(ctx context.Context, userID int32) ([]socialnetwork.Notification, error) {
	var rows []NotificationModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]socialnetwork.Notification, 0, len(rows))
	for _, row := range rows {
		out = append(out, socialnetwork.Notification{ID: row.ID, UserID: row.UserID, Title: row.Title, Content: row.Content, CreatedAt: row.CreatedAt})
	}
	return out, nil
}

// --- mappers ---

// statusDB/statusDomain map giữa DB string (PENDING/ACCEPTED/BLOCKED) và
// domain int32 (0/1/2 khớp proto enum FriendStatus).
func statusDB(v int32) string {
	switch v {
	case socialnetwork.FriendStatusAccepted:
		return "ACCEPTED"
	case socialnetwork.FriendStatusBlocked:
		return "BLOCKED"
	default:
		return "PENDING"
	}
}

func statusDomain(s string) int32 {
	switch s {
	case "ACCEPTED":
		return socialnetwork.FriendStatusAccepted
	case "BLOCKED":
		return socialnetwork.FriendStatusBlocked
	default:
		return socialnetwork.FriendStatusPending
	}
}

func roleDB(v int32) string {
	if v == socialnetwork.GroupRoleAdmin {
		return "ADMIN"
	}
	return "MEMBER"
}

func roleDomain(s string) int32 {
	if s == "ADMIN" {
		return socialnetwork.GroupRoleAdmin
	}
	return socialnetwork.GroupRoleMember
}

func toRelation(m *RelationModel) *socialnetwork.Relation {
	return &socialnetwork.Relation{ID: m.ID, UserID: m.UserID, FriendID: m.FriendID, Status: statusDomain(m.Status), CreatedAt: m.CreatedAt}
}

func fromRelation(rel *socialnetwork.Relation) RelationModel {
	return RelationModel{ID: rel.ID, UserID: rel.UserID, FriendID: rel.FriendID, Status: statusDB(rel.Status), CreatedAt: rel.CreatedAt}
}

func toRelations(rows []RelationModel) []socialnetwork.Relation {
	out := make([]socialnetwork.Relation, 0, len(rows))
	for i := range rows {
		out = append(out, *toRelation(&rows[i]))
	}
	return out
}

func toChatGroup(m *ChatGroupModel) *socialnetwork.ChatGroup {
	avatar := ""
	if m.AvatarURL != nil {
		avatar = *m.AvatarURL
	}
	return &socialnetwork.ChatGroup{
		ID: m.ID, Name: m.Name, AvatarURL: avatar, Description: m.Description,
		OwnerID: m.OwnerID, MaxMember: m.MaxMember, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

func toGroupMember(m *GroupMemberModel) *socialnetwork.GroupMember {
	return &socialnetwork.GroupMember{ID: m.ID, GroupID: m.GroupID, UserID: m.UserID, Role: roleDomain(m.Role), JoinedAt: m.JoinedAt}
}

func toComment(m *CommentModel) *socialnetwork.Comment {
	return &socialnetwork.Comment{
		ID: m.ID, PostID: m.PostID, ParentID: m.ParentID, UserID: m.UserID,
		LikeCount: m.LikeCount, IsDelete: m.IsDelete, Content: m.Content, CreatedAt: m.CreatedAt,
	}
}
