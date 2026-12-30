package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	GRPCPort  string
	HTTPPort  string // healthcheck (TS: PORT, deploy port 3001)
	PG        PGConfig
	Mail      MailConfig
	PayURL    string
	UserURL   string
	JWTSecret string
	Rabbit    RabbitConfig
	RedisURL  string
	CacheNS   string // NAME_SPACE_CACHE_KEY (TS CacheModule namespace)
	Google    GoogleConfig
	LogLevel  string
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

// RabbitConfig — 2 client riêng như TS: RABBIT_SERVICE (email queue-service)
// và RABBIT_USER_SERVICE (UserProfileUpdated).
type RabbitConfig struct {
	EmailClientName string // RABBIT_SERVICE (chỉ để giữ tên, publisher dùng URL/queue)
	EmailURL        string // RABBIT_URL
	EmailQueue      string // RABBIT_QUEUE
	UserClientName  string // RABBIT_USER_SERVICE
	UserQueue       string // RABBIT_USER_QUEUE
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
		Rabbit: RabbitConfig{
			EmailClientName: os.Getenv("RABBIT_SERVICE"),
			EmailURL:        os.Getenv("RABBIT_URL"),
			EmailQueue:      os.Getenv("RABBIT_QUEUE"),
			UserClientName:  os.Getenv("RABBIT_USER_SERVICE"),
			UserQueue:       os.Getenv("RABBIT_USER_QUEUE"),
		},
		RedisURL: os.Getenv("REDIS_URL"),
		CacheNS:  os.Getenv("NAME_SPACE_CACHE_KEY"),
		Google: GoogleConfig{
			ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
			GameClientID: os.Getenv("GOOGLE_GAME_CLIENT_ID"),
		},
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	if cfg.PG.Name == "" {
		return nil, fmt.Errorf("PG_NAME is required")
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

// TrimHost rỗng -> không kết nối (app giữ nil, các path phụ thuộc sẽ trả lỗi rõ ràng).
func (c *Config) HasEmailQueue() bool {
	return strings.TrimSpace(c.Rabbit.EmailURL) != "" && strings.TrimSpace(c.Rabbit.EmailQueue) != ""
}

func (c *Config) HasUserQueue() bool {
	return strings.TrimSpace(c.Rabbit.EmailURL) != "" && strings.TrimSpace(c.Rabbit.UserQueue) != ""
}

func (c *Config) HasRedis() bool { return strings.TrimSpace(c.RedisURL) != "" }
