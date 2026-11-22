package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// 演示项目，密钥直接写死；生产应从环境变量读取。
var secret = []byte("vue-rabbit-server-2026-demo-secret")

type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type claims struct {
	Sub string `json:"sub"`
	Iat int64  `json:"iat"`
	Exp int64  `json:"exp"`
}

// ErrInvalid 表示 token 非法或已过期。
var ErrInvalid = errors.New("invalid token")

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// Sign 生成 HS256 token，sub 放 userId。
func Sign(sub string) (string, error) {
	h, _ := json.Marshal(header{Alg: "HS256", Typ: "JWT"})
	now := time.Now()
	c, _ := json.Marshal(claims{Sub: sub, Iat: now.Unix(), Exp: now.Add(7 * 24 * time.Hour).Unix()})
	body := b64(h) + "." + b64(c)

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(body))
	return body + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// Parse 校验签名与过期时间，返回 sub。
func Parse(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", ErrInvalid
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return "", ErrInvalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ErrInvalid
	}
	var c claims
	if err := json.Unmarshal(raw, &c); err != nil {
		return "", ErrInvalid
	}
	if c.Exp > 0 && time.Now().Unix() > c.Exp {
		return "", ErrInvalid
	}
	return c.Sub, nil
}
