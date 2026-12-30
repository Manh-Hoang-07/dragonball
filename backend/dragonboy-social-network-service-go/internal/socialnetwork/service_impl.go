package socialnetwork

import (
	"context"
	"strconv"
	"strings"
	"time"
)

// service lÃ  implementation cá»§a Service interface.
// Chá»¯ thÆ°á»ng (unexported) â€” bÃªn ngoÃ i chá»‰ tháº¥y interface qua NewService.
type service struct {
	repo Repository
	auth AuthClient // nil náº¿u AUTH_URL chÆ°a cáº¥u hÃ¬nh: tráº£ avatar rá»—ng nhÆ° khi auth khÃ´ng tráº£ vá».
}

// NewService tráº£ vá» interface, khÃ´ng tráº£ vá» *service.
func NewService(repo Repository, auth AuthClient) Service {
	return &service{repo: repo, auth: auth}
}

// fetchAvatars gá»i auth.GetRealnameAvatar nhÆ° báº£n TS
// (handleGetRealnameAvatar). Khi auth client nil (chÆ°a cáº¥u hÃ¬nh AUTH_URL)
// hoáº·c danh sÃ¡ch rá»—ng, tráº£ vá» danh sÃ¡ch rá»—ng thay vÃ¬ lá»—i.
func (s *service) fetchAvatars(ctx context.Context, userIDs []int32) ([]RealnameAvatar, error) {
	if s.auth == nil || len(userIDs) == 0 {
		return []RealnameAvatar{}, nil
	}
	avatars, err := s.auth.GetRealnameAvatar(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	return avatars, nil
}

func avatarMapOf(avatars []RealnameAvatar) map[int32]RealnameAvatar {
	m := make(map[int32]RealnameAvatar, len(avatars))
	for _, a := range avatars {
		m[a.UserID] = a
	}
	return m
}

// otherID tráº£ vá» phÃ­a cÃ²n láº¡i cá»§a quan há»‡ so vá»›i userID.
func otherID(r Relation, userID int32) int32 {
	if r.UserID == userID {
		return r.FriendID
	}
	return r.UserID
}

/* ================= Báº N BÃˆ (social_network.service.ts) ================= */

// existsByPair mirror existsById: cÃ³ record nÃ o theo báº¥t ká»³ hÆ°á»›ng nÃ o.
func (s *service) existsByPair(ctx context.Context, userID, friendID int32) (bool, error) {
	r, err := s.repo.FindRelationByPair(ctx, userID, friendID)
	if err != nil {
		return false, err
	}
	return r != nil, nil
}

func (s *service) AddFriend(ctx context.Context, userID, friendID int32) (*Relation, error) {
	if userID == friendID {
		return nil, &InvalidArgumentError{Msg: "KhÃ´ng thá»ƒ gá»­i káº¿t báº¡n cho báº£n thÃ¢n"}
	}
	existed, err := s.existsByPair(ctx, userID, friendID)
	if err != nil {
		return nil, err
	}
	if existed {
		return nil, &AlreadyExistsError{Msg: "ÄÃ£ tá»“n táº¡i quan há»‡ hoáº·c Ä‘Ã£ gá»­i lá»i má»i káº¿t báº¡n"}
	}
	relation := Relation{
		UserID:    userID,
		FriendID:  friendID,
		Status:    FriendStatusPending,
		CreatedAt: time.Now(),
	}
	if err := s.repo.SaveRelation(ctx, &relation); err != nil {
		return nil, err
	}
	return &relation, nil
}

func (s *service) GetSentFriend(ctx context.Context, userID int32) ([]Relation, []RealnameAvatar, error) {
	rows, err := s.repo.ListSent(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]int32, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.FriendID)
	}
	avatars, err := s.fetchAvatars(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	return rows, avatars, nil
}

