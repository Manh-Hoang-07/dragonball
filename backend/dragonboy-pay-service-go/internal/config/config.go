package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	GRPCPort string
	InternalToken string // GRPC_INTERNAL_TOKEN (xac thuc caller giua cac service)
	HTTPPort string // healthcheck + webhook
	PG       PGConfig
	// WebhookKey: secret dùng verify chữ ký Casso (TS: process.env.WEBHOOK_KEY).
	// METRICS_PORT của TS (Prometheus riêng) không được port: không có metrics
	// trong bản Go, xem báo cáo.
	WebhookKey string
	PGMigrate  bool // PG_AUTOMIGRATE=true -> Migrate() khi khá»Ÿi Ä‘á»™ng
	LogLevel   string
}

type PGConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// DSN theo yêu cầu chuyển sang PostgreSQL:
// host=... port=... user=... password=... dbname=... sslmode=disable
func (d PGConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		d.Host, d.Port, d.User, d.Password, d.Name,
	)
}

func Load() (*Config, error) {
	cfg := &Config{
		// Giữ nguyên port của bản TS: HTTP PORT ?? 3005, gRPC cứng 0.0.0.0:50055.
		GRPCPort: getEnv("GRPC_PORT", "50055"),
	InternalToken: os.Getenv("GRPC_INTERNAL_TOKEN"),
		HTTPPort: getEnv("PORT", "3005"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
		PG: PGConfig{
			Host:     getEnv("PG_HOST", "localhost"),
			Port:     getEnv("PG_PORT", "5432"),
			User:     getEnv("PG_USER", "postgres"),
			Password: os.Getenv("PG_PASSWORD"),
			Name:     os.Getenv("PG_NAME"),
		},
		WebhookKey: os.Getenv("WEBHOOK_KEY"),
		PGMigrate: strings.EqualFold(os.Getenv("PG_AUTOMIGRATE"), "true"),
	}

	if cfg.PG.Name == "" {
		return nil, fmt.Errorf("PG_NAME is required")
	}
	if cfg.InternalToken == "" {
		return nil, fmt.Errorf("GRPC_INTERNAL_TOKEN is required")
	}
	if cfg.PG.User == "" {
		return nil, fmt.Errorf("PG_USER is required")
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
