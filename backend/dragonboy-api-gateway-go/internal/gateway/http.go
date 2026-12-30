package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/DANG-PH/api-gateway-go/internal/gateway/clients"
	"github.com/redis/go-redis/v9"
)

// HTTPError là lỗi trả về client theo format của GlobalExceptionFilter TS:
// {statusCode, message, path, timestamp}. statusCode/message của
// HttpException (kể cả gRPC map sang HTTP qua grpcCall) giữ nguyên.
type HTTPError struct {
	Status  int
	Message string
}

func (e *HTTPError) Error() string { return e.Message }

func errf(status int, format string, args ...any) *HTTPError {
	return &HTTPError{Status: status, Message: fmt.Sprintf(format, args...)}
}

// writeError ghi error theo format TS. Lỗi không phải HTTPError → 500
// "Internal server error" (không leak stack trace).
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var he *HTTPError
	if errors.As(err, &he) {
		writeJSON(w, he.Status, map[string]any{
			"statusCode": he.Status,
			"message":    he.Message,
			"path":       r.URL.Path,
			"timestamp":  time.Now().UTC().Format(time.RFC3339),
		})
		return
	}
	slog.Default().Error("internal error", "path", r.URL.Path, "err", err)
	writeJSON(w, http.StatusInternalServerError, map[string]any{
		"statusCode": http.StatusInternalServerError,
		"message":    "Internal server error",
		"path":       r.URL.Path,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// decodeJSON đọc body JSON, bỏ qua key thừa (TS ValidationPipe whitelist:
// false mặc định — giữ hành vi: không reject field lạ, chỉ validate kiểu).
func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		return errf(http.StatusBadRequest, "Bad Request: %v", err)
	}
	return nil
}

func queryInt(r *http.Request, key string, def int32) int32 {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return int32(n)
}

func pathInt(r *http.Request, key string) (int32, error) {
	n, err := strconv.Atoi(r.PathValue(key))
	if err != nil {
		return 0, errf(http.StatusBadRequest, "invalid %s", key)
	}
	return int32(n), nil
}

func firstValue[T any](v T) T { return v }

// Handler là tập handler REST. auth/redis/rmq có thể nil nếu env thiếu —
// khi đó chỉ route cần chúng mới fail (khớp TS: module init fail ở cấp
// Nest, nhưng gateway Go chọn fail-soft để /health vẫn sống).
type Handler struct {
	log        *slog.Logger
	clients    *clients.Clients
	authn      *Authenticator
	redis      *redis.Client // nil nếu REDIS_URL trống
	rmq        *RMQ          // nil nếu RABBIT_URL trống
	redisAvail bool

	cfgR2PublicDomain string
	cfgR2Bucket       string
}

// NewHandler dựng Handler. clients có thể nil từng client — handler
// kiểm tra trước khi gọi.
func NewHandler(log *slog.Logger, cl *clients.Clients, authn *Authenticator, rc *redis.Client, rmq *RMQ, r2PublicDomain, r2Bucket string) *Handler {
	return &Handler{log: log, clients: cl, authn: authn, redis: rc, rmq: rmq, redisAvail: rc != nil, cfgR2PublicDomain: r2PublicDomain, cfgR2Bucket: r2Bucket}
}

// requireAuth verify Bearer, gắn Claims vào request context.
// TS: JwtAuthGuard → req.user = {userId, username, role, platform, tokenVersion}.
// Chưa có token → 401 "Bạn chưa đăng nhập" (RolesGuard TS) — JwtAuthGuard
// TS ném UnauthorizedException; giữ 401 chung, message theo RolesGuard
// khi role check chạy. Thực tế JwtAuthGuard fail trước, message NestJS
// mặc định "Unauthorized". Dùng "Unauthorized" để khớp.
func (h *Handler) requireAuth(r *http.Request) (*Claims, *HTTPError) {
	claims, err := h.authn.VerifyBearer(r.Header.Get("Authorization"))
	if err != nil {
		return nil, &HTTPError{Status: http.StatusUnauthorized, Message: "Unauthorized"}
	}
	return claims, nil
}

