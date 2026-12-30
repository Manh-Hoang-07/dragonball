// Package queue chua handler cho cac @EventPattern cua EmailController (TS).
//
// Contract (tu src/email/email.controller.ts, main.ts, email.module.ts):
//   - Transport.RMQ, urls=[RABBIT_URL], queue=RABBIT_QUEUE, queueOptions durable.
//   - NestJS RMQ dispatch theo routing key = ten pattern; khong co exchange
//     rieng (default exchange, routingKey = queue name). O day consume
//     thang queue va dispatch theo d.Type (xam the routing key).
//   - Khong co idempotency check, khong co DLX / x-death trong TS.
//     => Ack/nack Go: handler tra loi error -> nack(requeue=false) de message
//     duoc dua vao DLQ <queue>.dlq (xem consumer.go). Day la them moi so
//     voi TS, xem comment trong consumer.go.
//
// Retry nam trong handler, giong TS (handler tra ve luon sau khi retry
// het, khong throw — tru save_item):
//   - send_email: maxAttempts=2, sleep 5s giua 2 lan; het retry -> log, ket
//     thuc (TS khong throw). Go giu: tra nil.
//   - send_emails: emit 'send_email' cho tung email (khong cho, khong
//     retry); Go publish voi Persistent=true, that bai -> log.
//   - save_item: MAX_RETRIES=3, sleep 1000*attempt ms; het retry -> throw.
//     Go: tra loi error -> nack(requeue=false) -> DLQ.
//   - swap: for tung offer, itemUuids rong -> continue; khong retry;
//     loi -> throw (du 1 offer loi thi dung). Go: tra loi error -> nack.
//
// JSON: NestJS RMQ gui payload JSON, object dung key camelCase nhu TS
// khai bao (to/subject/html, emails, data, offers[].itemUuids/swap_userId).
// Proto Item dung keepCase: true nen field giong nhau (maItem, userId...).
package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/rabbitmq/amqp091-go"

	"github.com/DANG-PH/queue-service-go/internal/email"
	pb "github.com/DANG-PH/queue-service-go/internal/protocol/pb"
)

// Patterns — routing key cua tung @EventPattern.
const (
	PatternSendEmail  = "send_email"
	PatternSendEmails = "send_emails"
	PatternSaveItem   = "save_item"
	PatternSwap       = "swap"
)

// Payloads — JSON fields dung nhu TS.
type sendEmailPayload struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	HTML    string `json:"html"`
}

