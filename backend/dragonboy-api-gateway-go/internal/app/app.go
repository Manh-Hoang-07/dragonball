// Package app wire gateway Go: config â†’ clients (gRPC) â†’ Redis (náº¿u cÃ³) â†’
// RMQ (náº¿u cÃ³) â†’ HTTP server. Gateway khÃ´ng má»Ÿ DB â€” downstream giá»¯ dá»¯ liá»‡u.
package app

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/DANG-PH/api-gateway-go/internal/config"
	"github.com/DANG-PH/api-gateway-go/internal/gateway"
	"github.com/DANG-PH/api-gateway-go/internal/gateway/clients"
)

type App struct {
	cfg     *config.Config
	log     *slog.Logger
	clients *clients.Clients
	handler *gateway.Handler
	srv     *http.Server
}

func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	urls := map[string]string{
		"auth":      cfg.AuthURL,
		"user":      cfg.UserURL,
		"item":      cfg.ItemURL,
		"detu":      cfg.DetuURL,
		"pay":       cfg.PayURL,
		"admin":     cfg.AdminURL,
		"social":    cfg.SocialURL,
		"game-data": cfg.GameDataURL,
	}
	cl := clients.New(log, urls, cfg.NamespaceCache, cfg.GrpcInternalToken)

	var rc *redis.Client
	if cfg.RedisURL != "" {
		opt, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			return nil, err
		}
		rc = redis.NewClient(opt)
		if err := rc.Ping(context.Background()).Err(); err != nil {
			log.Warn("redis ping failed, continuing without redis", "err", err)
			_ = rc.Close()
			rc = nil
		}
	}

	var rq *gateway.RedisQueue
	if cfg.RedisURL != "" {
		r, err := gateway.NewRedisQueue(cfg.RedisURL, cfg.RabbitGameQueue, log)
		if err != nil {
			log.Warn("redisqueue connect failed, continuing without redisqueue", "err", err)
		} else {
			rq = r
		}
	}

	authn, err := gateway.NewAuthenticator(cfg.JWTSecret)
	if err != nil {
		return nil, err
	}
	h := gateway.NewHandler(log, cl, authn, rc, rq, cfg.R2PublicDomain, cfg.R2Bucket, cfg.GameDataHTTPURL)
	srv := &http.Server{
		Addr:              net.JoinHostPort("", cfg.Port),
		Handler:           h.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return &App{cfg: cfg, log: log, clients: cl, handler: h, srv: srv}, nil
}

func (a *App) Run(ctx context.Context) error {
	// Cron leaderboard: cacheTop má»—i 30s (TS @Cron EVERY_30_SECONDS).
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				a.handler.CacheTop(context.Background())
			}
		}
	}()
	a.log.Info("gateway listening", "addr", a.srv.Addr)
	if err := a.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (a *App) Shutdown(ctx context.Context) error {
	if err := a.srv.Shutdown(ctx); err != nil {
		return err
	}
	if a.clients != nil {
		_ = a.clients.Close()
	}
	return nil
}
