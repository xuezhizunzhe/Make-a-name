// Package auth 提供轻量级签名 token（HMAC-SHA256），无需引入 JWT 依赖。
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
)

// Generate 为 userID 签发 token。
func Generate(userID uint, secret string) string {
	payload := strconv.FormatUint(uint64(userID), 10)
	raw := payload + "." + sign(payload, secret)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// Parse 校验 token 并返回 userID。
func Parse(token, secret string) (uint, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return 0, err
	}
	parts := strings.SplitN(string(raw), ".", 2)
	if len(parts) != 2 {
		return 0, errors.New("bad token")
	}
	if !hmac.Equal([]byte(sign(parts[0], secret)), []byte(parts[1])) {
		return 0, errors.New("bad signature")
	}
	id, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func sign(payload, secret string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
