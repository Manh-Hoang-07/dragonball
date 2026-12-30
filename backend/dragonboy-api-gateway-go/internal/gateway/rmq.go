package gateway

import (
	"encoding/json"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RMQ publish fire-and-forget tới game-service (ClientProxy RMQ của TS).
// TS emit pattern: routing key = tên event, body JSON. Queue name lấy từ
// RABBIT_GAME_QUEUE; nếu trống thì publish tới default exchange với
// routing key = event (game-service lắng nghe exchange đó).
type RMQ struct {
	conn      *amqp.Connection
	chanCh    *amqp.Channel
	GameQueue string
	log       *slog.Logger
}

func NewRMQ(url, gameQueue string, log *slog.Logger) (*RMQ, error) {
	if url == "" {
		return nil, nil
	}
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &RMQ{conn: conn, chanCh: ch, GameQueue: gameQueue, log: log}, nil
}

func (r *RMQ) PublishJSON(queue, event, body string) error {
	if r == nil || r.chanCh == nil {
		return nil
	}
	msg := amqp.Publishing{
		ContentType: "application/json",
		Body:        []byte(body),
		Headers:     amqp.Table{"event": event},
	}
	// Nếu có queue cụ thể: publish tới default exchange với routing key = queue.
	// TS ClientProxy dùng routing key = pattern (event name) trên exchange
	// mặc định của RMQ microservice — game-service bind queue theo pattern.
	if r.GameQueue != "" {
		return r.chanCh.Publish("", r.GameQueue, false, false, msg)
	}
	return r.chanCh.Publish("", event, false, false, msg)
}

func (r *RMQ) Close() error {
	if r == nil {
		return nil
	}
	if r.chanCh != nil {
		_ = r.chanCh.Close()
	}
	return r.conn.Close()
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