func (h *Handler) requireRoles(claims *Claims, roles ...string) *HTTPError {
	if claims == nil {
		return &HTTPError{Status: http.StatusUnauthorized, Message: "Bạn chưa đăng nhập"}
	}
	for _, role := range roles {
		if claims.Role == role {
			return nil
		}
	}
	return &HTTPError{Status: http.StatusForbidden, Message: "Bạn không có quyền. Yêu cầu: " + strings.Join(roles, ", ")}
}

// platformFromHeader khớp controller TS: x-platform header, mặc định 'web'.
func platformFromHeader(r *http.Request) string {
	if v := r.Header.Get("x-platform"); v != "" {
		return v
	}
	return "web"
}

// ---- Redis helpers (khớp cache-manager Keyv namespace TS) ----
// TS cache-manager-ioredis-yet với key namespace NAME_SPACE_CACHE_KEY.
// Keyv mặc định prefix key thành "namespace:key". Gateway Go dùng đúng
// prefix này để đọc được cache mà TS đã set (profile, leaderboard,
// online_users, CHAT_ROOM, temporary-ban, dirty, maintenance:active).

func (h *Handler) cacheKey(key string) string {
	if h.clients != nil && h.clients.CacheNamespace != "" {
		return h.clients.CacheNamespace + ":" + key
	}
	return key
}

func (h *Handler) cacheGet(ctx context.Context, key string) (string, bool) {
	if !h.redisAvail {
		return "", false
	}
	v, err := h.redis.Get(ctx, h.cacheKey(key)).Result()
	if err != nil {
		return "", false
	}
	return v, true
}

func (h *Handler) cacheSet(ctx context.Context, key string, value string, ttl time.Duration) {
	if !h.redisAvail {
		return
	}
	_ = h.redis.Set(ctx, h.cacheKey(key), value, ttl).Err()
}

// ---- RMQ emit (khớp gameClient.emit của TS) ----
// TS: @Inject(RABBIT_GAME_SERVICE) ClientProxy RMQ → queue RabbitMQ của
// game-service. Gateway Go dùng amqp091 publish (không ack chờ — TS
// emit là fire-and-forget).

func (h *Handler) emitGame(event, body string) {
	if h.rmq == nil {
		return
	}
	_ = h.rmq.PublishJSON(h.rmq.GameQueue, event, body)
}

func (h *Handler) emitAuthRevoke(userID int32) {
	h.emitGame("auth.revoke_all_token", `{"userId":`+strconv.FormatInt(int64(userID), 10)+`}`)
}

func (h *Handler) emitUserNapTien(userID int32, typ string, amount int64, itemID int32) {
	// LoaiNapTien TS: VANG / NGOC / ITEM. payload TS:
	// {event: {userId, type, amount?|itemId, quantity: 1}}
	var payload string
	if typ == "ITEM" {
		payload = `{"event":{"userId":` + strconv.FormatInt(int64(userID), 10) +
			`,"type":"ITEM","itemId":` + strconv.FormatInt(int64(itemID), 10) +
			`,"quantity":1}}`
	} else {
		payload = `{"event":{"userId":` + strconv.FormatInt(int64(userID), 10) +
			`,"type":"` + typ + `","amount":` + strconv.FormatInt(amount, 10) + `}}`
	}
	h.emitGame("user.nap_tien", payload)
}

func (h *Handler) emitGameReloadShop(npcID int32) {
	h.emitGame("game.reload_shop", `{"npcId":`+strconv.FormatInt(int64(npcID), 10)+`}`)
}

func (h *Handler) emitKickSocket(userID int32) {
	h.emitGame("auth.kick_socket", `{"userId":`+strconv.FormatInt(int64(userID), 10)+`}`)
}
