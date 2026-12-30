package gateway

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	authpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/auth"
	detupb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/detu"
	itempb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/item"
	paypb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/pay"
	userpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/user"
	"google.golang.org/protobuf/proto"
)

// PlayerManager handler — port player_manager.controller.ts.
// profile/:id: BFF aggregation user.GetProfile + auth.GetProfile
// (auth fail → username null, không block). user-items / de-tu / pay
// proxy sang item/detu/pay. send-email → auth.SendEmailToUser.
// temporary-ban dùng Redis trực tiếp: key temporary-ban:{id} (TTL phut*60),
// set banned-users-index. Cron (callApi/logDoanhThu/baoTriHangDaily +
// redlock) defer — PORTING.md.

func (h *Handler) pmOnly(r *http.Request) (*Claims, *HTTPError) {
	claims, he := h.requireAuth(r)
	if he != nil {
		return nil, he
	}
	if he := h.requireRoles(claims, "ADMIN", "PLAYER_MANAGER"); he != nil {
		return nil, he
	}
	return claims, nil
}

func (h *Handler) pmProfile(w http.ResponseWriter, r *http.Request) {
	if _, he := h.pmOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	id, err := pathInt(r, "id")
	if err != nil {
		writeError(w, r, err)
		return
	}
	var userData []byte
	if resp, err := h.grpcCall("UserService", func() (proto.Message, error) {
		return h.clients.User.GetProfile(r.Context(), &userpb.GetUserRequest{Id: id})
	}); err == nil {
		userData, _ = MarshalJSON(resp)
	} else {
		writeError(w, r, err)
		return
	}
	username := "null"
	if resp, err := h.grpcCall("AuthService", func() (proto.Message, error) {
		return h.clients.Auth.GetProfile(r.Context(), &authpb.GetProfileRequest{Id: id})
	}); err == nil {
		if ap, ok := resp.(*authpb.GetProfileReponse); ok && ap.GetUsername() != "" {
			username = `"` + ap.GetUsername() + `"`
		}
	}
	// Merge { ...userProfile, username } — userProfile là proto JSON.
	var merged map[string]any
	if err := json.Unmarshal(userData, &merged); err != nil {
		writeError(w, r, err)
		return
	}
	merged["username"] = json.RawMessage(username)
	out, _ := json.Marshal(merged)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_, _ = w.Write(out)
}

