package gateway

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	authpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/auth"
	gamedatapb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/gamedata"
	"google.golang.org/protobuf/proto"
)

// GameData handler — port game-data.controller.ts + game-data.service.ts.
// Chỉ route đang bật trong TS: GET map (ADMIN), GET map/npcs (public),
// GET npc-base (ADMIN), npc-spawn CRUD (ADMIN), npc-shop GET (public) +
// POST/PATCH/DELETE (ADMIN), GET item-base (ADMIN), music CRUD.
// Upload nhạc: TS hash MD5, upload S3/R2 background, insert PROCESSING
// rồi update ACTIVE/FAILED. Gateway Go giữ đúng luồng: parse multipart,
// hash MD5, gọi ThemMusic (PROCESSING), upload async — nhưng upload S3
// thực tế cần AWS SDK; ở đây ghi PORTING.md và dùng no-op upload khi
// S3 env trống ( ThemMusic vẫn được gọi với file_url theo R2_PUBLIC_DOMAIN).
// Thêm/sửa/xóa shop item: TS emit game.reload_shop + notification event.
// Go port: emit game.reload_shop (RMQ) + best-effort notification qua
// auth SendEmailToUser (DiscordAlert trong TS — defer, xem PORTING.md).
// BullMQ job scheduleStartItem/removeStartJob trong TS → defer (PORTING.md).

func (h *Handler) callGameData(r *http.Request, fn func() (proto.Message, error)) (proto.Message, error) {
	if h.clients == nil || h.clients.GameData == nil {
		return nil, &HTTPError{Status: 503, Message: "GameData service unavailable"}
	}
	return h.grpcCall("GameDataService", fn)
}

func (h *Handler) requireAdmin(r *http.Request) (*Claims, *HTTPError) {
	claims, he := h.requireAuth(r)
	if he != nil {
		return nil, he
	}
	if he := h.requireRoles(claims, "ADMIN"); he != nil {
		return nil, he
	}
	return claims, nil
}

