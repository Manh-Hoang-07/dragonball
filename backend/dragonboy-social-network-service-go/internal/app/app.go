package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/DANG-PH/social-network-service-go/internal/clients/auth"
	"github.com/DANG-PH/social-network-service-go/internal/config"
	"github.com/DANG-PH/social-network-service-go/internal/db"
	pb "github.com/DANG-PH/social-network-service-go/internal/protocol/pb"
	"github.com/DANG-PH/social-network-service-go/internal/socialnetwork"
	socialnetworkpostgres "github.com/DANG-PH/social-network-service-go/internal/socialnetwork/postgres"
	grpcserver "github.com/DANG-PH/social-network-service-go/internal/transport/grpcserver"
	httpserver "github.com/DANG-PH/social-network-service-go/internal/transport/httpserver"

	"gorm.io/gorm"
)

type App struct {
	cfg        *config.Config
	log        *slog.Logger
	db         *gorm.DB
	authClient *auth.Client // nil khi AUTH_URL rỗng
	grpcServer *grpcserver.Server
	httpServer *httpserver.HealthServer
}

func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	// 1. Open DB (PostgreSQL qua pgx stdlib, driver GORM postgres).
	db, err := db.Open(cfg.PG.DSN(), log)
	if err != nil {
		return nil, err
	}
	log.Info("db connected", "host", cfg.PG.Host, "name", cfg.PG.Name)

	// Migrate chá»‰ khi PG_AUTOMIGRATE=true (máº·c Ä‘á»‹nh dÃ¹ng schema sáºµn cÃ³).
	if cfg.PGMigrate {
		if err := socialnetworkpostgres.Migrate(db); err != nil {
			return nil, fmt.Errorf("migrate: %w", err)
		}
		log.Info("automigrate done")
	}

	// 2. Auth gRPC client (bản TS: AuthModule -> AUTH_URL).
	// Không bắt buộc: service vẫn chạy được, các RPC cần avatar sẽ trả
	// realname/avatar rỗng thay vì lỗi — khớp hành vi khi auth không trả
	// về record nào trong TS (avatarMap fallback '').
	var authClient *auth.Client
	if cfg.AuthURL != "" {
		authClient, err = auth.New(cfg.AuthURL, cfg.InternalToken)
		if err != nil {
			return nil, fmt.Errorf("auth client: %w", err)
		}
		log.Info("auth client connected", "url", cfg.AuthURL)
	} else {
		log.Warn("AUTH_URL not set, avatar lookups will be empty")
	}

	// 3. Wire deps.
	repo := socialnetworkpostgres.NewRepository(db)
	var auth socialnetwork.AuthClient
	if authClient != nil {
		auth = authClient
	}
	svc := socialnetwork.NewService(repo, auth)
	handler := socialnetwork.NewHandler(svc)

	// 4. gRPC server.
	gs := grpcserver.NewServer(log, cfg.GRPCPort, cfg.InternalToken)
	pb.RegisterSocialNetworkServiceServer(gs.GRPC(), handler)

	// 5. HTTP healthcheck server.
	hs := httpserver.NewHealthServer(log, cfg.HTTPPort)

	return &App{
		cfg:        cfg,
		log:        log,
		db:         db,
		authClient: authClient,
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
	if a.authClient != nil {
		if err := a.authClient.Close(); err != nil {
			a.log.Warn("auth client close failed", "err", err)
		}
	}
	if err := db.Close(a.db); err != nil { return err }
	return nil
}
