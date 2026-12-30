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
	// PGMigrate: PG_AUTOMIGRATE=true → gọi postgres.Migrate(db) khi khởi động
	// (mặc định false: dùng schema đã có sẵn trong DB).
	PGMigrate bool
	LogLevel  string
}

type PGConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// DSN dạng keyword của PostgreSQL (pgx): host=... port=... user=...
// password=... dbname=... sslmode=disable.
func (d PGConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		d.Host, d.Port, d.User, d.Password, d.Name,
	)
}

func Load() (*Config, error) {
	cfg := &Config{
		// Chốt mới cho bản Go (bản TS không có port mặc định):
		// HTTP 3007 / gRPC 50057.
		GRPCPort:  getEnv("GRPC_PORT", "50057"),
	InternalToken: os.Getenv("GRPC_INTERNAL_TOKEN"),
		HTTPPort:  getEnv("PORT", "3007"), // healthcheck/metrics
		LogLevel:  getEnv("LOG_LEVEL", "info"),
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
