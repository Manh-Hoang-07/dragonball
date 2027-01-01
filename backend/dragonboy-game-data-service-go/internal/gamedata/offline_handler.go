package gamedata

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
)

// offline_handler.go — Dot 5: HTTP endpoint doc thang tu bang offline
// (map_npcs/map_npc_spawns + map_waypoints). Game-data service chi mo
// HTTP cho /health truoc day; client chi co the gui HTTP qua gateway,
// nen endpoint nay dang cho gateway proxy ve sau (khi co proto) —
// hien tai van duoc test bang `go vet`/build va seed check.

type offlineHandler struct {
	svc Service
}

func NewOfflineHandler(svc Service) *offlineHandler {
	return &offlineHandler{svc: svc}
}

func (h *offlineHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/game-data/map/npcs/offline", h.npcsByMap)
	mux.HandleFunc("/game-data/map/waypoints", h.waypointsByMap)
	mux.HandleFunc("/game-data/map/mobs", h.mobsByMap)
}

// npcsByMap: GET /game-data/map/npcs/offline?map_id=N
// Tra ve {"npcs":[{id,npc_id,name,type,head,body,leg,avatar,map_id,x,y}]}.
// Bang chua ton tai / chua seed -> 200 + danh sach rong (khong fail map).
func (h *offlineHandler) npcsByMap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	mapID, err := strconv.ParseInt(r.URL.Query().Get("map_id"), 10, 32)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "map_id must be an integer")
		return
	}
	rows, err := h.svc.GetOfflineNpcsTheoMap(r.Context(), int32(mapID))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	type respNpc struct {
		ID     int32  `json:"id"`
		NpcID  int32  `json:"npc_id"`
		Name   string `json:"name"`
		Type   string `json:"type"`
		Head   int32  `json:"head"`
		Body   int32  `json:"body"`
		Leg    int32  `json:"leg"`
		Avatar int32  `json:"avatar"`
		MapID  int32  `json:"map_id"`
		X      int32  `json:"x"`
		Y      int32  `json:"y"`
	}
	out := make([]respNpc, 0, len(rows))
	for _, row := range rows {
		out = append(out, respNpc{
			ID: row.ID, NpcID: row.NpcID, Name: row.Name, Type: row.Type,
			Head: row.Head, Body: row.Body, Leg: row.Leg, Avatar: row.Avatar,
			MapID: row.MapID, X: int32(row.X), Y: int32(row.Y),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"npcs": out})
}

// waypointsByMap: GET /game-data/map/waypoints?map_id=N
// Doc thang tu map_waypoints (Dot 5). Bang chua ton tai -> 200 + [].
func (h *offlineHandler) waypointsByMap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	mapID, err := strconv.ParseInt(r.URL.Query().Get("map_id"), 10, 32)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "map_id must be an integer")
		return
	}
	rows, err := h.svc.GetWaypointsTheoMap(r.Context(), int32(mapID))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	type respWp struct {
		ID       int64 `json:"id"`
		MapID    int32 `json:"map_id"`
		Name     string `json:"name"`
		MinX     int32 `json:"min_x"`
		MinY     int32 `json:"min_y"`
		MaxX     int32 `json:"max_x"`
		MaxY     int32 `json:"max_y"`
		IsEnter  bool  `json:"is_enter"`
		IsOffline bool `json:"is_offline"`
		GoMap    int32 `json:"go_map"`
		GoX      int32 `json:"go_x"`
		GoY      int32 `json:"go_y"`
	}
	out := make([]respWp, 0, len(rows))
	for _, row := range rows {
		out = append(out, respWp{
			ID: row.ID, MapID: row.MapID, Name: row.Name,
			MinX: row.MinX, MinY: row.MinY, MaxX: row.MaxX, MaxY: row.MaxY,
			IsEnter: row.IsEnter, IsOffline: row.IsOffline,
			GoMap: row.GoMap, GoX: row.GoX, GoY: row.GoY,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"waypoints": out})
}

// mobsByMap: GET /game-data/map/mobs?map_id=N
// Doc thang tu map_mob_spawns (Dot E). Bang chua ton tai -> 200 + [].
func (h *offlineHandler) mobsByMap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	mapID, err := strconv.ParseInt(r.URL.Query().Get("map_id"), 10, 32)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "map_id must be an integer")
		return
	}
	rows, err := h.svc.GetMobsTheoMap(r.Context(), int32(mapID))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	type respMob struct {
		ID          int64 `json:"id"`
		MapID       int32 `json:"map_id"`
		MobTemplate int32 `json:"mob_template"`
		Level       int32 `json:"level"`
		HP          int32 `json:"hp"`
		X           int32 `json:"x"`
		Y           int32 `json:"y"`
		Type        int32 `json:"type"`
		RangeMove   int32 `json:"range_move"`
		Speed       int32 `json:"speed"`
	}
	out := make([]respMob, 0, len(rows))
	for _, row := range rows {
		out = append(out, respMob{
			ID: row.ID, MapID: row.MapID, MobTemplate: row.MobTemplate,
			Level: row.Level, HP: row.HP, X: row.X, Y: row.Y,
			Type: row.Type, RangeMove: row.RangeMove, Speed: row.Speed,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"mobs": out})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

// placeholder: context import du de build khi handler chua dung ctx
// truc tiep (service doc DB bang r.Context()).
var _ = context.Background