func (s *service) GetIncomingFriend(ctx context.Context, userID int32) ([]Relation, []RealnameAvatar, error) {
	rows, err := s.repo.ListIncoming(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]int32, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.UserID)
	}
	avatars, err := s.fetchAvatars(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	return rows, avatars, nil
}

func (s *service) AcceptFriend(ctx context.Context, relationID, userID int32) (*Relation, error) {
	relation, err := s.repo.FindRelationByIDAndStatus(ctx, relationID, FriendStatusPending)
	if err != nil {
		return nil, err
	}
	if relation == nil {
		return nil, &NotFoundError{Msg: "KhÃ´ng tháº¥y thÃ´ng tin cá»§a quan há»‡ nÃ y"}
	}
	if relation.FriendID != userID {
		return nil, &PermissionDeniedError{Msg: "Báº¡n khÃ´ng cÃ³ quyá»n cháº¥p nháº­n yÃªu cáº§u káº¿t báº¡n"}
	}
	relation.Status = FriendStatusAccepted
	if err := s.repo.SaveRelation(ctx, relation); err != nil {
		return nil, err
	}
	return relation, nil
}

func (s *service) RejectFriend(ctx context.Context, relationID, userID int32) error {
	relation, err := s.repo.FindRelationByIDAndStatus(ctx, relationID, FriendStatusPending)
	if err != nil {
		return err
	}
	if relation == nil {
		return &NotFoundError{Msg: "Pending request not found"}
	}
	if relation.FriendID != userID && relation.UserID != userID {
		return &PermissionDeniedError{Msg: "Báº¡n khÃ´ng cÃ³ quyá»n há»§y yÃªu cáº§u káº¿t báº¡n"}
	}
	return s.repo.DeleteRelation(ctx, relation.ID)
}

func (s *service) GetAllFriend(ctx context.Context, userID int32) ([]Relation, []RealnameAvatar, error) {
	relations, err := s.repo.ListAccepted(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]int32, 0, len(relations))
	for _, r := range relations {
		ids = append(ids, otherID(r, userID))
	}
	avatars, err := s.fetchAvatars(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	return relations, avatars, nil
}

func (s *service) Unfriend(ctx context.Context, userID, friendID int32) error {
	relation, err := s.repo.FindAcceptedByPair(ctx, userID, friendID)
	if err != nil {
		return err
	}
	if relation == nil {
		return &NotFoundError{Msg: "KhÃ´ng tÃ¬m tháº¥y quan há»‡ báº¡n bÃ¨"}
	}
	return s.repo.DeleteRelation(ctx, relation.ID)
}

func (s *service) BlockUser(ctx context.Context, userID, friendID int32) error {
	if userID == friendID {
		return &InvalidArgumentError{Msg: "KhÃ´ng thá»ƒ block báº£n thÃ¢n"}
	}
	relation, err := s.repo.FindRelationByPair(ctx, userID, friendID)
	if err != nil {
		return err
	}
	if relation == nil {
		relation = &Relation{UserID: userID, FriendID: friendID, Status: FriendStatusBlocked, CreatedAt: time.Now()}
	} else {
		relation.Status = FriendStatusBlocked
		relation.UserID = userID // Ä‘áº£m báº£o hÆ°á»›ng block
		relation.FriendID = friendID
	}
	return s.repo.SaveRelation(ctx, relation)
}

func (s *service) CanChat(ctx context.Context, userID, friendID int32) error {
	if userID == friendID {
		return &InvalidArgumentError{Msg: "KhÃ´ng thá»ƒ chat vá»›i báº£n thÃ¢n"}
	}
	// Báº£n TS chá»‰ query status=1 rá»“i check status===2 (khÃ´ng bao giá» Ä‘Ãºng,
	// vÃ¬ query Ä‘Ã£ lá»c) â€” giá»¯ nguyÃªn: chá»‰ quan há»‡ ACCEPTED má»›i chat Ä‘Æ°á»£c.
	relation, err := s.repo.FindAcceptedByPair(ctx, userID, friendID)
	if err != nil {
		return err
	}
	if relation == nil {
		return &NotFoundError{Msg: "KhÃ´ng tÃ¬m tháº¥y quan há»‡ báº¡n bÃ¨"}
	}
	return nil
}

