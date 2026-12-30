package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/DANG-PH/disciple-service-go/internal/config"
	"github.com/DANG-PH/disciple-service-go/internal/detu"
	detupostgres "github.com/DANG-PH/disciple-service-go/internal/detu/postgres"
	"github.com/DANG-PH/disciple-service-go/internal/db"
	pb "github.com/DANG-PH/disciple-service-go/internal/protocol/pb"
	grpcserver "github.com/DANG-PH/disciple-service-go/internal/transport/grpcserver"
	httpserver "github.com/DANG-PH/disciple-service-go/internal/transport/httpserver"

	"gorm.io/gorm"
)

type App struct {
	cfg        *config.Config
	log        *slog.Logger
	db         *gorm.DB
	grpcServer *grpcserver.Server
	httpServer *httpserver.HealthServer
}

func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	// 1. Open PostgreSQL qua internal/db (điểm mở DB duy nhất).
	db, err := db.Open(cfg.PG.DSN(), log)
	if err != nil {
		return nil, err
	}

	// AutoMigrate chỉ khi PG_AUTOMIGRATE=true (mặc định false: dùng schema sẵn có).
	if cfg.PGMigrate {
		if err := detupostgres.Migrate(db); err != nil {
			return nil, fmt.Errorf("migrate: %w", err)
		}
		log.Info("automigrate done")
	}

	// 2. Wire deps.
	repo := detupostgres.NewRepository(db)
	svc := detu.NewService(repo)
	handler := detu.NewHandler(svc)

	// 3. gRPC server.
	gs := grpcserver.NewServer(log, cfg.GRPCPort, cfg.InternalToken)
	pb.RegisterDeTuServiceServer(gs.GRPC(), handler)

	// 4. HTTP healthcheck server.
	hs := httpserver.NewHealthServer(log, cfg.HTTPPort)

	return &App{
		cfg:        cfg,
		log:        log,
		db:         db,
		grpcServer: gs,
		httpServer: hs,
	}, nil
}

// Run chạy gRPC + HTTP song song. Trả về khi 1 trong 2 lỗi hoặc ctx hủy.
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 2)

	go func() { errCh <- a.grpcServer.Run(ctx) }()
	go func() { errCh <- a.httpServer.Run(ctx) }()

	// Chờ lỗi từ 1 trong 2 server, hoặc ctx cancel.
	// Khi ctx hủy → cả 2 server sẽ tự graceful stop (vì cùng dùng ctx).
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		// Đợi cả 2 server stop xong.
		<-errCh
		<-errCh
		return nil
	}
}

func (a *App) Shutdown(_ context.Context) error {
	a.log.Info("closing db")
	if err := db.Close(a.db); err != nil {
		return err
	}
	return nil
}
