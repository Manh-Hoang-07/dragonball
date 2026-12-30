// Package queue — RabbitMQ consumer.
//
// TS (main.ts): NestFactory.createMicroservice(Transport.RMQ, urls=[RABBIT_URL],
// queue=RABBIT_QUEUE, queueOptions={durable:true}) roi app.listen(). Khong co
// exchange, khong co prefetch, khong co DLX / x-death, khong co ack ro rang
// trong EmailController (handler khong goi channel.ack — NestJS RMQ auto-ack
// sau khi handler tra ve; send_emails la emit). email.service.ts cu (da
// comment) ack sau khi gui.
//
// Go (them moi so voi TS, chi de retry/DLX theo brief):
//   - Queue durable=true (giong TS).
//   - Khi handler tra loi error -> nack(requeue=false) de broker dua message
//     vao DLQ "<RABBIT_QUEUE>.dlq" (declare durable, co x-max-length=10000).
//     Handler that bai trong email khong di vao day vi TS tu retry roi log.
//   - DLQ nay khong co handler: chi de quan sat / replay thu cong.
//   - QoS prefetch=1: mot delivery moi lan, giong hieu ung round-robin cua
//     NestJS khi chay nhieu instance.
//   - Retry nam trong handler (2 lan/3 lan) — khong co retry o tang consumer.
//   - Khong co idempotency: message trung thi xu ly trung (giong TS).
package queue

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

// DialFunc la cham amqp091.Dial (v1.10.0: khong co DialOption).
type DialFunc func(url string) (*amqp091.Connection, error)

// Consumer consume RABBIT_QUEUE, dispatch theo delivery.Type.
type Consumer struct {
	url     string
	queue   string
	dlqName string
	handler *Handler
	log     *slog.Logger
	dial    DialFunc
}

func NewConsumer(url, queue string, handler *Handler, log *slog.Logger) *Consumer {
	return &Consumer{
		url:     url,
		queue:   queue,
		dlqName: queue + ".dlq",
		handler: handler,
		log:     log,
		dial:    amqp091.Dial,
	}
}

// Run ket noi + declare queue/DLQ + consume cho den ctx huy. Khi connection
// mat, reconnect sau 5s (TS: amqp-connection-manager trong NestJS tu lam
// dieu nay) — tra loi error chi khi ctx huy.
func (c *Consumer) Run(ctx context.Context) error {
	for {
		if err := c.runOnce(ctx); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			c.log.Error("rabbit consumer failed, reconnecting", "err", err, "after", "5s")
			if err := sleepCtx(ctx, 5*time.Second); err != nil {
				return nil
			}
			continue
		}
		return nil
	}
}

func (c *Consumer) runOnce(ctx context.Context) error {
	conn, err := c.dial(c.url)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	// Ket thuc loop consume khi connection dong (kieu notifyClose).
	closeCh := make(chan *amqp091.Error, 1)
	conn.NotifyClose(closeCh)

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer func() { _ = ch.Close() }()

	// DLQ: declare truoc de queue chinh tham chieu den no.
	if _, err := ch.QueueDeclare(c.dlqName, true, false, false, false, amqp091.Table{
		"x-max-length": int32(10000),
	}); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(c.queue, true, false, false, false, nil); err != nil {
		return err
	}
	if err := ch.Qos(1, 0, false); err != nil {
		return err
	}
	// Publisher cho send_emails: cung channel nay (consumer khong ack truoc
	// khi handler xong, nen channel con song trong suot luc handleOne).
	c.handler.SetPublisher(ch)
	defer c.handler.SetPublisher(nil)
	msgs, err := ch.Consume(c.queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	c.log.Info("✅ EmailService đang lắng nghe RabbitMQ...", "queue", c.queue, "dlq", c.dlqName)

	// Publish cho send_emails: dung cung channel (handler giu publish ref).
	// Loi se duoc handler log, khong nack.
	for {
		select {
		case <-ctx.Done():
			return nil
		case cerr, ok := <-closeCh:
			if !ok || cerr == nil {
				return nil
			}
			return cerr
		case d, ok := <-msgs:
			if !ok {
				return errors.New("rabbit consume channel closed")
			}
			c.handleOne(ctx, ch, d)
		}
	}
}

func (c *Consumer) handleOne(ctx context.Context, ch *amqp091.Channel, d amqp091.Delivery) {
	if err := c.handler.Handle(ctx, d); err != nil {
		c.log.Error("handle failed, publish to DLQ then ack", "type", d.Type, "err", err)
		// Queue chinh khong co DLX (TS khong cau hinh), nen khong the dung
		// nack(requeue=false) de tu dua vao DLQ. Thay vao do: publish ban
		// chat cua message vao <queue>.dlq, roi ack message goc — tranh
		// requeue vo han neu handler that bai vinh vien (vd. payload loi).
		// Neu publish DLQ cung loi, nack(requeue=false) de it nhat la khong
		// bi mat im lang.
		if perr := publishDLQ(ctx, ch, c.dlqName, d); perr != nil {
			c.log.Error("publish to DLQ failed", "type", d.Type, "err", perr)
			_ = d.Nack(false, false)
			return
		}
		_ = d.Ack(false)
		return
	}
	_ = d.Ack(false)
}

func publishDLQ(ctx context.Context, ch *amqp091.Channel, dlqName string, d amqp091.Delivery) error {
	return ch.PublishWithContext(ctx, "", dlqName, false, false, amqp091.Publishing{
		Type:         d.Type,
		ContentType:  d.ContentType,
		Headers:      d.Headers,
		Body:         d.Body,
		DeliveryMode: 2, // persistent (AMQP: 2)
	})
}