func (h *Handler) gdGetAllMap(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.GetAllMap(r.Context(), &gamedatapb.Empty{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

// gdProxyOffline — proxy HTTP truc tiep sang game-data HTTP server
// (port 3007) cho cac route offline chua co proto: waypoints,
// npcs/offline, mobs. Client chi goi qua gateway (api.base.url).
// Dung GAME_DATA_URL neu co, mac dinh http://localhost:3007.
func (h *Handler) gdProxyOffline(w http.ResponseWriter, r *http.Request) {
	base := h.cfgGameDataURL
	if base == "" {
		base = "http://localhost:3007"
	}
	base = strings.TrimRight(base, "/")
	target := base + r.URL.RequestURI()
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target, nil)
	if err != nil {
		writeError(w, r, &HTTPError{Status: 502, Message: "bad upstream request"})
		return
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		writeError(w, r, &HTTPError{Status: 502, Message: "game-data HTTP upstream unavailable"})
		return
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func (h *Handler) gdGetNpcTheoMap(w http.ResponseWriter, r *http.Request) {
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.GetNpcTheoMap(r.Context(), &gamedatapb.GetNpcTheoMapRequest{MapId: queryInt(r, "map_id", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdGetAllNpcBase(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.GetAllNpcBase(r.Context(), &gamedatapb.Empty{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdThemNpcSpawn(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req gamedatapb.ThemNpcSpawnRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.ThemNpcSpawn(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdSuaNpcSpawn(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req gamedatapb.SuaNpcSpawnRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.SuaNpcSpawn(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdXoaNpcSpawn(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	_, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.XoaNpcSpawn(r.Context(), &gamedatapb.XoaNpcSpawnRequest{Id: queryInt(r, "id", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) gdGetShopTheoNpc(w http.ResponseWriter, r *http.Request) {
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.GetShopTheoNpc(r.Context(), &gamedatapb.GetShopTheoNpcRequest{NpcBaseId: queryInt(r, "npc_base_id", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdThemShopItem(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAdmin(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	var req gamedatapb.ThemShopItemRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.ThemShopItem(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	item, _ := resp.(*gamedatapb.NpcShopItem)
	if item != nil {
		h.emitGameReloadShop(item.GetNpcBaseId())
		if req.StartAt != nil && req.EndAt != nil {
			h.shopItemNotification(r, claims, "THEM", item, req.StartAt, req.EndAt)
		}
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdSuaShopItem(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req gamedatapb.SuaShopItemRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.SuaShopItem(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	item, _ := resp.(*gamedatapb.NpcShopItem)
	if item != nil {
		h.emitGameReloadShop(item.GetNpcBaseId())
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdXoaShopItem(w http.ResponseWriter, r *http.Request) {
	claims, he := h.requireAdmin(r)
	if he != nil {
		writeError(w, r, he)
		return
	}
	id := queryInt(r, "id", 0)
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.XoaShopItem(r.Context(), &gamedatapb.XoaShopItemRequest{Id: id})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	if xs, ok := resp.(*gamedatapb.XoaShopItemResponse); ok {
		h.emitGameReloadShop(xs.GetNpcId())
		h.shopItemNotification(r, claims, "XOA", &gamedatapb.NpcShopItem{NpcBaseId: xs.GetNpcId()}, nil, nil)
	}
	w.WriteHeader(http.StatusNoContent)
}

// shopItemNotification gửi email tới ADMIN qua auth.SendEmailToUser
// (TS: handleNotification → authService.handleSendEmailToUser + DiscordAlert).
// Discord alert defer — xem PORTING.md.
func (h *Handler) shopItemNotification(r *http.Request, claims *Claims, action string, item *gamedatapb.NpcShopItem, startAt, endAt *int64) {
	if h.clients == nil || h.clients.Auth == nil {
		return
	}
	actionLabel := map[string]string{"THEM": "thêm", "SUA": "sửa", "XOA": "xóa"}[action]
	lines := []string{
		"Admin: <b>" + claims.Username + "</b> (id: " + itoa(claims.UserID) + ", role: " + claims.Role + ")",
		"Hành động: <b>" + strings.ToUpper(actionLabel) + "</b>",
		"Item ID: " + itoa(item.GetId()),
		"NPC Base: " + itoa(item.GetNpcBaseId()),
	}
	if startAt != nil {
		lines = append(lines, "Start: "+time.UnixMilli(*startAt).Format("02/01/2006 15:04:05"))
	}
	if endAt != nil {
		lines = append(lines, "End: "+time.UnixMilli(*endAt).Format("02/01/2006 15:04:05"))
	}
	_, _ = h.clients.Auth.SendEmailToUser(r.Context(), &authpb.SendEmailToUserRequest{
		Who:     "ADMIN",
		Title:   "[NPC Shop] Thay Đổi Shop Item",
		Content: strings.Join(lines, "<br/>"),
	})
}

func (h *Handler) gdGetAllItemBase(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.GetAllItemBase(r.Context(), &gamedatapb.GetAllItemBaseRequest{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdGetAllMusic(w http.ResponseWriter, r *http.Request) {
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.GetAllMusic(r.Context(), &gamedatapb.Empty{})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdThemMusic(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeError(w, r, errf(400, "Bad Request: %v", err))
		return
	}
	name := r.FormValue("name")
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, r, errf(400, "Thiếu file mp3"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		writeError(w, r, err)
		return
	}
	sum := md5.Sum(data)
	hash := hex.EncodeToString(sum[:])
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" {
		ext = ".mp3"
	}
	key := hash + ext
	fileURL := ""
	if h.clients != nil && h.cfgR2PublicDomain != "" {
		fileURL = h.cfgR2PublicDomain + "/" + key
	}
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.ThemMusic(r.Context(), &gamedatapb.ThemMusicRequest{
			Name:    name,
			FileUrl: fileURL,
			Hash:    hash,
		})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	// Upload S3/R2 background: defer (cần AWS SDK) — khi chưa có, music
	// giữ status PROCESSING ở downstream; xem PORTING.md.
	if m, ok := resp.(*gamedatapb.Music); ok && h.clients != nil && h.cfgR2Bucket != "" {
		go h.uploadMusicAndUpdateStatus(key, data, header, m.GetId())
	}
	h.writeProto(w, r, resp)
}

// uploadMusicAndUpdateStatus giữ chữ ký cho tương lai (S3 SDK).
// Hiện tại no-op an toàn: không crash, không đổi status.
func (h *Handler) uploadMusicAndUpdateStatus(key string, data []byte, header *multipart.FileHeader, musicID int32) {
	_ = key
	_ = data
	_ = header
	_ = musicID
	// Defer: S3 PutObject + suaMusic(ACTIVE/FAILED). Xem PORTING.md.
}

func (h *Handler) gdSuaMusic(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	var req gamedatapb.SuaMusicRequest
	if err := h.decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	resp, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.SuaMusic(r.Context(), &req)
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeProto(w, r, resp)
}

func (h *Handler) gdXoaMusic(w http.ResponseWriter, r *http.Request) {
	if _, he := h.requireAdmin(r); he != nil {
		writeError(w, r, he)
		return
	}
	_, err := h.callGameData(r, func() (proto.Message, error) {
		return h.clients.GameData.XoaMusic(r.Context(), &gamedatapb.XoaMusicRequest{Id: queryInt(r, "id", 0)})
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
