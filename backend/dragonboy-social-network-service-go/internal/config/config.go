package config

import (
	"fmt"
	"os"
)

type Config struct {
	GRPCPort string
	HTTPPort string // healthcheck
	DB       DBConfig
	AuthURL  string // gRPC auth service (env AUTH_URL, bản TS: auth.module.ts)
	LogLevel string
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// DSN PostgreSQL (pgx key=value format): host=... port=... user=...
// password=... dbname=... sslmode=disable.
func (d DBConfig) DSN() string {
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
		HTTPPort: getEnv("PORT", "3008"), // healthcheck
		AuthURL:  os.Getenv("AUTH_URL"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
		DB: DBConfig{
			Host:     getEnv("PG_HOST", "localhost"),
			Port:     getEnv("PG_PORT", "5432"),
			User:     getEnv("PG_USER", "postgres"),
			Password: os.Getenv("PG_PASSWORD"),
			Name:     os.Getenv("PG_NAME"),
		},
	}

	if cfg.DB.Name == "" {
		return nil, fmt.Errorf("PG_NAME is required")
	}
	if cfg.DB.User == "" {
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
