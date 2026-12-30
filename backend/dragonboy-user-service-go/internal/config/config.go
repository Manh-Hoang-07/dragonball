package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	GRPCPort string
	InternalToken string // GRPC_INTERNAL_TOKEN (xac thuc caller giua cac service)
	HTTPPort string // healthcheck (TS: PORT, deploy.yml port 3004)
	PG       PGConfig
	PayURL   string
	DetuURL  string // TS .env.example có biến này; DeTuService chỉ được inject, không bao giờ gọi.
	RedisURL string
	Rabbit   QueueConfig
	LogLevel string
	PGMigrate bool // PG_AUTOMIGRATE=true -> Migrate() khi khá»Ÿi Ä‘á»™ng
}

type PGConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// DSN theo yêu cầu port: PostgreSQL (không MySQL).
func (d PGConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		d.Host, d.Port, d.User, d.Password, d.Name,
	)
}

// QueueConfig — Redis Stream cho event UserProfileUpdated (consumer ở
// internal/transport/redisqueue). Tên biến giữ nguyên RABBIT_* cho tương
// thích .env cũ; Queue là tên stream (mặc định "user_events").
type QueueConfig struct {
	Service string // RABBIT_SERVICE (chỉ giữ tên)
	URL     string // RABBIT_URL (không còn dùng — giữ cho tương thích)
	Queue   string // RABBIT_QUEUE — tên Redis Stream
}

func Load() (*Config, error) {
	cfg := &Config{
		// gRPC: USER_URL trong bản TS không có giá trị mặc định ở đâu
		// (chỉ env). Brief yêu cầu 50052 — khớp dãy Phase 1 (item 50053,
		// disciple 50054, game-data 50057).
		GRPCPort: getEnv("GRPC_PORT", "50052"),
	InternalToken: os.Getenv("GRPC_INTERNAL_TOKEN"),
		HTTPPort: getEnv("PORT", "3004"), // khớp deploy.yml (port 3004)
		PG: PGConfig{
			Host:     getEnv("PG_HOST", "localhost"),
			Port:     getEnv("PG_PORT", "5432"),
			User:     getEnv("PG_USER", "postgres"),
			Password: os.Getenv("PG_PASSWORD"),
			Name:     os.Getenv("PG_NAME"),
		},
		PayURL:   os.Getenv("PAY_URL"),
		DetuURL:  os.Getenv("DETU_URL"),
		RedisURL: os.Getenv("REDIS_URL"),
		Rabbit: QueueConfig{
			Service: os.Getenv("RABBIT_SERVICE"),
			URL:     os.Getenv("RABBIT_URL"),
			Queue:   getEnv("RABBIT_QUEUE", "user_events"),
		},
		LogLevel: getEnv("LOG_LEVEL", "info"),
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
