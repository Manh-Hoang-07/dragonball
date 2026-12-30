package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	GRPCPort string
	InternalToken string // GRPC_INTERNAL_TOKEN (xac thuc caller giua cac service)
	HTTPPort string // healthcheck
	PG       PGConfig
	AuthURL  string // gRPC auth service (env AUTH_URL, bản TS: auth.module.ts)
	PGMigrate bool // PG_AUTOMIGRATE=true -> Migrate() khi khởi động
	LogLevel string
}

type PGConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// DSN PostgreSQL (pgx key=value format): host=... port=... user=...
// password=... dbname=... sslmode=disable.
func (d PGConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		d.Host, d.Port, d.User, d.Password, d.Name,
	)
}

func Load() (*Config, error) {
	cfg := &Config{
		// Bản TS không hardcode port: gRPC lấy từ SOCIAL_URL, HTTP từ PORT
		// (xem main.ts). Bản Go dùng mặc định theo yêu cầu port:
		// HTTP 3008 / gRPC 50058 (đổi bằng PORT / GRPC_PORT).
		GRPCPort: getEnv("GRPC_PORT", "50058"),
	InternalToken: os.Getenv("GRPC_INTERNAL_TOKEN"),
		HTTPPort: getEnv("PORT", "3008"), // healthcheck
		AuthURL:  os.Getenv("AUTH_URL"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
		PGMigrate: strings.EqualFold(os.Getenv("PG_AUTOMIGRATE"), "true"),
		PG: PGConfig{
			Host:     getEnv("PG_HOST", "localhost"),
			Port:     getEnv("PG_PORT", "5432"),
			User:     getEnv("PG_USER", "postgres"),
			Password: os.Getenv("PG_PASSWORD"),
			Name:     os.Getenv("PG_NAME"),
		},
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
