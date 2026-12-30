package config

import (
	"fmt"
	"os"
)

type Config struct {
	GRPCPort string
	HTTPPort string // healthcheck (TS: PORT, deploy.yml port 3004)
	PG       PGConfig
	PayURL   string
	DetuURL  string // TS .env.example có biến này; DeTuService chỉ được inject, không bao giờ gọi.
	RedisURL string
	Rabbit   RabbitConfig
	LogLevel string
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

type RabbitConfig struct {
	Service string
	URL     string
	Queue   string
}

func Load() (*Config, error) {
	cfg := &Config{
		// gRPC: USER_URL trong bản TS không có giá trị mặc định ở đâu
		// (chỉ env). Brief yêu cầu 50052 — khớp dãy Phase 1 (item 50053,
		// disciple 50054, game-data 50057).
		GRPCPort: getEnv("GRPC_PORT", "50052"),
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
		Rabbit: RabbitConfig{
			Service: os.Getenv("RABBIT_SERVICE"),
			URL:     os.Getenv("RABBIT_URL"),
			Queue:   os.Getenv("RABBIT_QUEUE"),
		},
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	if cfg.PG.Name == "" {
		return nil, fmt.Errorf("PG_NAME is required")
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
