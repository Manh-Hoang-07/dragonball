package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/DANG-PH/pay-service-go/internal/config"
	"github.com/DANG-PH/pay-service-go/internal/finance"
	financepostgres "github.com/DANG-PH/pay-service-go/internal/finance/postgres"
	"github.com/DANG-PH/pay-service-go/internal/pay"
	paypostgres "github.com/DANG-PH/pay-service-go/internal/pay/postgres"
	pb "github.com/DANG-PH/pay-service-go/internal/protocol/pb"
	grpcserver "github.com/DANG-PH/pay-service-go/internal/transport/grpc"
	httpserver "github.com/DANG-PH/pay-service-go/internal/transport/http"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// financeRecorderAdapter gắn finance.Service vào pay.FinanceRecorder
// (pay.handleCassoTransaction gọi createFinanceRecord {userId, type:"NAP", amount}).
type financeRecorderAdapter struct{ svc finance.Service }

func (a financeRecorderAdapter) RecordNap(ctx context.Context, userID int32, amount int64) error {
	_, err := a.svc.CreateFinanceRecord(ctx, userID, "NAP", float64(amount))
	return err
}

type App struct {
	cfg        *config.Config
	log        *slog.Logger
	db         *gorm.DB
	grpcServer *grpcserver.Server
	httpServer *httpserver.Server
}

func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	// 1. Open PostgreSQL (driver gorm.io/driver/postgres, pgx stdlib).
	db, err := gorm.Open(postgres.Open(cfg.PG.DSN()), &gorm.Config{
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
	log.Info("db connected", "host", cfg.PG.Host, "name", cfg.PG.Name)

	// 2. Wire deps: finance trước vì pay dùng nó trong webhook.
	financeRepo := financepostgres.NewRepository(db)
	financeSvc := finance.NewService(financeRepo)
	financeHandler := finance.NewHandler(financeSvc)

	payRepo := paypostgres.NewRepository(db)
	paySvc := pay.NewService(payRepo, financeRecorderAdapter{svc: financeSvc}, log)
	payHandler := pay.NewHandler(paySvc)

	// 3. gRPC server: đăng ký CẢ HAI service (PayService 5 RPC + FinanceService 4 RPC).
	gs := grpcserver.NewServer(log, cfg.GRPCPort)
	pb.RegisterPayServiceServer(gs.GRPC(), payHandler)
	pb.RegisterFinanceServiceServer(gs.GRPC(), financeHandler)

	// 4. HTTP server: /, /health + POST /webhook/casso (rawBody + signature).
	webhook := pay.NewWebhookHandler(paySvc, cfg.WebhookKey)
	hs := httpserver.NewServer(log, cfg.HTTPPort, webhook)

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
	if sqlDB, err := a.db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	return nil
}
