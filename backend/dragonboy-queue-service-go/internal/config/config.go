// Package config doc cac bien moi truong cua queue-service.
//
// Giu nguyen ten bien tu ban TypeScript (dragonboy-queue-service/.env.example
// va src/*): RABBIT_SERVICE, RABBIT_URL, RABBIT_QUEUE, MAIL_USER, MAIL_PASS,
// ITEM_URL. Ban TS khong co HTTP port (chi la RMQ microservice) nen PORT la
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

	RabbitURL     string
	RabbitQueue   string
	RabbitService string // ten client RMQ (TS: @Inject(String(process.env.RABBIT_SERVICE)))

	SMTPHost string
	SMTPPort int
	MailUser string
	MailPass string

	ItemURL string // gRPC item-service (TS: process.env.ITEM_URL)

	LogLevel string
}

func Load() (*Config, error) {
	cfg := &Config{
		// TS khong co HTTP port; 3008 la port trong khoang chua dung
		// (3002 disciple, 3003 item, 3007 game-data).
		HTTPPort: getEnv("PORT", "3008"),

		RabbitURL:     os.Getenv("RABBIT_URL"),
		RabbitQueue:   os.Getenv("RABBIT_QUEUE"),
		RabbitService: os.Getenv("RABBIT_SERVICE"),

		SMTPHost: getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort: getEnvInt("SMTP_PORT", 465),
		MailUser: os.Getenv("MAIL_USER"),
		MailPass: os.Getenv("MAIL_PASS"),

		ItemURL:  os.Getenv("ITEM_URL"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	for name, v := range map[string]string{
		"RABBIT_URL":     cfg.RabbitURL,
		"RABBIT_QUEUE":   cfg.RabbitQueue,
		"RABBIT_SERVICE": cfg.RabbitService,
		"MAIL_USER":      cfg.MailUser,
		"MAIL_PASS":      cfg.MailPass,
		"ITEM_URL":       cfg.ItemURL,
	} {
		if v == "" {
			return nil, fmt.Errorf("%s is required", name)
		}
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
