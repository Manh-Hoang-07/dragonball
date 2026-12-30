package gateway

import (
	"net/http"

	detupb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/detu"
	itempb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/item"
	"google.golang.org/protobuf/proto"
)

// Item + DeTu handler — port item.controller.ts / detu.controller.ts.
// userId lấy từ JWT (TS ghi đè userId trong body), không tin client.

func (h *Handler) callItem(r *http.Request, fn func() (proto.Message, error)) (proto.Message, error) {
	if h.clients == nil || h.clients.Item == nil {
		return nil, &HTTPError{Status: 503, Message: "Item service unavailable"}
	}
	return h.grpcCall("ItemService", fn)
}

func (h *Handler) itemUserItems(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callItem(r, func() (proto.Message, error) {
		return h.clients.Item.GetItemsByUser(r.Context(), &itempb.UserIdRequest{UserId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) itemAddItems(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req itempb.AddMultipleItemsRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callItem(r, func() (proto.Message, error) {
		return h.clients.Item.AddMultipleItems(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) itemAddItem(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req itempb.AddItemRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	resp, err := h.callItem(r, func() (proto.Message, error) {
		return h.clients.Item.AddItem(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) itemGetByUuids(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAuth(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req itempb.GetItemsByItemUuidsRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callItem(r, func() (proto.Message, error) {
		return h.clients.Item.GetItemsByItemUuids(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

// ---- DeTu ----

func (h *Handler) callDeTu(r *http.Request, fn func() (proto.Message, error)) (proto.Message, error) {
	if h.clients == nil || h.clients.DeTu == nil {
		return nil, &HTTPError{Status: 503, Message: "DeTu service unavailable"}
	}
	return h.grpcCall("DeTuService", fn)
}

func (h *Handler) detuSaveGame(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req detupb.SaveGameDeTuRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	req.UserId = claims.UserID
	if h.redisAvail {
		exists, err := h.redis.Exists(r.Context(), "dirty:"+itoa(claims.UserID)).Result()
		if err == nil && exists == 0 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	resp, err := h.callDeTu(r, func() (proto.Message, error) {
		return h.clients.DeTu.SaveGameDeTu(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) detuCreate(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	// TS: createDeTu cố định sucManh = 2000, body EmptyDto.
	resp, err := h.callDeTu(r, func() (proto.Message, error) {
		return h.clients.DeTu.CreateDeTu(r.Context(), &detupb.CreateDeTuRequest{UserId: claims.UserID, SucManh: 2000})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) detuGet(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAuth(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callDeTu(r, func() (proto.Message, error) {
		return h.clients.DeTu.GetDeTuByUserId(r.Context(), &detupb.GetDeTuRequest{UserId: claims.UserID})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}
