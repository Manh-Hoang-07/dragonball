package gateway

import (
	"net/http"
	"time"
)

// Misc handler: chat (WS chat gateway TS — port REST phần public),
// game (server status / maintenance), app (root/health).
// Chat WS realtime (socket.io, Redis adapter) defer — PORTING.md.
// Chat REST fallback: TS chỉ có WebSocket, không có REST chat. Go port
// giữ nguyên trạng thái đó: các route /chat/* trả 501 để frontend biết
// phải dùng WS, không giả lập.

func (h *Handler) chatNotImplemented(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, errf(501, "WebSocket chat is not yet ported to Go — see PORTING.md"))
}

// gameStatus: TS game.controller không rõ route; gateway Go expose
// GET /game/status trả health downstream tối thiểu (không gọi game-service,
// game-service vẫn NestJS). Trạng thái chính xác phụ thuộc Redis/NATS —
// defer. Chỉ dùng cho observability, không phải API game.
func (h *Handler) gameStatus(w http.ResponseWriter, r *http.Request) {
	online := false
	if h.redisAvail {
		_, err := h.redis.Get(r.Context(), h.cacheKey("online_users")).Result()
		online = err == nil
	}
	writeJSON(w, 200, map[string]any{
		"game_service":        "nestjs",
		"redis":               h.redisAvail,
		"online_users_cached": online,
	})
}

func (h *Handler) appRoot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{
		"service":   "dragonboy-api-gateway-go",
		"version":   "1.0.0",
		"status":    "running",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Handler) appHealth(w http.ResponseWriter, r *http.Request) {
	// TS /health: {status: ok, uptime, timestamp} + downstream ping best-effort.
	writeJSON(w, 200, map[string]any{
		"status":    "ok",
		"uptime":    time.Since(processStart).Seconds(),
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// appHealthCircuitBreakers: TS /health/circuit-breakers trả trạng thái
// cockatiel. Go: liệt kê breaker đã biết (AuthService, UserService, ...).
func (h *Handler) appHealthCircuitBreakers(w http.ResponseWriter, r *http.Request) {
	services := []string{"AuthService", "UserService", "ItemService", "DeTuService", "PayService", "FinanceService", "AdminService", "EditorService", "CashierService", "PartnerService", "SocialNetworkService", "GameDataService"}
	out := make([]map[string]any, 0, len(services))
	breakersMu.Lock()
	defer breakersMu.Unlock()
	for _, s := range services {
		b := breakers[s]
		state := "closed"
		if b != nil && !b.openUntil.IsZero() {
			state = "open"
		}
		out = append(out, map[string]any{"service": s, "state": state})
	}
	writeJSON(w, 200, map[string]any{"circuitBreakers": out})
}

var processStart = time.Now()