func (h *Handler) pmUserItems(w http.ResponseWriter, r *http.Request) {
	if _, he := h.pmOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.grpcCall("ItemService", func() (proto.Message, error) {
		return h.clients.Item.GetItemsByUser(r.Context(), &itempb.UserIdRequest{UserId: queryInt(r, "userId", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) pmDeTu(w http.ResponseWriter, r *http.Request) {
	if _, he := h.pmOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.grpcCall("DeTuService", func() (proto.Message, error) {
		return h.clients.DeTu.GetDeTuByUserId(r.Context(), &detupb.GetDeTuRequest{UserId: queryInt(r, "userId", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) pmPay(w http.ResponseWriter, r *http.Request) {
	if _, he := h.pmOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.grpcCall("PayService", func() (proto.Message, error) {
		return h.clients.Pay.GetPayByUserId(r.Context(), &paypb.GetPayByUserIdRequest{UserId: queryInt(r, "userId", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) pmSendEmail(w http.ResponseWriter, r *http.Request) {
	if _, he := h.pmOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req authpb.SendEmailToUserRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.grpcCall("AuthService", func() (proto.Message, error) {
		return h.clients.Auth.SendEmailToUser(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

type temporaryBanRequest struct {
	UserID  int32  `json:"userId"`
	Minutes int    `json:"phut"`
	Why     string `json:"why"`
}

func (h *Handler) pmTemporaryBan(w http.ResponseWriter, r *http.Request) {
	claims, he := h.pmOnly(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var body temporaryBanRequest
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, r, err)
		return
	}
	if body.UserID == claims.UserID {
		writeError(w, r, errf(400, "Không thể ban chính mình"))
		return
	}
	if body.Minutes < 5 || body.Minutes > 4320 {
		writeError(w, r, errf(400, "Thời gian ban phải từ 5 phút đến 3 ngày (4320 phút)"))
		return
	}
	if h.clients == nil || h.clients.User == nil {
		writeError(w, r, &HTTPError{Status: 503, Message: "User service unavailable"})
		return
	}
	if _, err := h.grpcCall("UserService", func() (proto.Message, error) {
		return h.clients.User.GetProfile(r.Context(), &userpb.GetUserRequest{Id: body.UserID})
	}); err != nil {
		// TS: if (!user) throw 404 — GetProfile fail (NotFound) → 404.
		writeError(w, r, errf(404, "User id %d không tồn tại", body.UserID))
		return
	}
	if !h.redisAvail {
		writeError(w, r, &HTTPError{Status: 503, Message: "Redis unavailable"})
		return
	}
	now := time.Now()
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	banKey := "temporary-ban:" + itoa(body.UserID)
	banData, _ := json.Marshal(map[string]any{
		"admin":    claims.Username,
		"why":      body.Why,
		"startAt":  now.In(loc).Format("02/01/2006, 15:04:05"),
		"expireAt": now.Add(time.Duration(body.Minutes) * time.Minute).In(loc).Format("02/01/2006, 15:04:05"),
	})
	current, _ := h.redis.Get(r.Context(), banKey).Result()
	pipe := h.redis.Pipeline()
	pipe.Set(r.Context(), banKey, string(banData), time.Duration(body.Minutes)*time.Minute)
	pipe.SAdd(r.Context(), "banned-users-index", strconv.FormatInt(int64(body.UserID), 10))
	_, _ = pipe.Exec(r.Context())
	h.emitAuthRevoke(body.UserID)
	msg := "Đã khóa tài khoản " + itoa(body.UserID) + " trong " + strconv.Itoa(body.Minutes) + " phút."
	if current != "" {
		msg = "Tài khoản " + itoa(body.UserID) + " đang bị khóa. Đã cập nhật thành " + strconv.Itoa(body.Minutes) + " phút."
	}
	writeJSON(w, 200, map[string]any{"message": msg, "admin": claims.Username})
}

func (h *Handler) pmUnban(w http.ResponseWriter, r *http.Request) {
	if _, he := h.pmOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	userID, err := pathInt(r, "userId")
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !h.redisAvail {
		writeError(w, r, &HTTPError{Status: 503, Message: "Redis unavailable"})
		return
	}
	banKey := "temporary-ban:" + itoa(userID)
	current, _ := h.redis.Get(r.Context(), banKey).Result()
	if current == "" {
		writeJSON(w, 200, map[string]any{"message": "User id " + itoa(userID) + " hiện không bị khóa"})
		return
	}
	pipe := h.redis.Pipeline()
	pipe.Del(r.Context(), banKey)
	pipe.SRem(r.Context(), "banned-users-index", strconv.FormatInt(int64(userID), 10))
	_, _ = pipe.Exec(r.Context())
	writeJSON(w, 200, map[string]any{"message": "Đã mở khóa tài khoản user id " + itoa(userID)})
}

func (h *Handler) pmTemporaryBanAll(w http.ResponseWriter, r *http.Request) {
	if _, he := h.pmOnly(r); he != nil {
		writeError(w, r, he)
		return
	}
	if !h.redisAvail {
		writeJSON(w, 200, map[string]any{"total": 0, "bans": []any{}})
		return
	}
	ids, err := h.redis.SMembers(r.Context(), "banned-users-index").Result()
	if err != nil || len(ids) == 0 {
		writeJSON(w, 200, map[string]any{"total": 0, "bans": []any{}})
		return
	}
	bans := []map[string]any{}
	var expired []any
	for _, id := range ids {
		raw, err := h.redis.Get(r.Context(), "temporary-ban:"+id).Result()
		if err != nil || raw == "" {
			expired = append(expired, id)
			continue
		}
		ttl, _ := h.redis.TTL(r.Context(), "temporary-ban:"+id).Result()
		if ttl < 0 {
			expired = append(expired, id)
			continue
		}
		var data map[string]any
		_ = json.Unmarshal([]byte(raw), &data)
		bans = append(bans, map[string]any{"userId": id, "data": data, "ttl": int64(ttl.Seconds())})
	}
	if len(expired) > 0 {
		_ = h.redis.SRem(r.Context(), "banned-users-index", expired...).Err()
	}
	writeJSON(w, 200, map[string]any{"total": len(bans), "bans": bans})
}
