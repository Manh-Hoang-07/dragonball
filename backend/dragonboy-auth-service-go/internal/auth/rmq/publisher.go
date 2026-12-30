// Package rmq thay ClientsModule.register Transport.RMQ của bản TS.
// Hai client: email queue (queue-service consumer: 'send_email' / 'send_emails')
// và user queue ('UserProfileUpdated'). TS dùng ClientProxy.emit(pattern, data)
// — Go publish JSON body, routing key = pattern, queue = RABBIT_QUEUE /
// RABBIT_USER_QUEUE. Queue khai báo durable: true.
package rmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/rabbitmq/amqp091-go"
)

var ErrNoRMQ = errors.New("rabbitmq not configured")

// Publisher lazy-connect: app khởi động được cả khi RabbitMQ chưa có.
// emit lỗi chỉ log, không làm RPC thất bại (khớp fire-and-forget của TS).
type Publisher struct {
	url   string
	queue string
	log   *slog.Logger

	mu     sync.Mutex
	conn   *amqp091.Connection
	ch     *amqp091.Channel
	closed bool
}

func New(url, queue string, log *slog.Logger) *Publisher {
	return &Publisher{url: url, queue: queue, log: log}
}

// Emit khớp ClientProxy.emit(pattern, data): publish JSON, routingKey = pattern.
func (p *Publisher) Emit(pattern string, data any) {
	if p == nil || p.url == "" || p.queue == "" {
		return
	}
	body, err := json.Marshal(data)
	if err != nil {
		p.log.Warn("rmq marshal failed", "pattern", pattern, "err", err)
		return
	}
	if err := p.publish(pattern, body); err != nil {
		p.log.Warn("rmq publish failed", "pattern", pattern, "queue", p.queue, "err", err)
	}
}

func (p *Publisher) publish(routingKey string, body []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.conn == nil || p.ch == nil || p.closed {
		conn, err := amqp091.Dial(p.url)
		if err != nil {
			return fmt.Errorf("dial: %w", err)
		}
		ch, err := conn.Channel()
		if err != nil {
			_ = conn.Close()
			return fmt.Errorf("channel: %w", err)
		}
		if _, err := ch.QueueDeclare(p.queue, true, false, false, false, nil); err != nil {
			_ = ch.Close()
			_ = conn.Close()
			return fmt.Errorf("queue declare: %w", err)
		}
		p.conn, p.ch = conn, ch
	}

	err := p.ch.PublishWithContext(context.Background(), "", routingKey, false, false,
		amqp091.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp091.Persistent,
			Body:         body,
		})
	if err != nil {
		// Mất kết nối -> reset để lần sau reconnect.
		_ = p.ch.Close()
		_ = p.conn.Close()
		p.conn, p.ch = nil, nil
		return err
	}
	return nil
}

func (p *Publisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}
