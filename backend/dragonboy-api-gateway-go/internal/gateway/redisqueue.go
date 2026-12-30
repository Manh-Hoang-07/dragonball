package gateway

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisQueue publish fire-and-forget tới game-service bằng Redis Streams.
// Thay thế RMQ cũ: XADD vào stream (mặc định "game_events") với field
// "event" = tên event, "body" = JSON. Nếu RABBIT_GAME_QUEUE có giá trị
// thì dùng đó làm tên stream.
//
// Lỗi publish chỉ log (giữ hành vi fire-and-forget cũ); client lỗi thì
// reset để lần sau kết nối lại.
type RedisQueue struct {
	client    *redis.Client
	GameQueue string
	log       *slog.Logger
}

func NewRedisQueue(redisURL, gameQueue string, log *slog.Logger) (*RedisQueue, error) {
	if redisURL == "" {
		return nil, nil
	}
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	return &RedisQueue{client: client, GameQueue: gameQueue, log: log}, nil
}

// PublishJSON XADD một event vào stream. queue tham số được bỏ qua
// (giữ chữ ký cũ): stream lấy từ GameQueue.
func (r *RedisQueue) PublishJSON(_ string, event, body string) error {
	if r == nil || r.client == nil {
		return nil
	}
	stream := r.GameQueue
	if stream == "" {
		stream = "game_events"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := r.client.XAdd(ctx, &redis.XAddArgs{
		Stream: stream,
		Values: map[string]any{"event": event, "body": body},
	}).Err(); err != nil {
		// Lỗi thì reset client để lần sau reconnect (không làm hỏng request).
		_ = r.client.Close()
		r.client = nil
		if r.log != nil {
			r.log.Warn("redisqueue publish failed", "event", event, "stream", stream, "err", err)
		}
		return err
	}
	return nil
}

func (r *RedisQueue) Close() error {
	if r == nil || r.client == nil {
		return nil
	}
	return r.client.Close()
}

// JSONBody helper: marshal map → string cho emit (tránh fmt.Sprintf ghép
// tay khi payload phức tạp hơn). Dùng cho game.notification v.v.
func JSONBody(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