/* ================= CHAT / GROUP (chat.service.ts) ================= */

func (s *service) SaveMessage(ctx context.Context, roomID string, userID int32, content string) error {
	if roomID == "" || userID == 0 || content == "" {
		return &InvalidArgumentError{Msg: "Thiáº¿u thÃ´ng tin message"}
	}
	return s.repo.SaveMessage(ctx, &ChatMessage{
		RoomID:    roomID,
		UserID:    userID,
		Content:   content,
		CreatedAt: time.Now(),
	})
}

func (s *service) GetMessage(ctx context.Context, userID int32, roomID string) ([]ChatMessage, []RealnameAvatar, error) {
	if userID == 0 || roomID == "" {
		return nil, nil, &InvalidArgumentError{Msg: "Thiáº¿u userId hoáº·c roomId"}
	}
	messages, err := s.repo.ListMessagesByRoom(ctx, roomID)
	if err != nil {
		return nil, nil, err
	}
	var filtered []ChatMessage
	if strings.HasPrefix(roomID, "dm") {
		parts := strings.Split(roomID, ":")
		var a, b int32
		if len(parts) >= 3 {
			av, _ := strconv.ParseInt(parts[1], 10, 32)
			bv, _ := strconv.ParseInt(parts[2], 10, 32)
			a, b = int32(av), int32(bv)
		}
		if userID != a && userID != b {
			return nil, nil, &PermissionDeniedError{Msg: "Báº¡n cÃ³ Ã½ Ä‘á»‹nh nghe lÃ©n tin nháº¯n, vui lÃ²ng dá»«ng láº¡i!"}
		}
		filtered = messages
	} else if strings.HasPrefix(roomID, "group") {
		parts := strings.Split(roomID, ":")
		var groupID int32
		if len(parts) >= 2 {
			gv, _ := strconv.ParseInt(parts[1], 10, 32)
			groupID = int32(gv)
		}
		ok, err := s.CheckGroupUser(ctx, userID, groupID)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			return nil, nil, &PermissionDeniedError{Msg: "Báº¡n cÃ³ Ã½ Ä‘á»‹nh nghe lÃ©n tin nháº¯n, vui lÃ²ng dá»«ng láº¡i!"}
		}
		filtered = messages
	} else {
		filtered = []ChatMessage{} // báº£n TS: roomId láº¡ -> filtered = []
	}
	ids := make([]int32, 0, len(filtered))
	for _, m := range filtered {
		ids = append(ids, m.UserID)
	}
	avatars, err := s.fetchAvatars(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	return filtered, avatars, nil
}

