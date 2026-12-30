// Package jwt thay @nestjs/jwt (HS256, secret JWT_SECRET).
// Access token: expiresIn '1d'; refresh token: expiresIn '7d' + jti randomUUID.
package tokens

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

// AccessClaims khớp payload TS trong verifyOtp / loginWithGoogle / refresh.
type AccessClaims struct {
	UserID       int64  `json:"userId"`
	Username     string `json:"username"`
	Role         string `json:"role"`
	Platform     string `json:"platform"`
	TokenVersion int64  `json:"tokenVersion"`
	ExpiresAt    int64  `json:"exp"`
}

// RefreshClaims khớp {username, jti} + exp của refresh token.
type RefreshClaims struct {
	Username  string `json:"username"`
	JTI       string `json:"jti"`
	ExpiresAt int64  `json:"exp"`
}

type Manager struct {
	secret []byte
}

func New(secret string) (*Manager, error) {
	if secret == "" {
		return nil, errors.New("JWT_SECRET is required")
	}
	return &Manager{secret: []byte(secret)}, nil
}

func b64Encode(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (m *Manager) sign(header, payload []byte) string {
	input := b64Encode(header) + "." + b64Encode(payload)
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(input))
	return input + "." + b64Encode(mac.Sum(nil))
}

func (m *Manager) SignAccess(c AccessClaims) (string, error) {
	c.ExpiresAt = time.Now().Add(24 * time.Hour).Unix()
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return m.sign(header, payload), nil
}

func (m *Manager) SignRefresh(c RefreshClaims) (string, error) {
	c.ExpiresAt = time.Now().Add(7 * 24 * time.Hour).Unix()
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return m.sign(header, payload), nil
}

// VerifyRefresh khớp jwtService.verify(refreshToken) TS: HS256, kiểm tra chữ ký + exp.
// Trả RefreshClaims; lỗi chữ ký/exp/format -> ErrInvalidToken (TS: verify throw -> refresh
// catch -> RpcException UNAUTHENTICATED 'Invalid refresh token').
func (m *Manager) VerifyRefresh(token string) (*RefreshClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := b64Encode(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return nil, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var claims RefreshClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, ErrInvalidToken
	}
	if claims.ExpiresAt != 0 && time.Now().Unix() >= claims.ExpiresAt {
		return nil, ErrExpiredToken
	}
	return &claims, nil
}

// ExpOf trích exp (giây) từ token sau khi đã verify chữ ký (dùng cho logout TTL).
func (m *Manager) ExpOf(token string) (int64, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, ErrInvalidToken
	}
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal([]byte(b64Encode(mac.Sum(nil))), []byte(parts[2])) {
		return 0, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, ErrInvalidToken
	}
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return 0, ErrInvalidToken
	}
	exp, ok := raw["exp"].(float64)
	if !ok {
		return 0, fmt.Errorf("token has no exp")
	}
	return int64(exp), nil
}

func MustParseInt(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}
