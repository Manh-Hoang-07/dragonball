// Package app wire toÃ n bá»™ dependency cá»§a admin-service-go:
// GORM PostgreSQL (PG_*), Redis, gRPC clients auth/pay, 3 handler
// (Editor/Cashier/Partner), HTTP /health, vÃ  outbox processor
// (pollOutbox 5s + recoverStuckProcessing 30s â€” Cron cá»§a TS).
package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/DANG-PH/admin-service-go/internal/alerts"
	"github.com/DANG-PH/admin-service-go/internal/cashier"
	cashierpg "github.com/DANG-PH/admin-service-go/internal/cashier/postgres"
	"github.com/DANG-PH/admin-service-go/internal/clients/auth"
	"github.com/DANG-PH/admin-service-go/internal/clients/pay"
	"github.com/DANG-PH/admin-service-go/internal/config"
	"github.com/DANG-PH/admin-service-go/internal/editor"
	editorpg "github.com/DANG-PH/admin-service-go/internal/editor/postgres"
	outboxpg "github.com/DANG-PH/admin-service-go/internal/outbox/postgres"
	"github.com/DANG-PH/admin-service-go/internal/partner"
	partnerpg "github.com/DANG-PH/admin-service-go/internal/partner/postgres"
	pb "github.com/DANG-PH/admin-service-go/internal/protocol/pb"
	"github.com/DANG-PH/admin-service-go/internal/redis"
	sagapg "github.com/DANG-PH/admin-service-go/internal/saga/postgres"
	grpcserver "github.com/DANG-PH/admin-service-go/internal/transport/grpc"
	httpserver "github.com/DANG-PH/admin-service-go/internal/transport/http"

	_ "github.com/jackc/pgx/v5/stdlib" // driver cho gorm postgres

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type App struct {
	cfg        *config.Config
	log        *slog.Logger
	db         *gorm.DB
	grpcServer *grpcserver.Server
	httpServer *httpserver.HealthServer
	partnerSvc partner.Service
	closeFns   []func() error
}

func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	// 1. Open PostgreSQL (GORM + pgx stdlib).
	db, err := gorm.Open(postgres.Open(cfg.DB.DSN()), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect db: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	log.Info("db connected", "host", cfg.DB.Host, "name", cfg.DB.Name)

	// AutoMigrate chá»‰ khi PG_AUTOMIGRATE=true (máº·c Ä‘á»‹nh dÃ¹ng schema tá»« dump).
	if cfg.PGMigrate {
		if err := db.AutoMigrate(
			&editorpg.PostModel{}, &cashierpg.WithdrawModel{},
			&partnerpg.AccountModel{}, &outboxpg.EventModel{}, &sagapg.StateModel{},
		); err != nil {
			return nil, fmt.Errorf("automigrate: %w", err)
		}
		log.Info("automigrate done")
	}

	// 2. Redis (REDIS_URL) â€” báº¯t buá»™c cho partner pending token + saga lock
	// vÃ  cache rut_tien cá»§a cashier.
	redisStore, err := redis.New(cfg.RedisURL)
	if err != nil {
		return nil, err
	}

	// 3. gRPC clients downstream.
	authClient, err := auth.New(cfg.AuthURL)
	if err != nil {
		return nil, err
	}
	payClient, err := pay.New(cfg.PayURL)
	if err != nil {
		return nil, err
	}

	// 4. Repos + services.
	editorSvc := editor.NewService(editorpg.NewRepository(db))
	cashierSvc := cashier.NewService(
		cashierpg.NewRepository(db), payClient, redisStore,
		alerts.NewTelegram(cfg.TelegramBotToken, cfg.TelegramChatID),
	)
	partnerSvc := partner.NewService(
		partnerpg.NewRepository(db),
		outboxpg.NewRepository(db),
		sagapg.NewRepository(db),
		authClient, payClient, redisStore,
		alerts.NewDiscord(cfg.DiscordWebhookURL),
		cfg.DomainBackend,
	)

	// 5. gRPC server â€” register 3 service (admin.controller.ts).
	gs := grpcserver.NewServer(log, cfg.GRPCPort)
	pb.RegisterEditorServiceServer(gs.GRPC(), editor.NewHandler(editorSvc))
	pb.RegisterCashierServiceServer(gs.GRPC(), cashier.NewHandler(cashierSvc))
	pb.RegisterPartnerServiceServer(gs.GRPC(), partner.NewHandler(partnerSvc))

	// 6. HTTP healthcheck server.
	hs := httpserver.NewHealthServer(log, cfg.HTTPPort)

	return &App{
		cfg: cfg, log: log, db: db,
		grpcServer: gs, httpServer: hs, partnerSvc: partnerSvc,
		closeFns: []func() error{authClient.Close, payClient.Close, redisStore.Close},
	}, nil
}

// Run cháº¡y gRPC + HTTP + outbox processor song song.
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 3)
	go func() { errCh <- a.grpcServer.Run(ctx) }()
	go func() { errCh <- a.httpServer.Run(ctx) }()
	go a.runOutboxProcessor(ctx)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		// Äá»£i 2 server stop xong (outbox processor tá»± dá»«ng theo ctx).
		<-errCh
		<-errCh
		return nil
	}
}

// runOutboxProcessor mirror ScheduleModule cron cá»§a TS:
//   - pollOutbox: @Cron(CronExpression.EVERY_5_SECONDS)
//   - recoverStuckProcessing: @Cron('*/30 * * * * *') (má»—i 30 giÃ¢y)
func (a *App) runOutboxProcessor(ctx context.Context) {
	pollTicker := time.NewTicker(5 * time.Second)
	defer pollTicker.Stop()
	recoverTicker := time.NewTicker(30 * time.Second)
	defer recoverTicker.Stop()
	// Tick ngay láº§n Ä‘áº§u (TS cron cháº¡y theo lá»‹ch; Go tick Ä‘áº§u sau 5s lÃ  á»•n,
	// nhÆ°ng gá»i ngay Ä‘á»ƒ startup khÃ´ng bá» sÃ³t event PENDING cÅ©).
	_ = a.partnerSvc.PollOutbox(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-pollTicker.C:
			if err := a.partnerSvc.PollOutbox(ctx); err != nil {
				a.log.Error("pollOutbox failed", "err", err)
			}
		case <-recoverTicker.C:
			if err := a.partnerSvc.RecoverStuck(ctx); err != nil {
				a.log.Error("recoverStuckProcessing failed", "err", err)
			}
		}
	}
}

func (a *App) Shutdown(_ context.Context) error {
	for _, fn := range a.closeFns {
		_ = fn()
	}
	a.log.Info("closing db")
	if sqlDB, err := a.db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	return nil
}
