package config

import (
	"fmt"
	"os"
)

// Config khớp .env.example của api-gateway TS. Gateway không tự mở DB:
// các service downstream giữ MySQL/Postgres, gateway chỉ gọi gRPC + Redis
// (cache/leaderboard/temporary-ban) + RabbitMQ (emit event cho game-service).
type Config struct {
	Port      string // HTTP REST (TS: PORT, không có global prefix)
	JWTSecret string
	GrpcInternalToken string // GRPC_INTERNAL_TOKEN (xac thuc caller giua cac service)

	AuthURL        string
	UserURL        string
	ItemURL        string
	DetuURL        string
	PayURL         string
	AdminURL       string
	SocialURL      string
	GameDataURL    string
	RedisURL       string
	NamespaceCache string // NAME_SPACE_CACHE_KEY — namespace Keyv, TS dùng cache-manager
	MetricsPort    string
	LogLevel       string

	RabbitURL         string
	RabbitQueue       string
	RabbitGameService string
	RabbitGameQueue   string
	R2Bucket          string
	R2PublicDomain    string
	SupabaseEndpoint  string
	SupabaseRegion    string
	R2AccessKey       string
	R2SecretKey       string
	OpenAIAPIKey      string
	GeminiAPIKey      string
	LLMProvider       string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:      getEnv("PORT", "3000"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		GrpcInternalToken: os.Getenv("GRPC_INTERNAL_TOKEN"),

		AuthURL:        getEnv("AUTH_URL", ""),
		UserURL:        getEnv("USER_URL", ""),
		ItemURL:        getEnv("ITEM_URL", ""),
		DetuURL:        getEnv("DETU_URL", ""),
		PayURL:         getEnv("PAY_URL", ""),
		AdminURL:       getEnv("ADMIN_URL", ""),
		SocialURL:      getEnv("SOCIAL_URL", ""),
		GameDataURL:    getEnv("GAME_DATA_URL", ""),
		RedisURL:       getEnv("REDIS_URL", ""),
		NamespaceCache: getEnv("NAME_SPACE_CACHE_KEY", ""),

		MetricsPort: getEnv("METRICS_PORT", "3001"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),

		// Redis Streams thay RabbitMQ: RabbitGameQueue là tên stream
		// (mặc định "game_events"); các biến RABBIT_* còn lại giữ tên
		// cho tương thích .env cũ, không còn dùng cho transport.
		RabbitURL:         getEnv("RABBIT_URL", ""),
		RabbitQueue:       getEnv("RABBIT_QUEUE", ""),
		RabbitGameService: getEnv("RABBIT_GAME_SERVICE", ""),
		RabbitGameQueue:   getEnv("RABBIT_GAME_QUEUE", "game_events"),
		R2Bucket:          os.Getenv("R2_BUCKET"),
		R2PublicDomain:    os.Getenv("R2_PUBLIC_DOMAIN"),
		SupabaseEndpoint:  os.Getenv("SUPABASE_S3_ENDPOINT"),
		SupabaseRegion:    os.Getenv("SUPABASE_S3_REGION"),
		R2AccessKey:       os.Getenv("R2_ACCESS_KEY"),
		R2SecretKey:       os.Getenv("R2_SECRET_KEY"),
		OpenAIAPIKey:      os.Getenv("OPENAI_API_KEY"),
		GeminiAPIKey:      os.Getenv("GEMINI_API_KEY"),
		LLMProvider:       getEnv("LLM_PROVIDER", "gpt"),
	}

	if cfg.GrpcInternalToken == "" {
		return nil, fmt.Errorf("GRPC_INTERNAL_TOKEN is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	// Các *_URL trống không chặn khởi động: TS cũng chỉ fail khi gọi tới
	// service đó. app.New sẽ báo rõ service nào thiếu khi cần.
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
