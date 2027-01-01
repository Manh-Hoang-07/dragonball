package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/DANG-PH/game-data-service-go/internal/config"
	"github.com/DANG-PH/game-data-service-go/internal/gamedata"
	gamedatapostgres "github.com/DANG-PH/game-data-service-go/internal/gamedata/postgres"
	"github.com/DANG-PH/game-data-service-go/internal/db"
	pb "github.com/DANG-PH/game-data-service-go/internal/protocol/pb"
	grpcserver "github.com/DANG-PH/game-data-service-go/internal/transport/grpcserver"
	httpserver "github.com/DANG-PH/game-data-service-go/internal/transport/httpserver"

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
		if err := gamedatapostgres.Migrate(db); err != nil {
			return nil, fmt.Errorf("migrate: %w", err)
		}
		log.Info("automigrate done")
	}

	// 2. Wire deps.
	repo := gamedatapostgres.NewRepository(db)
	svc := gamedata.NewService(repo)
	handler := gamedata.NewHandler(svc)

	// 3. gRPC server.
	gs := grpcserver.NewServer(log, cfg.GRPCPort, cfg.InternalToken)
	pb.RegisterGameDataServiceServer(gs.GRPC(), handler)

	// 4. HTTP healthcheck server + Dot 5 offline endpoints.
	hs := httpserver.NewHealthServer(log, cfg.HTTPPort)
	gamedata.NewOfflineHandler(svc).Register(hs.Mux())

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
	a.log.Info("closing db")
	if err := db.Close(a.db); err != nil {
		return err
	}
	return nil
}
