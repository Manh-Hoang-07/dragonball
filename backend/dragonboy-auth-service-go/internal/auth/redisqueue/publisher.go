// Package redisqueue thay package rmq (RabbitMQ) bằng Redis Streams.
//
// Producer cũ publish JSON với routing key = pattern vào queue durable.
// Giờ publish bằng XADD vào stream:
//   - Field "pattern" = tên event (send_email, send_emails, UserProfileUpdated...)
//   - Field "body"    = JSON payload
// Consumer đọc bằng XREADGROUP, ACK sau khi xử lý xong.
//
// Fire-and-forget như cũ: lỗi chỉ log, không làm RPC thất bại.
// Không có kết nối thì Emit là no-op (khớp behaviour cũ khi RABBIT_* trống).
package redisqueue

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Publisher publish JSON vào Redis Stream. Lazy-connect: app khởi động
// được cả khi Redis chưa có; lần Emit đầu mới thử kết nối.
type Publisher struct {
	redisURL string
	stream   string
	log      *slog.Logger

	mu     sync.Mutex
	client *redis.Client
	closed bool
}

// New tạo Publisher cho một stream. url hoặc stream trống = tắt hẳn.
func New(redisURL, stream string, log *slog.Logger) *Publisher {
	return &Publisher{redisURL: strings.TrimSpace(redisURL), stream: strings.TrimSpace(stream), log: log}
}

func (p *Publisher) connectLocked(ctx context.Context) error {
	if p.client != nil && !p.closed {
		return nil
	}
	opts, err := redis.ParseURL(p.redisURL)
	if err != nil {
		return err
	}
	c := redis.NewClient(opts)
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return err
	}
	p.client = c
	return nil
}

// Emit khớp ClientProxy.emit(pattern, data) cũ: XADD {pattern, body}.
func (p *Publisher) Emit(pattern string, data any) {
	if p == nil || p.redisURL == "" || p.stream == "" || p.closed {
		return
	}
	body, err := json.Marshal(data)
	if err != nil {
		p.log.Warn("redisqueue marshal failed", "pattern", pattern, "err", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.publish(ctx, pattern, body); err != nil {
		p.log.Warn("redisqueue publish failed", "pattern", pattern, "stream", p.stream, "err", err)
	}
}

func (p *Publisher) publish(ctx context.Context, pattern string, body []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if err := p.connectLocked(ctx); err != nil {
		return err
	}
	if err := p.client.XAdd(ctx, &redis.XAddArgs{
		Stream: p.stream,
		Values: map[string]any{
			"pattern": pattern,
			"body":     string(body),
		},
	}).Err(); err != nil {
		// Mất kết nối -> reset để lần sau reconnect.
		if p.client != nil {
			_ = p.client.Close()
		}
		p.client = nil
		return err
	}
	return nil
}

func (p *Publisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	if p.client != nil {
		return p.client.Close()
	}
	return nil
}
