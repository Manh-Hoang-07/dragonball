package user

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// NewRedisDel trả về hàm DEL key. Nếu REDIS_URL trống → no-op (không crash,
// khớp hành vi "chỉ xóa dirty flag" không quan trọng như write DB).
// go-redis v9 được chọn vì là client Redis Go tiêu chuẩn, thay ioredis TS.
func NewRedisDel(rawURL string, log *slog.Logger) RedisDel {
	if strings.TrimSpace(rawURL) == "" {
		return func(ctx context.Context, key string) error { return nil }
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		log.Warn("REDIS_URL parse fail, dirty flag del disabled", "err", err)
		return func(ctx context.Context, key string) error { return nil }
	}
	opts := &redis.Options{Addr: u.Host, DB: 0, DialTimeout: 3 * time.Second, MaxRetries: 1}
	if u.User != nil {
		opts.Username = u.User.Username()
		if pw, ok := u.User.Password(); ok {
			opts.Password = pw
		}
	}
	if u.Scheme == "rediss" {
		opts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	client := redis.NewClient(opts)
	return func(ctx context.Context, key string) error {
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if err := client.Del(cctx, key).Err(); err != nil {
			return err
		}
		return nil
	}
}
