package service

import (
	"context"
	"errors"
	"fmt"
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
	Rotate(ctx context.Context, oldID uint64, ciphertext string, replacement *model.UserSession) (bool, error)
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
	cipher      *auth.RefreshTokenCipher
	clock       clock.Clock
	refreshTTL  time.Duration
	rotateGrace time.Duration
}

func NewSessionService(store SessionStore, tokens *auth.TokenManager, cipher *auth.RefreshTokenCipher, clk clock.Clock, refreshTTL, rotateGrace time.Duration) *SessionService {
	if clk == nil {
		clk = clock.System()
	}
	if rotateGrace <= 0 {
		rotateGrace = 10 * time.Second
	}
	return &SessionService{store: store, tokens: tokens, cipher: cipher, clock: clk, refreshTTL: refreshTTL, rotateGrace: rotateGrace}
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
	session := &model.UserSession{UserID: userID, FamilyID: uuid.NewString(), TokenHash: auth.HashRefreshToken(refresh), ExpiresAt: now.Add(s.refreshTTL), CreatedAt: now}
	if err := s.store.Create(ctx, session); err != nil {
		return TokenPair{}, err
	}
	return s.issueTokens(userID, session.FamilyID, refresh)
}

// Refresh 轮换 Refresh Token。
// 宽限期内重复提交旧 Token 时，恢复首次轮换生成的新 Token。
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
		if err := s.revokeFamily(ctx, current.FamilyID, now); err != nil {
			return TokenPair{}, err
		}
		return TokenPair{}, apperror.ErrInvalidRefreshToken
	}
	if current.IsRotated() {
		return s.restoreRotatedToken(ctx, current, now)
	}
	if current.IsExpired(now) {
		return TokenPair{}, apperror.ErrInvalidRefreshToken
	}

	refresh, err := auth.NewRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	ciphertext, err := s.cipher.Encrypt(refresh)
	if err != nil {
		return TokenPair{}, fmt.Errorf("encrypt replacement refresh token: %w", err)
	}
	replacement := &model.UserSession{
		UserID:    current.UserID,
		FamilyID:  current.FamilyID,
		TokenHash: auth.HashRefreshToken(refresh),
		ExpiresAt: now.Add(s.refreshTTL),
		CreatedAt: now,
	}
	rotated, err := s.store.Rotate(ctx, current.ID, ciphertext, replacement)
	if err != nil {
		return TokenPair{}, err
	}
	if !rotated {
		// 可能有另一个并发请求已经完成轮换，重新读取旧 Session。
		latest, err := s.store.GetByTokenHash(ctx, auth.HashRefreshToken(refreshToken))
		if errors.Is(err, apperror.ErrSessionNotFound) {
			return TokenPair{}, apperror.ErrRefreshRace
		}
		if err != nil {
			return TokenPair{}, err
		}
		if latest.IsRevoked() {
			if err := s.revokeFamily(ctx, latest.FamilyID, s.clock.Now()); err != nil {
				return TokenPair{}, err
			}
			return TokenPair{}, apperror.ErrInvalidRefreshToken
		}
		if !latest.IsRotated() {
			return TokenPair{}, apperror.ErrRefreshRace
		}
		return s.restoreRotatedToken(ctx, latest, s.clock.Now())
	}
	return s.issueTokens(current.UserID, current.FamilyID, refresh)
}

// restoreRotatedToken 在宽限期内恢复已经轮换生成的新 Refresh Token。
func (s *SessionService) restoreRotatedToken(ctx context.Context, session *model.UserSession, now time.Time) (TokenPair, error) {
	// 撤销状态必须优先检查，不能恢复已撤销会话。
	if session.IsRevoked() {
		if err := s.revokeFamily(ctx, session.FamilyID, now); err != nil {
			return TokenPair{}, err
		}
		return TokenPair{}, apperror.ErrInvalidRefreshToken
	}
	if !session.IsRotated() {
		return TokenPair{}, apperror.ErrRefreshRace
	}
	// 防止 RotatedAt 位于未来，或已经超过宽限期。
	if now.Before(*session.RotatedAt) || now.Sub(*session.RotatedAt) > s.rotateGrace {
		if err := s.revokeFamily(ctx, session.FamilyID, now); err != nil {
			return TokenPair{}, err
		}
		return TokenPair{}, apperror.ErrInvalidRefreshToken
	}
	if session.RotatedToTokenCiphertext == nil || *session.RotatedToTokenCiphertext == "" {
		return TokenPair{}, errors.New("rotated session is missing replacement token ciphertext")
	}
	refresh, err := s.cipher.Decrypt(*session.RotatedToTokenCiphertext)
	if err != nil {
		return TokenPair{}, fmt.Errorf("decrypt replacement refresh token: %w", err)
	}
	return s.issueTokens(session.UserID, session.FamilyID, refresh)
}

// revokeFamily 撤销整个 Token Family，不能忽略存储层错误。
func (s *SessionService) revokeFamily(ctx context.Context, familyID string, now time.Time) error {
	if _, err := s.store.RevokeFamily(ctx, familyID, now); err != nil {
		return fmt.Errorf("revoke session family: %w", err)
	}
	return nil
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

func (s *SessionService) issueTokens(userID uint64, familyID, refresh string) (TokenPair, error) {
	access, err := s.tokens.GenerateAccessToken(userID, familyID)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(s.tokens.AccessExpire().Seconds())}, nil
}
