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

	authpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/auth"

	"github.com/DANG-PH/api-gateway-go/internal/gateway/clients"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

// Handler là tập handler REST. auth/redis/redisqueue có thể nil nếu env
// thiếu — khi đó chỉ route cần chúng mới fail (khớp TS: module init fail
// ở cấp Nest, nhưng gateway Go chọn fail-soft để /health vẫn sống).
type Handler struct {
	log        *slog.Logger
	clients    *clients.Clients
	authn      *Authenticator
	redis      *redis.Client // nil nếu REDIS_URL trống
	rq         *RedisQueue   // nil nếu REDIS_URL trống
	redisAvail bool

	cfgR2PublicDomain string
	cfgR2Bucket       string
	cfgGameDataURL    string // HTTP game-data :3007 cho proxy offline
}

// NewHandler dựng Handler. clients có thể nil từng client — handler
// kiểm tra trước khi gọi.
func NewHandler(log *slog.Logger, cl *clients.Clients, authn *Authenticator, rc *redis.Client, rq *RedisQueue, r2PublicDomain, r2Bucket, gameDataURL string) *Handler {
	return &Handler{log: log, clients: cl, authn: authn, redis: rc, rq: rq, redisAvail: rc != nil, cfgR2PublicDomain: r2PublicDomain, cfgR2Bucket: r2Bucket, cfgGameDataURL: gameDataURL}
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
	if he := h.verifySession(r.Context(), claims); he != nil {
		return nil, he
	}
	return claims, nil
}

// verifySession đối chiếu tokenVersion trong JWT với giá trị hiện tại của
// auth-service và chặn user bị ban. Đây là lớp bảo vệ mà trước đây thiếu:
// đổi mật khẩu / logout / đổi role / ban đều tăng TokenVersion ở auth, nhưng
// token cũ vẫn được chấp nhận tới exp (1 ngày).
//
// tokenVersion lấy từ Redis cache "TOKEN_VER:<id>" (TTL 10 phút, khớp
// auth-service) khi có; miss thì gọi GetTokenVersion và ghi lại cache.
// GetBan gọi mỗi request (không cache) để ban có hiệu lực ngay.
//
// Fail-closed: auth-service không sẵn sàng thì 503, user không tồn tại thì
// 401, tokenVersion lệch thì 401, bị ban thì 403.
func (h *Handler) verifySession(ctx context.Context, claims *Claims) *HTTPError {
	if h.clients == nil || h.clients.Auth == nil {
		return &HTTPError{Status: http.StatusServiceUnavailable, Message: "Auth service unavailable"}
	}
	current, ok := h.currentTokenVersion(ctx, claims.UserID)
	if !ok {
		return &HTTPError{Status: http.StatusServiceUnavailable, Message: "Auth service unavailable"}
	}
	if current != claims.TokenVersion {
		return &HTTPError{Status: http.StatusUnauthorized, Message: "Unauthorized"}
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	resp, err := h.clients.Auth.GetBan(ctx, &authpb.GetBanRequest{UserId: claims.UserID})
	if err != nil {
		if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
			return &HTTPError{Status: http.StatusUnauthorized, Message: "Unauthorized"}
		}
		return &HTTPError{Status: http.StatusServiceUnavailable, Message: "Auth service unavailable"}
	}
	if !resp.GetSuccess() {
		return &HTTPError{Status: http.StatusForbidden, Message: "Tài khoản đã bị khóa"}
	}
	return nil
}

// currentTokenVersion đọc tokenVersion hiện tại: Redis cache trước, miss thì
// gọi auth-service và ghi cache lại 10 phút (khớp auth-service).
func (h *Handler) currentTokenVersion(ctx context.Context, userID int32) (int32, bool) {
	key := "TOKEN_VER:" + strconv.FormatInt(int64(userID), 10)
	if cached, ok := h.cacheGet(ctx, key); ok {
		if v, err := strconv.ParseInt(cached, 10, 32); err == nil {
			return int32(v), true
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	resp, err := h.clients.Auth.GetTokenVersion(ctx, &authpb.GetTokenVersionRequest{UserId: userID})
	if err != nil {
		if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
			return -1, true // user không tồn tại: coi như lệch version -> 401 ở caller
		}
		return 0, false
	}
	v := resp.GetTokenVersion()
	h.cacheSet(ctx, key, strconv.FormatInt(int64(v), 10), 10*time.Minute)
	return v, true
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

// ---- Redis Streams emit (khớp gameClient.emit của TS) ----
// TS: @Inject(RABBIT_GAME_SERVICE) ClientProxy RMQ → queue RabbitMQ của
// game-service. Go dùng Redis Streams XADD (fire-and-forget như TS emit).

func (h *Handler) emitGame(event, body string) {
	if h.rq == nil {
		return
	}
	_ = h.rq.PublishJSON(h.rq.GameQueue, event, body)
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
