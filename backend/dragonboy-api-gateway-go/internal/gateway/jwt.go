// Package gateway — HTTP REST proxy sang downstream gRPC, thay NestJS api-gateway.
//
// JWT verify: HS256 + JWT_SECRET, cùng secret với auth-service. Claims khớp
// payload TS trong verifyOtp / loginWithGoogle / refresh:
// {userId, username, role, platform, tokenVersion, exp}. JwtStrategy.validate
// TS chỉ trả {userId, username, role, platform, tokenVersion} — y hệt.
//
// Bản này tự chứa verify (không import auth-service-go) vì gateway là module
// độc lập; logic chữ ký + exp giống hệt Manager.VerifyRefresh của auth.
package gateway

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Claims khớp JwtStrategy.validate TS.
type Claims struct {
	UserID       int32  `json:"userId"`
	Username     string `json:"username"`
	Role         string `json:"role"`
	Platform     string `json:"platform"`
	TokenVersion int32  `json:"tokenVersion"`
	ExpiresAt    int64  `json:"exp"`
}

var (
	ErrMissingToken = errors.New("missing bearer token")
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

// Authenticator verify access token từ header Authorization: Bearer.
// TS: ExtractJwt.fromAuthHeaderAsBearerToken(), ignoreExpiration: false.
type Authenticator struct {
	secret []byte
}

func NewAuthenticator(secret string) (*Authenticator, error) {
	if secret == "" {
		return nil, errors.New("JWT_SECRET is required")
	}
	return &Authenticator{secret: []byte(secret)}, nil
}

// Sign ký Claims bằng cùng thuật toán HMAC-SHA256 với verifySignature.
// Dùng để test; production token do auth-service ký.
func (a *Authenticator) Sign(claims Claims) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	input := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte(input))
	return input + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (a *Authenticator) verifySignature(parts []string) error {
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return ErrInvalidToken
	}
	return nil
}

func (a *Authenticator) Verify(token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}
	if err := a.verifySignature(parts); err != nil {
		return nil, err
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, ErrInvalidToken
	}
	if claims.ExpiresAt != 0 && time.Now().Unix() >= claims.ExpiresAt {
		return nil, ErrExpiredToken
	}
	return &claims, nil
}

func (a *Authenticator) VerifyBearer(authHeader string) (*Claims, error) {
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, ErrMissingToken
	}
	token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if token == "" {
		return nil, ErrMissingToken
	}
	return a.Verify(token)
}
