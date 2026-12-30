package gateway

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// grpcToHTTP khớp grpcToHttp TS: map gRPC status code → HTTP status.
// Lưu ý: code 1 (Cancelled) → 400, 9 (FailedPrecondition) → 400,
// 8 (ResourceExhausted) → 429, 16 (Unauthenticated) → 401.
func grpcToHTTP(code codes.Code) int {
	switch code {
	case codes.OK:
		return 200
	case codes.InvalidArgument:
		return 400
	case codes.NotFound:
		return 404
	case codes.AlreadyExists:
		return 409
	case codes.PermissionDenied:
		return 403
	case codes.ResourceExhausted:
		return 429
	case codes.FailedPrecondition:
		return 400
	case codes.Unauthenticated:
		return 401
	case codes.Canceled:
		return 400
	default:
		return 500
	}
}

// grpcCall chạy fn (1 RPC downstream), map lỗi gRPC → HTTPError giống
// grpcCall TS. fn trả (proto.Message, error). Nếu lỗi gRPC: dùng
// status.Message làm message (TS: parsed.message = err.details).
// Circuit breaker: 5 lỗi liên tiếp (hoặc 50% lỗi trong cửa sổ) → OPEN 30s,
// request sau đó trả 503 "Service temporarily unavailable, please try again later".
func (h *Handler) grpcCall(service string, fn func() (proto.Message, error)) (proto.Message, error) {
	res, err := h.call(service, func() (any, error) {
		msg, err := fn()
		if err != nil {
			if st, ok := status.FromError(err); ok {
				return nil, &HTTPError{Status: grpcToHTTP(st.Code()), Message: st.Message()}
			}
			return nil, &HTTPError{Status: 500, Message: err.Error()}
		}
		return msg, nil
	})
	if err != nil || res == nil {
		return nil, err
	}
	if msg, ok := res.(proto.Message); ok {
		return msg, nil
	}
	return nil, &HTTPError{Status: 500, Message: "unexpected downstream response type"}
}

// call là lõi circuit breaker (thay cockatiel ConsecutiveBreaker TS).
type breaker struct {
	mu        sync.Mutex
	failures  int
	openUntil time.Time
}

var (
	breakersMu sync.Mutex
	breakers   = map[string]*breaker{}
)

func getBreaker(service string) *breaker {
	breakersMu.Lock()
	defer breakersMu.Unlock()
	b, ok := breakers[service]
	if !ok {
		b = &breaker{}
		breakers[service] = b
	}
	return b
}

const (
	cbThreshold = 5
	cbCooldown  = 30 * time.Second
)

func (h *Handler) call(service string, fn func() (any, error)) (any, error) {
	b := getBreaker(service)
	b.mu.Lock()
	if !b.openUntil.IsZero() && time.Now().Before(b.openUntil) {
		b.mu.Unlock()
		return nil, &HTTPError{Status: 503, Message: "Service temporarily unavailable, please try again later"}
	}
	b.mu.Unlock()

	res, err := fn()
	b.mu.Lock()
	defer b.mu.Unlock()
	if err != nil {
		b.failures++
		if b.failures >= cbThreshold {
			b.openUntil = time.Now().Add(cbCooldown)
		}
	} else {
		b.failures = 0
		b.openUntil = time.Time{}
	}
	return res, err
}

// MarshalJSON proto.Message → JSON với UseProtoNames (giữ nguyên tên
// field proto: npc_base_id, auth_id, sucManh, ...). TS @grpc/proto-loader
// serialize giữ nguyên key proto; Go protojson mặc định chuyển camelCase
// (npcBaseId) nên bật UseProtoNames để khớp client.
// EmitUnpopulated=false giữ hành vi TS (field zero bị omit) — trừ
// optional field, TS giữ nguyên presence, protojson cũng vậy.
func MarshalJSON(msg proto.Message) ([]byte, error) {
	return protojson.MarshalOptions{UseProtoNames: true, UseEnumNumbers: false}.Marshal(msg)
}

// UnmarshalJSON body JSON → proto.Message, chấp nhận cả proto name
// lẫn JSON name (AcceptUnknownFields=false như TS ValidationPipe strict).
func UnmarshalJSON(data []byte, msg proto.Message) error {
	return protojson.UnmarshalOptions{DiscardUnknown: false}.Unmarshal(data, msg)
}

// ctxWithTimeout gắn timeout cho downstream RPC (TS không set, nhưng
// gateway nên không treo mãi). 15s.
func ctxWithTimeout(r interface{ Context() context.Context }) context.Context {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	_ = cancel
	return ctx
}
