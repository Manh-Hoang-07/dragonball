package rmq

import (
	"context"
	"encoding/json"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/DANG-PH/user-service-go/internal/user"
)

// Consumer mirror NestJS @EventPattern('UserProfileUpdated') trên
// Transport.RMQ (main.ts): urls=[RABBIT_URL], queue=RABBIT_QUEUE,
// queueOptions { durable: true }.
//
// Schema tin nhắn: JSON { userId: number, avatarUrl: string } (payload
// khai báo trong user-profile.consumer.ts). Handler TS chỉ gọi
// userService.updateAvatar(userId, avatarUrl) và không có try/catch.
//
// ACK SEMANTICS: bản TS không set autoAck/prefetch/ackOptions nào, và
// node_modules không có trên máy nên không thể verify NestJS RMQ Server
// ack trước hay sau khi handler chạy. Go port chọn ACK SAU KHI xử lý
// xong (xử lý thành công → Ack; lỗi → Nack requeue=false để không
// infinite-loop; message parse lỗi → Nack requeue=false). Đây là lựa
// chọn an toàn hơn TS mặc định và được flag trong report.
//
// Không khai báo exchange/routingKey riêng: NestJS Transport.RMQ với
// queue + EventPattern dùng queue trực tiếp (default exchange, routing
// key = tên queue). Go giữ đúng: không assert exchange, consume queue
// với routing key = queue name. Queue được assert durable: true.
type Consumer struct {
	url    string
	queue  string
	svc    user.Service
	log    *slog.Logger
	stopCh chan struct{}
}

func NewConsumer(url, queue string, svc user.Service, log *slog.Logger) *Consumer {
	return &Consumer{url: url, queue: queue, svc: svc, log: log, stopCh: make(chan struct{})}
}

type userProfileUpdated struct {
	UserID    int32  `json:"userId"`
	AvatarURL string `json:"avatarUrl"`
}

func (c *Consumer) Run(ctx context.Context) error {
	if c.url == "" || c.queue == "" {
		c.log.Warn("RMQ disabled: RABBIT_URL / RABBIT_QUEUE not set")
		<-ctx.Done()
		return nil
	}
	conn, err := amqp.Dial(c.url)
	if err != nil {
		return err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(c.queue, true, false, false, false, nil)
	if err != nil {
		return err
	}
	msgs, err := ch.Consume(c.queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	c.log.Info("RMQ consumer listening", "queue", c.queue)

	done := make(chan error, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				_ = ch.Cancel("", false)
				done <- nil
				return
			case d, ok := <-msgs:
				if !ok {
					done <- nil
					return
				}
				c.handle(d)
			}
		}
	}()
	return <-done
}

func (c *Consumer) handle(d amqp.Delivery) {
	var m userProfileUpdated
	if err := json.Unmarshal(d.Body, &m); err != nil {
		c.log.Warn("RMQ invalid payload", "err", err)
		_ = d.Nack(false, false) // không requeue: message hỏng vĩnh viễn
		return
	}
	if err := c.svc.UpdateAvatar(context.Background(), m.UserID, m.AvatarURL); err != nil {
		c.log.Warn("RMQ updateAvatar fail", "userId", m.UserID, "err", err)
		_ = d.Nack(false, false)
		return
	}
	_ = d.Ack(false)
}
