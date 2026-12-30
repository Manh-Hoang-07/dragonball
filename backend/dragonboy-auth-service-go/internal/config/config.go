package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	GRPCPort  string
	InternalToken string // GRPC_INTERNAL_TOKEN (xac thuc caller giua cac service)
	HTTPPort  string // healthcheck (TS: PORT, deploy port 3001)
	PG        PGConfig
	Mail      MailConfig
	PayURL    string
	UserURL   string
	JWTSecret string
	Rabbit    QueueConfig
	RedisURL  string
	CacheNS   string // NAME_SPACE_CACHE_KEY (TS CacheModule namespace)
	Google    GoogleConfig
	LogLevel  string
	PGMigrate bool // PG_AUTOMIGRATE=true -> Migrate() khi khá»Ÿi Ä‘á»™ng
}

type PGConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// DSN PostgreSQL (bản TS dùng MySQL; port Go dùng Postgres theo quyết định).
func (d PGConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		d.Host, d.Port, d.User, d.Password, d.Name,
	)
}

type MailConfig struct {
	User string
	Pass string
	Host string // TS: smtp.gmail.com
	Port int    // TS: 465
}

// QueueConfig — 2 stream Redis riêng: email queue (queue-service consumer)
// và user queue ('UserProfileUpdated'). Tên biến giữ nguyên RABBIT_* để
// tương thích .env cũ; giá trị là tên stream (vd. "email_queue").
// Transport đã chuyển từ RabbitMQ sang Redis Streams (XADD/XREADGROUP).
type QueueConfig struct {
	EmailClientName string // RABBIT_SERVICE (chỉ để giữ tên)
	EmailURL        string // RABBIT_URL (không còn dùng — giữ cho tương thích)
	EmailQueue      string // RABBIT_QUEUE — tên Redis Stream cho email
	UserClientName  string // RABBIT_USER_SERVICE (chỉ để giữ tên)
	UserQueue       string // RABBIT_USER_QUEUE — tên Redis Stream cho user events
}

// GoogleConfig — audience khác theo platform (khớp verifyGoogleToken TS).
type GoogleConfig struct {
	ClientID     string // GOOGLE_CLIENT_ID — platform != "game"
	GameClientID string // GOOGLE_GAME_CLIENT_ID — platform == "game"
}

func Load() (*Config, error) {
	cfg := &Config{
		// TS dùng AUTH_URL (addr đầy đủ) và PORT; Go dùng port thuần như các service khác.
		GRPCPort: getEnv("GRPC_PORT", "50051"),
	InternalToken: os.Getenv("GRPC_INTERNAL_TOKEN"),
		HTTPPort: getEnv("PORT", "3001"),
		PG: PGConfig{
			Host:     getEnv("PG_HOST", "localhost"),
			Port:     getEnv("PG_PORT", "5432"),
			User:     getEnv("PG_USER", "postgres"),
			Password: os.Getenv("PG_PASSWORD"),
			Name:     os.Getenv("PG_NAME"),
		},
		Mail: MailConfig{
			User: os.Getenv("MAIL_USER"),
			Pass: os.Getenv("MAIL_PASS"),
			Host: getEnv("MAIL_HOST", "smtp.gmail.com"),
			Port: atoi(getEnv("MAIL_PORT", "465"), 465),
		},
		PayURL:    os.Getenv("PAY_URL"),
		UserURL:   os.Getenv("USER_URL"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		Rabbit: QueueConfig{
			EmailClientName: os.Getenv("RABBIT_SERVICE"),
			EmailURL:        os.Getenv("RABBIT_URL"),
			EmailQueue:      getEnv("RABBIT_QUEUE", "email_queue"),
			UserClientName:  os.Getenv("RABBIT_USER_SERVICE"),
			UserQueue:       getEnv("RABBIT_USER_QUEUE", "user_events"),
		},
		RedisURL: os.Getenv("REDIS_URL"),
		CacheNS:  os.Getenv("NAME_SPACE_CACHE_KEY"),
		Google: GoogleConfig{
			ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
			GameClientID: os.Getenv("GOOGLE_GAME_CLIENT_ID"),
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
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func atoi(s string, def int) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return def
		}
		n = n*10 + int(c-'0')
	}
	if n == 0 {
		return def
	}
	return n
}

// Stream chỉ publish khi có REDIS_URL và tên stream không trống.
func (c *Config) HasEmailQueue() bool {
	return strings.TrimSpace(c.RedisURL) != "" && strings.TrimSpace(c.Rabbit.EmailQueue) != ""
}

func (c *Config) HasUserQueue() bool {
	return strings.TrimSpace(c.RedisURL) != "" && strings.TrimSpace(c.Rabbit.UserQueue) != ""
}

func (c *Config) HasRedis() bool { return strings.TrimSpace(c.RedisURL) != "" }
