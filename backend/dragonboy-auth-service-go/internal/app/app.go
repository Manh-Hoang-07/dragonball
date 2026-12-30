package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/DANG-PH/auth-service-go/internal/auth"
	"github.com/DANG-PH/auth-service-go/internal/auth/cache"
	"github.com/DANG-PH/auth-service-go/internal/auth/tokens"
	"github.com/DANG-PH/auth-service-go/internal/auth/mail"
	"github.com/DANG-PH/auth-service-go/internal/auth/postgres"
	"github.com/DANG-PH/auth-service-go/internal/auth/redisqueue"
	"github.com/DANG-PH/auth-service-go/internal/config"
	"github.com/DANG-PH/auth-service-go/internal/db"
	pb "github.com/DANG-PH/auth-service-go/internal/protocol/pb"
	grpcserver "github.com/DANG-PH/auth-service-go/internal/transport/grpcserver"
	httpserver "github.com/DANG-PH/auth-service-go/internal/transport/httpserver"

	"gorm.io/gorm"
)

type App struct {
	cfg        *config.Config
	log        *slog.Logger
	db         *gorm.DB
	svc        auth.Service
	grpcServer *grpcserver.Server
	httpServer *httpserver.HealthServer
	cronCancel context.CancelFunc
	cronDone   chan struct{}
	payClient  auth.PayClient
	userClient auth.UserClient
	cache      *cache.Cache
}

func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	// 1. Postgres (GORM + AutoMigrate khớp TS synchronize: true).
	db, err := db.Open(cfg.PG.DSN(), log)
	if err != nil {
		return nil, err
	}
	// Migrate chi khi PG_AUTOMIGRATE=true (mac dinh dung schema san co).
	if cfg.PGMigrate {
		if err := postgres.Migrate(db); err != nil {
			return nil, fmt.Errorf("migrate: %w", err)
		}
		log.Info("automigrate done")
	}

	// 2. Hạ tầng phụ: Redis (OTP/LOCK/blacklist) — REDIS_URL trống thì cache nil.
	var c *cache.Cache
	if cfg.HasRedis() {
		c, err = cache.New(cfg.RedisURL, cfg.CacheNS)
		if err != nil {
			return nil, fmt.Errorf("cache init: %w", err)
		}
		log.Info("redis connected", "url", cfg.RedisURL)
	} else {
		log.Warn("REDIS_URL empty: OTP/LOCK/blacklist disabled")
	}

	jwtMgr, err := tokens.New(cfg.JWTSecret)
	if err != nil {
		return nil, fmt.Errorf("jwt init: %w", err)
	}

	// 3. gRPC clients (PAY_URL / USER_URL trống -> nil client, service tự báo lỗi rõ).
	payClient, err := auth.NewPayClient(cfg.PayURL, cfg.InternalToken)
	if err != nil {
		return nil, fmt.Errorf("pay client: %w", err)
	}
	userClient, err := auth.NewUserClient(cfg.UserURL, cfg.InternalToken)
	if err != nil {
		return nil, fmt.Errorf("user client: %w", err)
	}

	// 4. Wire domain.
	repo := postgres.NewRepository(db)
	var payClientI auth.PayClient = auth.NoopPayClient{}
	if payClient != nil {
		payClientI = payClient
	}
	var userClientI auth.UserClient = auth.NoopUserClient{}
	if userClient != nil {
		userClientI = userClient
	}
	svc := auth.NewService(auth.Deps{
		Repo:  repo,
		JWT:   jwtMgr,
		Cache: c,
		Mailer: mail.New(mail.Config{
			User: cfg.Mail.User, Pass: cfg.Mail.Pass, Host: cfg.Mail.Host, Port: cfg.Mail.Port,
		}),
		EmailRMQ: redisqueue.New(cfg.RedisURL, cfg.Rabbit.EmailQueue, log),
		UserRMQ:  redisqueue.New(cfg.RedisURL, cfg.Rabbit.UserQueue, log),
		Pay:      payClientI,
		User:     userClientI,
		Log:      log,
		Google:   cfg.Google,
	})
	handler := auth.NewHandler(svc)

	// 5. gRPC + HTTP healthcheck.
	gs := grpcserver.NewServer(log, cfg.GRPCPort, cfg.InternalToken)
	pb.RegisterAuthServiceServer(gs.GRPC(), handler)
	hs := httpserver.NewHealthServer(log, cfg.HTTPPort)

	return &App{
		cfg: cfg, log: log, db: db, svc: svc,
		grpcServer: gs, httpServer: hs,
		payClient: payClientI, userClient: userClientI, cache: c,
	}, nil
}

// Run chạy gRPC + HTTP song song + cron outbox (5s poll + 30s recover stuck),
// khớp ScheduleModule của TS. Trả về khi 1 trong các server lỗi hoặc ctx hủy.
func (a *App) Run(ctx context.Context) error {
	cronCtx, cancel := context.WithCancel(ctx)
	a.cronCancel = cancel
	a.cronDone = make(chan struct{})
	go func() {
		defer close(a.cronDone)
		poll := time.NewTicker(5 * time.Second)
		recover := time.NewTicker(30 * time.Second)
		defer poll.Stop()
		defer recover.Stop()
		for {
			select {
			case <-cronCtx.Done():
				return
			case <-poll.C:
				a.svc.PollOutbox()
			case <-recover.C:
				a.svc.RecoverStuckProcessing()
			}
		}
	}()

	errCh := make(chan error, 2)
	go func() { errCh <- a.grpcServer.Run(ctx) }()
	go func() { errCh <- a.httpServer.Run(ctx) }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		<-errCh
		<-errCh
		if a.cronCancel != nil {
			a.cronCancel()
		}
		<-a.cronDone
		return nil
	}
}

func (a *App) Shutdown(_ context.Context) error {
	if a.cronCancel != nil {
		a.cronCancel()
		<-a.cronDone
	}
	if a.payClient != nil {
		_ = a.payClient.Close()
	}
	if a.userClient != nil {
		_ = a.userClient.Close()
	}
	if a.cache != nil {
		_ = a.cache.Close()
	}
	a.log.Info("closing db")
	if err := db.Close(a.db); err != nil { return err }
	return nil
}
