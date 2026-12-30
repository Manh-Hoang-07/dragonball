// Package app wire queue-service: Redis Streams consumer + HTTP /health.
// Ban TS la RMQ microservice khong co HTTP, nen khong co DB / gRPC server.
package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/DANG-PH/queue-service-go/internal/config"
	"github.com/DANG-PH/queue-service-go/internal/email"
	"github.com/DANG-PH/queue-service-go/internal/item"
	"github.com/DANG-PH/queue-service-go/internal/queue"
	httpserver "github.com/DANG-PH/queue-service-go/internal/transport/httpserver"
)

type App struct {
	cfg        *config.Config
	log        *slog.Logger
	consumer   *queue.Consumer
	httpServer *httpserver.HealthServer
	itemSvc    *item.Service
}

func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	// 1. gRPC client item-service (ITEM_URL) — TS: ItemModule, ClientsModule GRPC.
	itemSvc, err := item.New(cfg.ItemURL, cfg.InternalToken)
	if err != nil {
		return nil, fmt.Errorf("create item grpc client: %w", err)
	}

	// 2. SMTP (host/port mac dinh smtp.gmail.com:465, secure — giong email.module.ts).
	emailSvc := email.New(cfg.SMTPHost, cfg.SMTPPort, cfg.MailUser, cfg.MailPass, log)

	// 3. Queue handler + Redis Streams consumer.
	handler := queue.NewHandler(emailSvc, itemSvc, cfg.RabbitQueue, log)
	consumer := queue.NewConsumer(cfg.RedisURL, cfg.RabbitQueue, handler, log)

	// 4. HTTP healthcheck.
	hs := httpserver.NewHealthServer(log, cfg.HTTPPort)

	return &App{cfg: cfg, log: log, consumer: consumer, httpServer: hs, itemSvc: itemSvc}, nil
}

// Run chay Redis Streams consumer + HTTP song song. Tra loi khi mot trong hai
// loi, hoac ctx huy (SIGINT/SIGTERM).
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 2)
	go func() { errCh <- a.consumer.Run(ctx) }()
	go func() { errCh <- a.httpServer.Run(ctx) }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		<-errCh
		<-errCh
		return nil
	}
}

func (a *App) Shutdown(_ context.Context) error {
	a.log.Info("closing item grpc client")
	if err := a.itemSvc.Close(); err != nil {
		return err
	}
	return nil
}
