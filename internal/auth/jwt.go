package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	Issuer   = "streamforge"
	Audience = "streamforge-api"

	// TokenTypeAccess 用于阻止 refresh token 被当作 access token 使用。
	TokenTypeAccess = "access"
)

type Claims struct {
	UserID    uint64 `json:"uid"`
	SessionID string `json:"sid"`
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secret       []byte
	accessExpire time.Duration
}

func NewTokenManager(secret string, accessExpire time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), accessExpire: accessExpire}
}

func (tm *TokenManager) AccessExpire() time.Duration { return tm.accessExpire }

// GenerateAccessToken 签发 access token；sessionID 即会话的 family_id。
// access token 不落库，撤销依赖 sid 查询会话 Family 状态。
func (tm *TokenManager) GenerateAccessToken(userID uint64, sessionID string) (string, error) {
	if userID == 0 || sessionID == "" {
		return "", errors.New("user id and session id are required")
	}
	now := time.Now()
	claims := Claims{
		UserID:    userID,
		SessionID: sessionID,
		TokenType: TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    Issuer,
			Audience:  jwt.ClaimStrings{Audience},
			Subject:   strconv.FormatUint(userID, 10),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tm.accessExpire)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(tm.secret)
}

func (tm *TokenManager) ParseAccessToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(*jwt.Token) (any, error) { return tm.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	if claims.TokenType != TokenTypeAccess {
		return nil, fmt.Errorf("unexpected token type %q", claims.TokenType)
	}
	if claims.UserID == 0 || claims.SessionID == "" {
		return nil, errors.New("invalid claims")
	}
	if claims.Subject != strconv.FormatUint(claims.UserID, 10) {
		return nil, errors.New("subject and user id do not match")
	}
	return claims, nil
}

// RefreshTokenCipher 负责 Refresh Token 的认证加密。
type RefreshTokenCipher struct {
	aead cipher.AEAD
}

// NewRefreshTokenCipher 创建 AES-256-GCM 加密器。
func NewRefreshTokenCipher(key []byte) (*RefreshTokenCipher, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("refresh encryption key must be 32 bytes, got %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create AES cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create GCM cipher: %w", err)
	}
	return &RefreshTokenCipher{aead: aead}, nil
}

// Encrypt 使用随机 Nonce 加密 Refresh Token，返回 Base64 URL 编码结果。
func (c *RefreshTokenCipher) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", errors.New("refresh token cannot be empty")
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	ciphertext := c.aead.Seal(nil, nonce, []byte(plaintext), nil)
	encrypted := append(nonce, ciphertext...)
	return base64.RawURLEncoding.EncodeToString(encrypted), nil
}

// Decrypt 解密 Base64 URL 编码的 Refresh Token。
func (c *RefreshTokenCipher) Decrypt(encoded string) (string, error) {
	if encoded == "" {
		return "", errors.New("encrypted refresh token cannot be empty")
	}
	data, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decode encrypted refresh token: %w", err)
	}
	nonceSize := c.aead.NonceSize()
	if len(data) < nonceSize+c.aead.Overhead() {
		return "", errors.New("encrypted refresh token is too short")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := c.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt refresh token: %w", err)
	}
	return string(plaintext), nil
}
