// Package redis port REDIS_CLIENT (src/redis/redis.module.ts) + cache-manager
// dùng trong cashier/partner. Không dùng thư viện ngoài: client Redis
// tối thiểu qua net/http? Không — Redis là RESP2 protocol, implement trực
// tiếp bằng net.Conn (SET/GET/DEL/EXISTS/EVAL/SHUTDOWN không cần) để tránh
// thêm dependency. Hỗ trợ đúng lệnh TS dùng: GET, SET (EX/NX), DEL, EVAL.
//
// Keyspace: pending ACCOUNT:SELL:PENDING:*, ACCOUNT:SELL:TOKEN:*,
// saga:lock:*, saga:done:*, rut_tien:* (cache cashier).
package redisstore

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Store là contract cho partner/cashier services.
type Store interface {
	Get(ctx context.Context, key string) (string, error) // (nil, ErrNil) khi không có
	Set(ctx context.Context, key, value string, ttl time.Duration, nx bool) (bool, error)
	Del(ctx context.Context, keys ...string) error
	Eval(ctx context.Context, script string, keys []string, args ...string) (string, error)
	Close() error
}

var ErrNil = errors.New("redis: nil")

type store struct {
	mu     sync.Mutex
	conn   net.Conn
	reader *bufio.Reader
	addr   string
}

// New dial Redis (REDIS_URL dạng "redis://host:6379" hoặc "host:6379";
// TS dùng ioredis với REDIS_URL). Không có REDIS_URL → trả lỗi rõ ràng:
// partner/cashier bắt buộc Redis, không fallback im lặng.
func New(addr string) (Store, error) {
	hostPort := addr
	if strings.HasPrefix(hostPort, "redis://") {
		hostPort = strings.TrimPrefix(hostPort, "redis://")
	}
	hostPort = strings.TrimSuffix(hostPort, "/")
	if hostPort == "" {
		return nil, errors.New("REDIS_URL is required")
	}
	conn, err := net.DialTimeout("tcp", hostPort, 5*time.Second)
	if err != nil {
		return nil, fmt.Errorf("redis dial %s: %w", hostPort, err)
	}
	return &store{conn: conn, reader: bufio.NewReader(conn), addr: hostPort}, nil
}

func (s *store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

// --- RESP2 helpers ---

func (s *store) do(args ...string) (interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := s.conn.Write([]byte(b.String())); err != nil {
		return nil, err
	}
	return s.readReply()
}

func (s *store) readReply() (interface{}, error) {
	line, err := s.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimRight(line, "\r\n")
	switch line[0] {
	case '+': // simple string
		return strings.TrimPrefix(line, "+"), nil
	case '-': // error
		return nil, errors.New(strings.TrimPrefix(line, "-"))
	case ':': // integer
		return strconv.ParseInt(strings.TrimPrefix(line, ":"), 10, 64)
	case '$': // bulk string
		n, _ := strconv.Atoi(strings.TrimPrefix(line, "$"))
		if n == -1 {
			return nil, ErrNil
		}
		buf := make([]byte, n+2)
		if _, err := s.reader.Read(buf); err != nil {
			return nil, err
		}
		return string(buf[:n]), nil
	case '*': // array
		n, _ := strconv.Atoi(strings.TrimPrefix(line, "*"))
		if n == -1 {
			return nil, ErrNil
		}
		arr := make([]interface{}, n)
		for i := range arr {
			v, err := s.readReply()
			if err != nil {
				return nil, err
			}
			arr[i] = v
		}
		return arr, nil
	}
	return nil, fmt.Errorf("redis: unexpected reply %q", line)
}

func (s *store) Get(ctx context.Context, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	v, err := s.do("GET", key)
	if err != nil {
		return "", err
	}
	if v == nil {
		return "", ErrNil
	}
	str, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("redis: unexpected GET reply %T", v)
	}
	return str, nil
}

func (s *store) Set(ctx context.Context, key, value string, ttl time.Duration, nx bool) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	args := []string{"SET", key, value}
	if ttl > 0 {
		args = append(args, "EX", strconv.FormatInt(int64(ttl.Seconds()), 10))
	}
	if nx {
		args = append(args, "NX")
	}
	v, err := s.do(args...)
	if err != nil {
		return false, err
	}
	// NX fail → (nil, nil) bulk; thành công → "OK".
	if v == nil {
		return false, nil
	}
	if str, ok := v.(string); ok && str == "OK" {
		return true, nil
	}
	return false, fmt.Errorf("redis: unexpected SET reply %v", v)
}

func (s *store) Del(ctx context.Context, keys ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	args := append([]string{"DEL"}, keys...)
	_, err := s.do(args...)
	return err
}

func (s *store) Eval(ctx context.Context, script string, keys []string, args ...string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	all := append([]string{"EVAL", script, strconv.Itoa(len(keys))}, keys...)
	all = append(all, args...)
	v, err := s.do(all...)
	if err != nil {
		return "", err
	}
	if v == nil {
		return "", ErrNil
	}
	str, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("redis: unexpected EVAL reply %T", v)
	}
	return str, nil
}
