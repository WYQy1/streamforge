package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/auth"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/platform/clock"
)

// SessionStore 由使用方定义，测试时可用内存实现替换。
type SessionStore interface {
	Create(ctx context.Context, s *model.UserSession) error
	GetByTokenHash(ctx context.Context, hash string) (*model.UserSession, error)
	Rotate(ctx context.Context, oldID uint64, replacement *model.UserSession) (bool, error)
	RevokeFamily(ctx context.Context, familyID string, now time.Time) (int64, error)
	RevokeByUserID(ctx context.Context, userID uint64, now time.Time) (int64, error)
	IsFamilyActive(ctx context.Context, familyID string, now time.Time) (bool, error)
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

type SessionService struct {
	store       SessionStore
	tokens      *auth.TokenManager
	clock       clock.Clock
	refreshTTL  time.Duration
	rotateGrace time.Duration
}

func NewSessionService(store SessionStore, tokens *auth.TokenManager, clk clock.Clock, refreshTTL, rotateGrace time.Duration) *SessionService {
	if clk == nil {
		clk = clock.System()
	}
	if rotateGrace <= 0 {
		rotateGrace = 10 * time.Second
	}
	return &SessionService{
		store:       store,
		tokens:      tokens,
		clock:       clk,
		refreshTTL:  refreshTTL,
		rotateGrace: rotateGrace,
	}
}

// Issue 登录成功后创建一个新会话（新 family），返回一对 token。
func (s *SessionService) Issue(ctx context.Context, userID uint64) (TokenPair, error) {
	if userID == 0 {
		return TokenPair{}, apperror.ErrUserNotFound
	}
	now := s.clock.Now()
	refresh, err := auth.NewRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	session := &model.UserSession{
		UserID:    userID,
		FamilyID:  uuid.NewString(),
		TokenHash: auth.HashRefreshToken(refresh),
		ExpiresAt: now.Add(s.refreshTTL),
		CreatedAt: now,
	}
	if err := s.store.Create(ctx, session); err != nil {
		return TokenPair{}, err
	}
	return s.issueTokens(userID, session.FamilyID, refresh)
}

// Refresh 轮换 refresh token：旧枚作废、新枚落库。
// 对外只区分"可重试的并发"和"不可恢复的无效"，其余原因只进日志。
func (s *SessionService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	if refreshToken == "" {
		return TokenPair{}, apperror.ErrInvalidRefreshToken
	}
	now := s.clock.Now()
	current, err := s.store.GetByTokenHash(ctx, auth.HashRefreshToken(refreshToken))
	if errors.Is(err, apperror.ErrSessionNotFound) {
		return TokenPair{}, apperror.ErrInvalidRefreshToken
	}
	if err != nil {
		return TokenPair{}, err
	}

	if current.IsRevoked() {
		// 已登出/已撤销的会话仍被使用：把整条链再撤一次，保持幂等。
		_, _ = s.store.RevokeFamily(ctx, current.FamilyID, now)
		return TokenPair{}, apperror.ErrInvalidRefreshToken
	}
	if current.IsExpired(now) {
		return TokenPair{}, apperror.ErrInvalidRefreshToken
	}
	if current.IsRotated() {
		if now.Sub(*current.RotatedAt) <= s.rotateGrace {
			// 并发刷新或网络重试：客户端应带已更新的 token 重试，不撤销会话。
			return TokenPair{}, apperror.ErrRefreshRace
		}
		// 超出宽限期仍在用旧枚：视为凭证泄露，整链撤销。
		_, _ = s.store.RevokeFamily(ctx, current.FamilyID, now)
		return TokenPair{}, apperror.ErrInvalidRefreshToken
	}

	refresh, err := auth.NewRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	replacement := &model.UserSession{
		UserID:    current.UserID,
		FamilyID:  current.FamilyID,
		TokenHash: auth.HashRefreshToken(refresh),
		ExpiresAt: now.Add(s.refreshTTL),
		CreatedAt: now,
	}
	rotated, err := s.store.Rotate(ctx, current.ID, replacement)
	if err != nil {
		return TokenPair{}, err
	}
	if !rotated {
		// 条件更新没命中：并发输给了另一个请求。
		return TokenPair{}, apperror.ErrRefreshRace
	}
	return s.issueTokens(current.UserID, current.FamilyID, refresh)
}

func (s *SessionService) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return apperror.ErrSessionNotFound
	}
	_, err := s.store.RevokeFamily(ctx, sessionID, s.clock.Now())
	return err
}

func (s *SessionService) LogoutAll(ctx context.Context, userID uint64) error {
	if userID == 0 {
		return apperror.ErrUserNotFound
	}
	_, err := s.store.RevokeByUserID(ctx, userID, s.clock.Now())
	return err
}

// IsSessionActive 供敏感接口校验会话是否已被撤销（普通接口不查库）。
func (s *SessionService) IsSessionActive(ctx context.Context, sessionID string) (bool, error) {
	if sessionID == "" {
		return false, nil
	}
	return s.store.IsFamilyActive(ctx, sessionID, s.clock.Now())
}

func (s *SessionService) issueTokens(userID uint64, familyID, refresh string) (TokenPair, error) {
	access, err := s.tokens.GenerateAccessToken(userID, familyID)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int(s.tokens.AccessExpire().Seconds()),
	}, nil
}
