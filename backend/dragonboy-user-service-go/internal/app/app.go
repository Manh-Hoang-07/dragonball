package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/DANG-PH/user-service-go/internal/config"
	pb "github.com/DANG-PH/user-service-go/internal/protocol/pb"
	grpcserver "github.com/DANG-PH/user-service-go/internal/transport/grpc"
	httpserver "github.com/DANG-PH/user-service-go/internal/transport/http"
	"github.com/DANG-PH/user-service-go/internal/transport/rmq"
	"github.com/DANG-PH/user-service-go/internal/user"
	userpg "github.com/DANG-PH/user-service-go/internal/user/postgres"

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
	rmq        *rmq.Consumer
	poller     *rmq.Poller
}

func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	// 1. Open PostgreSQL (thay MySQL của bản TS).
	db, err := gorm.Open(postgres.Open(cfg.PG.DSN()), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect pg: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	log.Info("pg connected", "host", cfg.PG.Host, "name", cfg.PG.Name)

	// Schema fallback từ @Entity TS (dump PG không có bảng user).
	if err := userpg.Migrate(db); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	// 2. Wire deps.
	repo := userpg.NewRepository(db)
	payClient, err := user.NewPayClient(cfg.PayURL)
	if err != nil {
		return nil, fmt.Errorf("pay client: %w", err)
	}
	if payClient == nil {
		log.Warn("PAY_URL empty — pay calls will fail (cron retries forever)")
	}
	svc := user.NewService(repo, payClient, user.NewRedisDel(cfg.RedisURL, log), log)
	handler := user.NewHandler(svc)

	// 3. gRPC server.
	gs := grpcserver.NewServer(log, cfg.GRPCPort)
	pb.RegisterUserServiceServer(gs.GRPC(), handler)

	// 4. HTTP healthcheck server (TS: PORT / deploy.yml 3004).
	hs := httpserver.NewHealthServer(log, cfg.HTTPPort)

	// 5. RMQ consumer + outbox cron poller.
	consumer := rmq.NewConsumer(cfg.Rabbit.URL, cfg.Rabbit.Queue, svc, log)
	poller := rmq.NewPoller(svc, log)

	return &App{
		cfg: cfg, log: log, db: db,
		grpcServer: gs, httpServer: hs, rmq: consumer, poller: poller,
	}, nil
}

// Run chạy gRPC + HTTP + RMQ consumer + outbox poller song song.
// Trả về khi 1 trong 4 lỗi hoặc ctx hủy. Khi ctx hủy → tất cả graceful stop.
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 4)

	go func() { errCh <- a.grpcServer.Run(ctx) }()
	go func() { errCh <- a.httpServer.Run(ctx) }()
	go func() { errCh <- a.rmq.Run(ctx) }()
	go func() { errCh <- a.poller.Run(ctx) }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		// Đợi cả 4 component dừng xong.
		for i := 0; i < 4; i++ {
			<-errCh
		}
		return nil
	}
}

func (a *App) Shutdown(_ context.Context) error {
	a.log.Info("closing db")
	if sqlDB, err := a.db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	return nil
}
