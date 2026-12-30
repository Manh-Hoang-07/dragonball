package pay

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"regexp"
)

// signatureHeaderRe mirror /t=(\d+),v1=([a-f0-9]+)/i của TS.
var signatureHeaderRe = regexp.MustCompile(`(?i)t=(\d+),v1=([a-f0-9]+)`)

// hmacSHA512Hex tính HMAC-SHA512 hex của message với secretKey,
// khớp crypto.createHmac('sha512', secretKey).update(message).digest('hex').
func hmacSHA512Hex(message, secretKey string) string {
	mac := hmac.New(sha512.New, []byte(secretKey))
	_, _ = mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}
