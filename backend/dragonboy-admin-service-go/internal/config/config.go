package config

import (
	"fmt"
	"net"
	"os"
	"strings"
)

// Config là cấu hình runtime của admin-service-go.
//
// Port: giữ nguyên bản TS (Dockerfile TS EXPOSE 3006/50056; main.ts dùng
// ADMIN_URL cho gRPC và PORT cho HTTP). Go template dùng GRPC_PORT/PORT,
// default 50056/3006. ADMIN_URL nếu có sẽ override GRPC_PORT (parse host:port).
//
// DB: TS dùng DB_*_POSTGRE (PostgreSQL, app.module.ts). Theo brief Go dùng
// PG_HOST/PG_PORT/PG_USER/PG_PASSWORD/PG_NAME (defaults localhost/5432/postgres,
// PG_NAME bắt buộc). DSN dạng keyword: host=... port=... user=... password=... dbname=... sslmode=disable.
type Config struct {
	GRPCPort string
	InternalToken string // GRPC_INTERNAL_TOKEN (xac thuc caller giua cac service)
	HTTPPort string // healthcheck (GET /health)

	PG PGConfig

	AuthURL string
	PayURL  string

	// Redis / cache (TS: REDIS_URL, NAME_SPACE_CACHE_KEY)
	RedisURL       string
	CacheNamespace string

	DomainBackend string

	// RabbitMQ (TS đăng ký queueClient trong PartnerModule nhưng không dùng
	// thực tế trong partner.service.ts — giữ env để tương thích, Go chưa wire).
	RabbitService string
	RabbitURL     string
	RabbitQueue   string

	TelegramBotToken string
	TelegramChatID   string

	DiscordWebhookURL string

	// PG_AUTOMIGRATE=true → GORM AutoMigrate 5 bảng admin (mặc định false:
	// schema lấy từ dump pg, tránh sửa schema production tự động).
	PGMigrate bool

	LogLevel string
}

type PGConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

func (d PGConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		d.Host, d.Port, d.User, d.Password, d.Name,
	)
}

func Load() (*Config, error) {
	cfg := &Config{
		GRPCPort:          getEnv("GRPC_PORT", "50056"),
	InternalToken: os.Getenv("GRPC_INTERNAL_TOKEN"),
		HTTPPort:          getEnv("PORT", "3006"),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		AuthURL:           os.Getenv("AUTH_URL"),
		PayURL:            os.Getenv("PAY_URL"),
		RedisURL:          os.Getenv("REDIS_URL"),
		CacheNamespace:    os.Getenv("NAME_SPACE_CACHE_KEY"),
		DomainBackend:     os.Getenv("DOMAIN_BACKEND"),
		RabbitService:     os.Getenv("RABBIT_SERVICE"),
		RabbitURL:         os.Getenv("RABBIT_URL"),
		RabbitQueue:       os.Getenv("RABBIT_QUEUE"),
		TelegramBotToken:  os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:    os.Getenv("TELEGRAM_CHAT_ID"),
		DiscordWebhookURL: os.Getenv("DISCORD_WEBHOOK_URL"),
		PGMigrate:         strings.EqualFold(os.Getenv("PG_AUTOMIGRATE"), "true"),
		PG: PGConfig{
			Host:     getEnv("PG_HOST", "localhost"),
			Port:     getEnv("PG_PORT", "5432"),
			User:     getEnv("PG_USER", "postgres"),
			Password: os.Getenv("PG_PASSWORD"),
			Name:     os.Getenv("PG_NAME"),
		},
	}

	// ADMIN_URL (TS) dạng "0.0.0.0:50056" hoặc "host:50056" — nếu set thì
	// lấy port từ đó, giữ nguyên hành vi main.ts.
	if v := os.Getenv("ADMIN_URL"); v != "" {
		if _, port, err := net.SplitHostPort(v); err == nil && port != "" {
			cfg.GRPCPort = port
		}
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
