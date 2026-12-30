// Package redisqueue thay package rmq (RabbitMQ) cho user-service.
//
// Trước đây consumer đọc queue RabbitMQ (RABBIT_URL/RABBIT_QUEUE) với
// EventPattern 'UserProfileUpdated': JSON { userId, avatarUrl }.
// Giờ đọc Redis Stream (mặc định "user_events") bằng XREADGROUP:
//   - Group: "user-service" (một consumer duy nhất trong group)
//   - ACK sau khi UpdateAvatar thành công; lỗi -> không ACK (pending,
//     sẽ được claim lại sau) hoặc XACK nếu payload hỏng vĩnh viễn.
//   - Payload hỏng: bỏ qua và ACK để không kẹt pending queue mãi.
//
// REDIS_URL hoặc stream trống -> consumer tắt, Run block đến ctx hủy
// (giữ behaviour cũ khi RABBIT_* trống).
package redisqueue

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/DANG-PH/user-service-go/internal/user"
)

const (
	groupName    = "user-service"
	consumerName = "user-service-1"
)

type Consumer struct {
	redisURL string
	stream   string
	svc      user.Service
	log      *slog.Logger
}

func NewConsumer(redisURL, stream string, svc user.Service, log *slog.Logger) *Consumer {
	return &Consumer{
		redisURL: strings.TrimSpace(redisURL),
		stream:   strings.TrimSpace(stream),
		svc:      svc,
		log:      log,
	}
}

type userProfileUpdated struct {
	UserID    int32  `json:"userId"`
	AvatarURL string `json:"avatarUrl"`
}

func (c *Consumer) Run(ctx context.Context) error {
	if c.redisURL == "" || c.stream == "" {
		c.log.Warn("redisqueue disabled: REDIS_URL / stream not set")
		<-ctx.Done()
		return nil
	}
	opts, err := redis.ParseURL(c.redisURL)
	if err != nil {
		return err
	}
	client := redis.NewClient(opts)
	defer client.Close()

	if err := client.Ping(ctx).Err(); err != nil {
		return err
	}
	c.log.Info("redisqueue consumer listening", "stream", c.stream)

	for {
		if err := c.runOnce(ctx, client); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			c.log.Error("redisqueue consumer failed, reconnecting", "err", err, "after", "5s")
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(5 * time.Second):
			}
		}
	}
}

func (c *Consumer) runOnce(ctx context.Context, client *redis.Client) error {
	// Tạo group nếu chưa có. BUSYGROUP = đã tồn tại, bỏ qua.
	if err := client.XGroupCreateMkStream(ctx, c.stream, groupName, "0").Err(); err != nil &&
		!strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}

	for {
		if ctx.Err() != nil {
			return nil
		}
		msgs, err := client.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    groupName,
			Consumer: consumerName,
			Streams:  []string{c.stream, ">"},
			Count:    10,
			Block:    5 * time.Second,
		}).Result()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if err == redis.Nil {
				continue
			}
			return err
		}
		for _, streamMsgs := range msgs {
			for _, m := range streamMsgs.Messages {
				c.handle(ctx, client, m)
			}
		}
	}
}

func (c *Consumer) handle(ctx context.Context, client *redis.Client, m redis.XMessage) {
	body, ok := m.Values["body"].(string)
	if !ok || body == "" {
		// Payload thiếu field body: hỏng vĩnh viễn, ACK để không kẹt.
		c.log.Warn("redisqueue invalid message: missing body field", "id", m.ID)
		_ = client.XAck(ctx, c.stream, groupName, m.ID).Err()
		return
	}
	var parsed userProfileUpdated
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		c.log.Warn("redisqueue invalid payload", "err", err, "id", m.ID)
		_ = client.XAck(ctx, c.stream, groupName, m.ID).Err()
		return
	}
	if err := c.svc.UpdateAvatar(context.Background(), parsed.UserID, parsed.AvatarURL); err != nil {
		c.log.Warn("redisqueue updateAvatar fail", "userId", parsed.UserID, "err", err, "id", m.ID)
		// Không ACK: message ở lại pending, consumer sau có thể claim lại.
		return
	}
	_ = client.XAck(ctx, c.stream, groupName, m.ID).Err()
}

// ParseID giữ cho test/debug nếu cần.
func ParseID(id string) int64 {
	n, _ := strconv.ParseInt(strings.Split(id, "-")[0], 10, 64)
	return n
}
