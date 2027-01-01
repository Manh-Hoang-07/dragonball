package config

import (
	"fmt"
	"os"
)

// Config khá»›p .env.example cá»§a api-gateway TS. Gateway khÃ´ng tá»± má»Ÿ DB:
// cÃ¡c service downstream giá»¯ MySQL/Postgres, gateway chá»‰ gá»i gRPC + Redis
// (cache/leaderboard/temporary-ban) + RabbitMQ (emit event cho game-service).
type Config struct {
	Port      string // HTTP REST (TS: PORT, khÃ´ng cÃ³ global prefix)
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

	GameDataHTTPURL string // HTTP game-data :3007 cho proxy offline (GAME_DATA_HTTP_URL)

	RedisURL       string
	NamespaceCache string // NAME_SPACE_CACHE_KEY â€” namespace Keyv, TS dÃ¹ng cache-manager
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
		GameDataHTTPURL: getEnv("GAME_DATA_HTTP_URL", "http://localhost:3007"),
		RedisURL:       getEnv("REDIS_URL", ""),
		NamespaceCache: getEnv("NAME_SPACE_CACHE_KEY", ""),

		MetricsPort: getEnv("METRICS_PORT", "3001"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),

		// Redis Streams thay RabbitMQ: RabbitGameQueue lÃ  tÃªn stream
		// (máº·c Ä‘á»‹nh "game_events"); cÃ¡c biáº¿n RABBIT_* cÃ²n láº¡i giá»¯ tÃªn
		// cho tÆ°Æ¡ng thÃ­ch .env cÅ©, khÃ´ng cÃ²n dÃ¹ng cho transport.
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
	// CÃ¡c *_URL trá»‘ng khÃ´ng cháº·n khá»Ÿi Ä‘á»™ng: TS cÅ©ng chá»‰ fail khi gá»i tá»›i
	// service Ä‘Ã³. app.New sáº½ bÃ¡o rÃµ service nÃ o thiáº¿u khi cáº§n.
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
