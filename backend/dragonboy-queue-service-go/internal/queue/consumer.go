// Package queue — Redis Streams consumer (thay RabbitMQ consumer).
//
// Hanh vi giong ban RabbitMQ truoc do:
//   - Consumer group "queue-service", Count=1 (tuong duong QoS prefetch=1:
//     mot message moi lan).
//   - Handler tra loi error -> XADD vao stream DLQ "<stream>.dlq"
//     (gioi han 10000 entry bang XTRIM MAXLEN) roi XACK message goc.
//   - Retry nam trong handler — khong co retry o tang consumer.
//   - Khong co idempotency: message trung thi xu ly trung.
package queue

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const consumerGroup = "queue-service"

type Consumer struct {
	redisURL string
	stream   string
	dlqName  string
	handler  *Handler
	log      *slog.Logger
}

func NewConsumer(redisURL, stream string, handler *Handler, log *slog.Logger) *Consumer {
	return &Consumer{
		redisURL: strings.TrimSpace(redisURL),
		stream:   strings.TrimSpace(stream),
		dlqName:  stream + ".dlq",
		handler:  handler,
		log:      log,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		if err := c.runOnce(ctx); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			c.log.Error("redis consumer failed, reconnecting", "err", err, "after", "5s")
			if err := sleepCtx(ctx, 5*time.Second); err != nil {
				return nil
			}
			continue
		}
		return nil
	}
}

func (c *Consumer) runOnce(ctx context.Context) error {
	if c.redisURL == "" || c.stream == "" {
		return ctx.Err()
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
	if err := client.XGroupCreateMkStream(ctx, c.stream, consumerGroup, "0").Err(); err != nil &&
		!strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}
	c.handler.SetPublisher(client)
	defer c.handler.SetPublisher(nil)

	c.log.Info("✅ EmailService đang lắng nghe Redis Streams...", "stream", c.stream, "dlq", c.dlqName)

	for {
		if ctx.Err() != nil {
			return nil
		}
		msgs, err := client.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    consumerGroup,
			Consumer: "queue-service-1",
			Streams:  []string{c.stream, ">"},
			Count:    1,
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
				c.handleOne(ctx, client, m)
			}
		}
	}
}

func (c *Consumer) handleOne(ctx context.Context, client *redis.Client, m redis.XMessage) {
	pattern, _ := m.Values["pattern"].(string)
	body, _ := m.Values["body"].(string)
	if err := c.handler.Handle(ctx, pattern, []byte(body)); err != nil {
		c.log.Error("handle failed, publish to DLQ then ack", "pattern", pattern, "err", err)
		if perr := publishDLQ(ctx, client, c.dlqName, pattern, body); perr != nil {
			c.log.Error("publish to DLQ failed", "pattern", pattern, "err", perr)
			// Khong ACK: message o lai pending de claim lai sau.
			return
		}
		_ = client.XAck(ctx, c.stream, consumerGroup, m.ID).Err()
		return
	}
	_ = client.XAck(ctx, c.stream, consumerGroup, m.ID).Err()
}

func publishDLQ(ctx context.Context, client *redis.Client, dlqName, pattern, body string) error {
	if err := client.XAdd(ctx, &redis.XAddArgs{
		Stream: dlqName,
		Values: map[string]any{"pattern": pattern, "body": body},
	}).Err(); err != nil {
		return err
	}
	// Gioi han DLQ 10000 entry (tuong duong x-max-length=10000 cua RabbitMQ).
	_ = client.XTrimMaxLen(ctx, dlqName, 10000).Err()
	return nil
}
