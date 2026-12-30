package gateway

import (
	"context"
	"net/http"
	"strconv"

	userpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/user"
	"google.golang.org/protobuf/proto"
)

// User handler — port user.controller.ts + user.service.ts.
// Redis: profile web cache 120s (key profile:{id}), dirty:{id} gate cho
// save-game, leaderboard:top10:{sucmanh|vang} TTL 35s + cron 30s.
// Cron cacheTop (EVERY_30_SECONDS) chuyển sang goroutine chạy nền ở app.
// user.nap_tien emit khi AddVang/AddNgoc/AddItem thành công (xem TS).

func (h *Handler) userUnavailable() *HTTPError {
	if h.clients == nil || h.clients.User == nil {
		return &HTTPError{Status: 503, Message: "User service unavailable"}
	}
	return nil
}

func (h *Handler) callUser(r *http.Request, fn func() (proto.Message, error)) (proto.Message, error) {
	if he := h.userUnavailable(); he != nil {
		return nil, he
	}
	return h.grpcCall("UserService", fn)
}

func (h *Handler) userProfile(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	// platform 'game' luôn đọc DB (TS). Web: lazy cache 120s.
	if claims.Platform != "game" {
		if cached, ok := h.cacheGet(r.Context(), "profile:"+itoa(claims.UserID)); ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(200)
			_, _ = w.Write([]byte(cached))
			return
		}
	}
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.GetProfile(r.Context(), &userpb.GetUserRequest{Id: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if claims.Platform != "game" {
		if data, merr := MarshalJSON(resp); merr == nil {
			h.cacheSet(r.Context(), "profile:"+itoa(claims.UserID), string(data), 120*1000*1000*1000)
		}
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userSaveGame(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.SaveGameRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	if req.User != nil {
		req.User.Id = claims.UserID
		req.User.AuthId = claims.UserID
	}
	// dirty check: không dirty → trả undefined (TS return; → 204/undefined).
	if h.redisAvail {
		exists, err := h.redis.Exists(r.Context(), "dirty:"+itoa(claims.UserID)).Result()
		if err == nil && exists == 0 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.SaveGame(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userBalanceWeb(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.GetBalance(r.Context(), &userpb.UsernameRequest{Id: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userAddVangWeb(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.AddBalanceRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.Id = claims.UserID
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.AddVangNapTuWeb(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if br, ok := resp.(*userpb.BalanceResponse); ok && br.GetVangNapTuWeb() != 0 && br.GetNgocNapTuWeb() != 0 {
		h.emitUserNapTien(claims.UserID, "VANG", req.Amount, 0)
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userAddNgocWeb(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.AddBalanceRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.Id = claims.UserID
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.AddNgocNapTuWeb(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if br, ok := resp.(*userpb.BalanceResponse); ok && br.GetVangNapTuWeb() != 0 && br.GetNgocNapTuWeb() != 0 {
		h.emitUserNapTien(claims.UserID, "NGOC", req.Amount, 0)
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userUseVangWeb(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.UseBalanceRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.Id = claims.UserID
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.UseVangNapTuWeb(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userUseNgocWeb(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.UseBalanceRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.Id = claims.UserID
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.UseNgocNapTuWeb(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userAddItemWeb(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.AddItemRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.Id = claims.UserID
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.AddItemWeb(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if mr, ok := resp.(*userpb.MessageResponse); ok && mr.GetMessage() != "" {
		h.emitUserNapTien(claims.UserID, "ITEM", 0, req.ItemId)
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userUseItemWeb(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req userpb.UseItemRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.Id = claims.UserID
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.UseItemWeb(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userItemWeb(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.GetItemsWeb(r.Context(), &userpb.UsernameRequest{Id: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userTop10SucManh(w http.ResponseWriter, r *http.Request) {
	if cached, ok := h.cacheGet(r.Context(), "leaderboard:top10:sucmanh"); ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(cached))
		return
	}
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.GetTop10BySucManh(r.Context(), &userpb.Empty{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if data, merr := MarshalJSON(resp); merr == nil {
		h.cacheSet(r.Context(), "leaderboard:top10:sucmanh", string(data), 35*1000*1000*1000)
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) userTop10Vang(w http.ResponseWriter, r *http.Request) {
	if cached, ok := h.cacheGet(r.Context(), "leaderboard:top10:vang"); ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(cached))
		return
	}
	resp, err := h.callUser(r, func() (proto.Message, error) {
		return h.clients.User.GetTop10ByVang(r.Context(), &userpb.Empty{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if data, merr := MarshalJSON(resp); merr == nil {
		h.cacheSet(r.Context(), "leaderboard:top10:vang", string(data), 35*1000*1000*1000)
	}
	h.writeProto(w, r, resp)
}

// CacheTop chạy nền mỗi 30s (TS @Cron EVERY_30_SECONDS, Asia/Ho_Chi_Minh).
func (h *Handler) CacheTop(ctx context.Context) {
	if !h.redisAvail || h.clients == nil || h.clients.User == nil {
		return
	}
	vang, err1 := h.clients.User.GetTop10ByVang(ctx, &userpb.Empty{})
	suc, err2 := h.clients.User.GetTop10BySucManh(ctx, &userpb.Empty{})
	if err1 == nil && vang != nil {
		if data, err := MarshalJSON(vang); err == nil {
			h.cacheSet(ctx, "leaderboard:top10:vang", string(data), 35*1000*1000*1000)
		}
	}
	if err2 == nil && suc != nil {
		if data, err := MarshalJSON(suc); err == nil {
			h.cacheSet(ctx, "leaderboard:top10:sucmanh", string(data), 35*1000*1000*1000)
		}
	}
}

func itoa(v int32) string { return strconv.FormatInt(int64(v), 10) }