type sendEmailsPayload struct {
	Emails  []string `json:"emails"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
}

// SaveItemPayload: TS { data: Item } (game-service emit { data: body.item }).
type SaveItemPayload struct {
	Data *pb.Item `json:"data"`
}

type swapOffer struct {
	ItemUUIDs  []string `json:"itemUuids"`
	SwapUserID int32    `json:"swap_userId"`
}

type swapPayload struct {
	Offers []swapOffer `json:"offers"`
}

// Publisher la interface cua amqp091 Channel de test fake duoc.
type Publisher interface {
	PublishWithContext(ctx context.Context, exchange, routingKey string, mandatory bool, immediate bool, msg amqp091.Publishing) error
}

// emailSender/itemCaller la interface de test bang fake, khong can SMTP/gRPC that.
type emailSender interface {
	SendMail(email.Message) error
}

type itemCaller interface {
	HandleAddItem(ctx context.Context, req *pb.AddItemRequest) (*pb.ItemResponse, error)
	HandleSwapItem(ctx context.Context, req *pb.SwapItemRequest) (*pb.SwapItemResponse, error)
}

// Handler xu ly cac pattern. Publisher chi dung cho send_emails (emit).
type Handler struct {
	emailSvc emailSender
	itemSvc  itemCaller
	publish  Publisher
	queue    string
	log      *slog.Logger
}

func NewHandler(emailSvc emailSender, itemSvc itemCaller, queue string, log *slog.Logger) *Handler {
	return &Handler{emailSvc: emailSvc, itemSvc: itemSvc, queue: queue, log: log}
}

// SetPublisher gan channel hien tai de handleSendEmails publish 'send_email'.
// Consumer goi lai sau moi lan (re)connect; nil khi channel dong.
func (h *Handler) SetPublisher(p Publisher) { h.publish = p }

// Handle xu ly mot delivery theo d.Type. Tra loi error -> consumer nack
// (requeue=false) -> DLQ. Nil -> ack.
func (h *Handler) Handle(ctx context.Context, d amqp091.Delivery) error {
	switch d.Type {
	case PatternSendEmail:
		return h.handleSendEmail(ctx, d.Body)
	case PatternSendEmails:
		return h.handleSendEmails(ctx, d.Body)
	case PatternSaveItem:
		return h.handleSaveItem(ctx, d.Body)
	case PatternSwap:
		return h.handleSwap(ctx, d.Body)
	default:
		// TS: pattern khong biet -> NestJS bo qua (khong co handler).
		h.log.Warn("unknown RMQ pattern, dropping", "type", d.Type)
		return nil
	}
}

func decode[T any](body []byte, what string) (T, error) {
	var v T
	if err := json.Unmarshal(body, &v); err != nil {
		var zero T
		return zero, fmt.Errorf("decode %s payload: %w", what, err)
	}
	return v, nil
}

// handleSendEmail: retry 2 lan, sleep 5s; het retry chi log, tra nil (TS khong throw).
func (h *Handler) handleSendEmail(ctx context.Context, body []byte) error {
	var p sendEmailPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return fmt.Errorf("decode send_email payload: %w", err)
	}
	h.log.Info("Nhận email:", "to", p.To)
	const maxAttempts = 2
	for attempts := 0; attempts < maxAttempts; attempts++ {
		if err := h.emailSvc.SendMail(email.Message{To: p.To, Subject: p.Subject, HTML: p.HTML}); err != nil {
			if attempts == maxAttempts-1 {
				h.log.Error("❌ Email gửi thất bại:", "to", p.To, "err", err)
				return nil
			}
			h.log.Warn("⚠️ Lỗi gửi email, thử lại lần", "to", p.To, "attempt", attempts+1, "after", "5s", "err", err)
			if err := sleepCtx(ctx, 5*time.Second); err != nil {
				return nil
			}
			continue
		}
		h.log.Info("✅ Email gửi thành công:", "to", p.To)
		return nil
	}
	return nil
}

// handleSendEmails: emit 'send_email' cho tung email. TS dung client.emit
// (fire-and-forget, khong await, khong retry) qua cung queue RABBIT_QUEUE.
func (h *Handler) handleSendEmails(ctx context.Context, body []byte) error {
	var p sendEmailsPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return fmt.Errorf("decode send_emails payload: %w", err)
	}
	if h.publish == nil {
		h.log.Error("send_emails: publisher not set, dropping", "count", len(p.Emails))
		return nil
	}
	for _, addr := range p.Emails {
		raw, err := json.Marshal(sendEmailPayload{To: addr, Subject: p.Subject, HTML: p.HTML})
		if err != nil {
			return fmt.Errorf("encode send_email payload: %w", err)
		}
		// Emit giong TS: Publish vao cung queue, routing key = pattern.
		// TS khong set persistent; o day set Persistent=true de khong mat
		// message neu RabbitMQ restart — queue durable.
		if err := h.publish.PublishWithContext(ctx, "", h.queue, false, false, amqp091.Publishing{
			Type:         PatternSendEmail,
			ContentType:  "application/json",
			Body:         raw,
			DeliveryMode: 2, // persistent (AMQP: 2)
		}); err != nil {
			h.log.Error("emit send_email failed", "to", addr, "err", err)
		}
	}
	return nil
}

// handleSaveItem: MAX_RETRIES=3, sleep 1000*attempt ms; het retry -> throw.
func (h *Handler) handleSaveItem(ctx context.Context, body []byte) error {
	p, err := decode[SaveItemPayload](body, "save_item")
	if err != nil {
		return err
	}
	if p.Data == nil {
		return fmt.Errorf("save_item payload missing data")
	}
	h.log.Info("Payload nhận:", "payload", string(body))
	const maxRetries = 3
	const retryDelay = time.Second
	for attempt := 1; attempt <= maxRetries; attempt++ {
		// TS: handleAddItem({ item: data.data, userId: data.data.userId }).
		if _, err := h.itemSvc.HandleAddItem(ctx, &pb.AddItemRequest{UserId: p.Data.UserId, Item: p.Data}); err == nil {
			return nil
		} else if attempt == maxRetries {
			return fmt.Errorf("save_item failed after %d attempts: %w", maxRetries, err)
		} else {
			h.log.Warn("⚠️ Lỗi save item, thử lại lần", "attempt", attempt, "after", retryDelay*time.Duration(attempt))
			if serr := sleepCtx(ctx, retryDelay*time.Duration(attempt)); serr != nil {
				return serr
			}
		}
	}
	return nil
}

// handleSwap: for tung offer, itemUuids rong -> continue; khong retry.
func (h *Handler) handleSwap(ctx context.Context, body []byte) error {
	p, err := decode[swapPayload](body, "swap")
	if err != nil {
		return err
	}
	for _, offer := range p.Offers {
		if len(offer.ItemUUIDs) == 0 {
			continue
		}
		if _, err := h.itemSvc.HandleSwapItem(ctx, &pb.SwapItemRequest{ItemUuids: offer.ItemUUIDs, SwapUserId: offer.SwapUserID}); err != nil {
			return err
		}
	}
	return nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
