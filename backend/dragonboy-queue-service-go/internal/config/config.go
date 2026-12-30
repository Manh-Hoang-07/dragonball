// Package config doc cac bien moi truong cua queue-service.
//
// Transport da chuyen tu RabbitMQ sang Redis Streams: REDIS_URL la bat
// buoc, RABBIT_QUEUE la ten stream (mac dinh "email_queue"). Cac ten
// RABBIT_* con lai chi giu cho tuong thich .env cu.
// Ban TS khong co HTTP port (chi la RMQ microservice) nen PORT la
// them moi duy nhat, dung cho GET /health. SMTP_HOST/SMTP_PORT mac dinh giong
// gia tri hardcode trong email.module.ts (smtp.gmail.com:465, secure).
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	HTTPPort string // healthcheck (/health)

	RedisURL      string // REDIS_URL — bat buoc (Redis Streams)
	RabbitURL     string // RABBIT_URL (không còn dùng — giữ cho tương thích)
	RabbitQueue   string // RABBIT_QUEUE — tên Redis Stream (mac dinh "email_queue")
	RabbitService string // RABBIT_SERVICE (chi giu ten)

	SMTPHost string
	SMTPPort int
	MailUser string
	MailPass string

	ItemURL string // gRPC item-service (TS: process.env.ITEM_URL)
	InternalToken string // GRPC_INTERNAL_TOKEN (xac thuc caller giua cac service)

	LogLevel string
}

func Load() (*Config, error) {
	cfg := &Config{
		// TS khong co HTTP port; 3008 la port trong khoang chua dung
		// (3002 disciple, 3003 item, 3007 game-data).
		HTTPPort: getEnv("PORT", "3008"),

		RedisURL:      os.Getenv("REDIS_URL"),
		RabbitURL:     os.Getenv("RABBIT_URL"),
		RabbitQueue:   getEnv("RABBIT_QUEUE", "email_queue"),
		RabbitService: getEnv("RABBIT_SERVICE", "queue-service"),

		SMTPHost: getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort: getEnvInt("SMTP_PORT", 465),
		MailUser: os.Getenv("MAIL_USER"),
		MailPass: os.Getenv("MAIL_PASS"),

		ItemURL:  os.Getenv("ITEM_URL"),
		InternalToken: os.Getenv("GRPC_INTERNAL_TOKEN"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	for name, v := range map[string]string{
		"REDIS_URL":    cfg.RedisURL,
		"RABBIT_QUEUE": cfg.RabbitQueue,
		"MAIL_USER":    cfg.MailUser,
		"MAIL_PASS":    cfg.MailPass,
		"ITEM_URL":     cfg.ItemURL,
	} {
		if v == "" {
			return nil, fmt.Errorf("%s is required", name)
		}
	}
	if cfg.InternalToken == "" {
		return nil, fmt.Errorf("GRPC_INTERNAL_TOKEN is required")
	}
	if cfg.SMTPPort <= 0 {
		return nil, fmt.Errorf("SMTP_PORT must be a positive integer, got %d", cfg.SMTPPort)
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
