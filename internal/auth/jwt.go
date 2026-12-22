package auth

import (
	"errors"
	"fmt"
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
// access token 不落库，撤销依赖 sid 查会话状态（仅敏感接口需要）。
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
		// 不限定算法时，攻击者可把 header 改成 none 或混用非对称算法绕过验签。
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
	// 没有这道判断，refresh 之外的任何同类签名 token 都能当 access token 用。
	if claims.TokenType != TokenTypeAccess {
		return nil, fmt.Errorf("unexpected token type %q", claims.TokenType)
	}
	if claims.UserID == 0 || claims.SessionID == "" {
		return nil, errors.New("invalid claims")
	}
	return claims, nil
}