func (s *service) CreateGroup(ctx context.Context, name, avatarURL, description string, ownerID, maxMember int32, memberIDs []int32) error {
	if name == "" || avatarURL == "" || ownerID == 0 || maxMember == 0 {
		return &InvalidArgumentError{Msg: "Thiáº¿u thÃ´ng tin group"}
	}
	group := ChatGroup{
		Name:        name,
		AvatarURL:   avatarURL,
		Description: description,
		OwnerID:     ownerID,
		MaxMember:   maxMember,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.repo.SaveGroup(ctx, &group); err != nil {
		return err
	}
	// Báº£n TS gá»i addUserToGroup(owner, role: 0) nhÆ°ng hÃ m Ä‘Ã³ bá» qua role
	// vÃ  luÃ´n lÆ°u role=1 â€” giá»¯ nguyÃªn hÃ nh vi Ä‘Ã³.
	if err := s.AddUserToGroup(ctx, ownerID, group.ID, GroupRoleAdmin); err != nil {
		return err
	}
	return s.AddUsersToGroup(ctx, memberIDs, group.ID)
}

func (s *service) AddUserToGroup(ctx context.Context, userID, groupID, role int32) error {
	_ = role // báº£n TS: táº¡m thá»i khÃ´ng dÃ¹ng role gá»­i vÃ o
	if userID == 0 || groupID == 0 {
		return &InvalidArgumentError{Msg: "Thiáº¿u userId hoáº·c groupId"}
	}
	group, err := s.repo.FindGroupByID(ctx, groupID)
	if err != nil {
		return err
	}
	if group == nil {
		return &NotFoundError{Msg: "Group khÃ´ng tá»“n táº¡i"}
	}
	count, err := s.repo.CountGroupMembers(ctx, groupID)
	if err != nil {
		return err
	}
	if count >= int64(group.MaxMember) {
		return &ResourceExhaustedError{Msg: "NhÃ³m Ä‘Ã£ Ä‘áº¡t sá»‘ lÆ°á»£ng thÃ nh viÃªn tá»‘i Ä‘a"}
	}
	existed, err := s.repo.FindGroupMember(ctx, groupID, userID)
	if err != nil {
		return err
	}
	if existed != nil {
		return &AlreadyExistsError{Msg: "User Ä‘Ã£ á»Ÿ trong nhÃ³m"}
	}
	return s.repo.SaveGroupMembers(ctx, []GroupMember{{
		GroupID:  groupID,
		UserID:   userID,
		Role:     GroupRoleMember, // máº·c Ä‘á»‹nh member
		JoinedAt: time.Now(),
	}})
}

func (s *service) AddUsersToGroup(ctx context.Context, userIDs []int32, groupID int32) error {
	if len(userIDs) == 0 || groupID == 0 {
		return &InvalidArgumentError{Msg: "Thiáº¿u hoáº·c sai Ä‘á»‹nh dáº¡ng userId / groupId"}
	}
	group, err := s.repo.FindGroupByID(ctx, groupID)
	if err != nil {
		return err
	}
	if group == nil {
		return &NotFoundError{Msg: "Group khÃ´ng tá»“n táº¡i"}
	}
	current, err := s.repo.CountGroupMembers(ctx, groupID)
	if err != nil {
		return err
	}
	if current+int64(len(userIDs)) > int64(group.MaxMember) {
		return &ResourceExhaustedError{Msg: "NhÃ³m Ä‘Ã£ Ä‘áº¡t sá»‘ lÆ°á»£ng thÃ nh viÃªn tá»‘i Ä‘a"}
	}
	existed, err := s.repo.ListGroupMembersByUserIDs(ctx, groupID, userIDs)
	if err != nil {
		return err
	}
	existedSet := make(map[int32]bool, len(existed))
	for _, m := range existed {
		existedSet[m.UserID] = true
	}
	var newIDs []int32
	for _, id := range userIDs {
		if !existedSet[id] {
			newIDs = append(newIDs, id)
		}
	}
	if len(newIDs) == 0 {
		return &AlreadyExistsError{Msg: "Táº¥t cáº£ user Ä‘Ã£ á»Ÿ trong nhÃ³m"}
	}
	if current+int64(len(newIDs)) > int64(group.MaxMember) {
		return &ResourceExhaustedError{Msg: "VÆ°á»£t quÃ¡ sá»‘ lÆ°á»£ng thÃ nh viÃªn cho phÃ©p"}
	}
	members := make([]GroupMember, 0, len(newIDs))
	for _, id := range newIDs {
		members = append(members, GroupMember{GroupID: groupID, UserID: id, Role: GroupRoleMember, JoinedAt: time.Now()})
	}
	return s.repo.SaveGroupMembers(ctx, members)
}

func (s *service) CheckGroupUser(ctx context.Context, userID, groupID int32) (bool, error) {
	if userID == 0 || groupID == 0 {
		return false, &InvalidArgumentError{Msg: "Thiáº¿u userId hoáº·c groupId"}
	}
	m, err := s.repo.FindGroupMember(ctx, groupID, userID)
	if err != nil {
		return false, err
	}
	return m != nil, nil
}

func (s *service) GetAllGroup(ctx context.Context, userID int32) ([]ChatGroup, error) {
	memberships, err := s.repo.ListMembershipsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(memberships) == 0 {
		return []ChatGroup{}, nil
	}
	ids := make([]int32, 0, len(memberships))
	for _, m := range memberships {
		ids = append(ids, m.GroupID)
	}
	return s.repo.ListGroupsByIDs(ctx, ids)
}

/* ================= COMMENT (comment.service.ts) ================= */

func (s *service) CreateComment(ctx context.Context, postID, parentID, userID int32, content string) (*Comment, RealnameAvatar, error) {
	if postID == 0 || userID == 0 || content == "" {
		return nil, RealnameAvatar{}, &InvalidArgumentError{Msg: "Missing data"}
	}
	if parentID != 0 {
		parent, err := s.repo.FindCommentByID(ctx, parentID)
		if err != nil {
			return nil, RealnameAvatar{}, err
		}
		if parent == nil {
			return nil, RealnameAvatar{}, &NotFoundError{Msg: "Parent comment not found"}
		}
		if parent.PostID != postID {
			return nil, RealnameAvatar{}, &InvalidArgumentError{Msg: "Parent comment does not belong to this post"}
		}
		if parent.IsDelete {
			return nil, RealnameAvatar{}, &FailedPreconditionError{Msg: "Cannot reply to deleted comment"}
		}
	}
	comment := &Comment{
		PostID:    postID,
		ParentID:  parentID, // parentId || 0
		UserID:    userID,
		Content:   content,
		CreatedAt: time.Now(),
	}
	if err := s.repo.SaveComment(ctx, comment); err != nil {
		return nil, RealnameAvatar{}, err
	}
	avatars, err := s.fetchAvatars(ctx, []int32{userID})
	if err != nil {
		return nil, RealnameAvatar{}, err
	}
	var info RealnameAvatar
	if len(avatars) > 0 {
		info = avatars[0]
	}
	return comment, info, nil
}

func (s *service) GetAllComment(ctx context.Context, postID, userID int32) ([]*CommentNode, error) {
	if postID == 0 || userID == 0 {
		return nil, &InvalidArgumentError{Msg: "Missing postId or userId"}
	}
	comments, err := s.repo.ListCommentsByPost(ctx, postID)
	if err != nil {
		return nil, err
	}
	if len(comments) == 0 {
		return []*CommentNode{}, nil
	}
	commentIDs := make([]int32, 0, len(comments))
	seenUser := make(map[int32]bool)
	var userIDs []int32
	for _, c := range comments {
		commentIDs = append(commentIDs, c.ID)
		if !seenUser[c.UserID] {
			seenUser[c.UserID] = true
			userIDs = append(userIDs, c.UserID)
		}
	}
	likedIDs, err := s.repo.FindLikedCommentIDs(ctx, userID, commentIDs)
	if err != nil {
		return nil, err
	}
	likedSet := make(map[int32]bool, len(likedIDs))
	for _, id := range likedIDs {
		likedSet[id] = true
	}
	avatars, err := s.fetchAvatars(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	avatarByUser := avatarMapOf(avatars)
	nodes := make(map[int32]*CommentNode, len(comments))
	for i := range comments {
		c := comments[i]
		content := c.Content
		if c.IsDelete {
			content = "Comment nÃ y Ä‘Ã£ bá»‹ xÃ³a"
		}
		av := avatarByUser[c.UserID]
		nodes[c.ID] = &CommentNode{
			ID:                   c.ID,
			PostID:               c.PostID,
			ParentID:             c.ParentID,
			UserID:               c.UserID,
			Content:              content,
			CreatedAt:            formatISOTime(c.CreatedAt),
			LikeCount:            c.LikeCount,
			IsLikedByCurrentUser: likedSet[c.ID],
			IsDelete:             c.IsDelete,
			Realname:             av.Realname,
			AvatarURL:            av.AvatarURL,
			Children:             []*CommentNode{},
		}
	}
	roots := []*CommentNode{}
	for _, c := range comments {
		node := nodes[c.ID]
		if node.ParentID == 0 {
			roots = append(roots, node)
		} else if parent, ok := nodes[node.ParentID]; ok {
			parent.Children = append(parent.Children, node)
		}
		// parentId trá» tá»›i comment khÃ´ng cÃ³ trong post -> bá» qua, giá»‘ng TS.
	}
	return roots, nil
}

func (s *service) GetComment(ctx context.Context, commentID int32) (*Comment, error) {
	c, err := s.repo.FindCommentByID(ctx, commentID)
	if err != nil {
		return nil, err
	}
	if c == nil {
		// Báº£n TS dÃ¹ng INVALID_ARGUMENT (khÃ´ng pháº£i NOT_FOUND) á»Ÿ Ä‘Ã¢y.
		return nil, &InvalidArgumentError{Msg: "Comment not found"}
	}
	return c, nil
}

func (s *service) UpdateComment(ctx context.Context, commentID, userID int32, content string) error {
	comment, err := s.repo.FindCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	if comment == nil {
		return &NotFoundError{Msg: "Comment not found"}
	}
	if comment.UserID != userID {
		return &PermissionDeniedError{Msg: "Not allowed"}
	}
	if comment.IsDelete {
		return &FailedPreconditionError{Msg: "Comment deleted"}
	}
	comment.Content = content
	return s.repo.SaveComment(ctx, comment)
}

func (s *service) DeleteComment(ctx context.Context, commentID, userID int32) error {
	comment, err := s.repo.FindCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	if comment == nil {
		return &NotFoundError{Msg: "Comment not found"}
	}
	if comment.UserID != userID {
		return &PermissionDeniedError{Msg: "Not allowed"}
	}
	comment.IsDelete = true
	return s.repo.SaveComment(ctx, comment)
}

func (s *service) LikeComment(ctx context.Context, commentID, userID int32) error {
	comment, err := s.repo.FindCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	if comment == nil {
		return &NotFoundError{Msg: "Comment not found"}
	}
	// Báº£n TS bá»c cáº£ save like + increment trong try/catch vÃ  nuá»‘t má»i lá»—i
	// (vd Ä‘Ã£ like rá»“i -> unique constraint). Giá»¯ nguyÃªn: lá»—i save thÃ¬ khÃ´ng
	// increment vÃ  váº«n tráº£ success.
	if err := s.repo.SaveCommentLike(ctx, &CommentLike{CommentID: commentID, UserID: userID, CreatedAt: time.Now()}); err != nil {
		return nil
	}
	_ = s.repo.AdjustLikeCount(ctx, commentID, 1)
	return nil
}

func (s *service) UnlikeComment(ctx context.Context, commentID, userID int32) error {
	// Báº£n TS khÃ´ng check gÃ¬: xÃ³a like (náº¿u cÃ³) rá»“i decrement luÃ´n,
	// ká»ƒ cáº£ khi likeCount xuá»‘ng Ã¢m.
	_ = s.repo.DeleteCommentLike(ctx, commentID, userID)
	_ = s.repo.AdjustLikeCount(ctx, commentID, -1)
	return nil
}

/* ================= NOTIFICATION (notification.service.ts) ================= */

func (s *service) CreateNotification(ctx context.Context, userID int32, title, content string) error {
	return s.repo.SaveNotification(ctx, &Notification{
		UserID:    userID,
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	})
}

func (s *service) GetNotificationByUser(ctx context.Context, userID int32) ([]Notification, error) {
	return s.repo.ListNotificationsByUser(ctx, userID)
}

// formatISOTime mirror Date.toISOString() cá»§a TS.
func formatISOTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z07:00")
}
