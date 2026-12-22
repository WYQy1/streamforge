package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// refresh token 用 32 字节随机串，不做成 JWT：
// JWT 的价值是"不查库就能验"，而 refresh 的全部意义是必须查库才能撤销，自包含没有收益。
const refreshTokenBytes = 32

func NewRefreshToken() (string, error) {
	buf := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// HashRefreshToken 落库前哈希：数据库泄露时凭证不可直接使用。
// 32 字节随机串没有字典攻击面，不需要 bcrypt 这类慢哈希。
func HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
