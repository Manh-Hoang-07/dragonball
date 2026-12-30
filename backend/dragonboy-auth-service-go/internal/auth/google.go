package auth

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

// verifyGoogleIDToken — thay google-auth-library verifyIdToken của TS bằng
// verify chữ ký RS256 với JWK của Google (https://www.googleapis.com/oauth2/v3/certs),
// kiểm tra aud ∈ audiences, iss (accounts.google.com), exp. Caching JWK 1 giờ.
// Lỗi bất kỳ -> ErrUnauthenticated (TS: catch -> 'Google token không hợp lệ hoặc đã hết hạn').
const googleCertsURL = "https://www.googleapis.com/oauth2/v3/certs"

var (
	jwkCache     []byte
	jwkCacheAt   time.Time
	jwkCacheLock sync.Mutex
)

type jwkSet struct {
	Keys []struct {
		Kid string `json:"kid"`
		Kty string `json:"kty"`
		Alg string `json:"alg"`
		Use string `json:"use"`
		N   string `json:"n"`
		E   string `json:"e"`
	} `json:"keys"`
}

func verifyGoogleIDToken(idToken string, audiences []string) (*GooglePayload, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid id token format")
	}
	header, err := decodeJSONSegment(parts[0])
	if err != nil {
		return nil, err
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(header, &hdr); err != nil {
		return nil, err
	}
	if hdr.Alg != "RS256" || hdr.Kid == "" {
		return nil, errors.New("unexpected header")
	}
	key, err := fetchJWK(hdr.Kid)
	if err != nil {
		return nil, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, err
	}
	hashed := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, hashed[:], sig); err != nil {
		return nil, errors.New("signature verification failed")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var payload struct {
		GooglePayload
		Aud string `json:"aud"`
		Iss string `json:"iss"`
		Exp int64  `json:"exp"`
	}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return nil, err
	}
	if payload.Iss != "https://accounts.google.com" && payload.Iss != "accounts.google.com" {
		return nil, errors.New("invalid iss")
	}
	if payload.Exp != 0 && time.Now().Unix() >= payload.Exp {
		return nil, errors.New("token expired")
	}
	ok := false
	for _, aud := range audiences {
		if aud != "" && aud == payload.Aud {
			ok = true
		}
	}
	if !ok {
		return nil, errors.New("invalid aud")
	}
	return &payload.GooglePayload, nil
}

func fetchJWK(kid string) (*rsa.PublicKey, error) {
	jwkCacheLock.Lock()
	defer jwkCacheLock.Unlock()
	if jwkCache == nil || time.Since(jwkCacheAt) > time.Hour {
		resp, err := http.Get(googleCertsURL)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		jwkCache, jwkCacheAt = body, time.Now()
	}
	var set jwkSet
	if err := json.Unmarshal(jwkCache, &set); err != nil {
		return nil, err
	}
	for _, k := range set.Keys {
		if k.Kid != kid {
			continue
		}
		nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			return nil, err
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			return nil, err
		}
		e := 0
		for _, b := range eBytes {
			e = e<<8 | int(b)
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: e}, nil
	}
	return nil, fmt.Errorf("key %q not found", kid)
}

func decodeJSONSegment(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}
