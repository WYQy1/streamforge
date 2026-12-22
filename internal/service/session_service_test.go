package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/auth"
	"github.com/WYQy1/streamforge/internal/model"
)

type fakeClock struct{ now time.Time }

func (f *fakeClock) Now() time.Time { return f.now }

func (f *fakeClock) Advance(d time.Duration) { f.now = f.now.Add(d) }

// memorySessionStore 只实现被 SessionService 用到的语义，用于验证轮换/撤销的判定分支。
type memorySessionStore struct {
	mu       sync.Mutex
	rows     []*model.UserSession
	nextID   uint64
	failNext error
}

func newMemorySessionStore() *memorySessionStore {
	return &memorySessionStore{nextID: 1}
}

func (m *memorySessionStore) Create(ctx context.Context, s *model.UserSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s.ID = m.nextID
	m.nextID++
	cp := *s
	m.rows = append(m.rows, &cp)
	return nil
}

func (m *memorySessionStore) GetByTokenHash(ctx context.Context, hash string) (*model.UserSession, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.rows {
		if r.TokenHash == hash {
			cp := *r
			return &cp, nil
		}
	}
	return nil, apperror.ErrSessionNotFound
}

func (m *memorySessionStore) Rotate(ctx context.Context, oldID uint64, replacement *model.UserSession) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.rows {
		if r.ID != oldID || r.RotatedAt != nil {
			continue
		}
		now := replacement.CreatedAt
		r.RotatedAt = &now
		r.LastUsedAt = &now
		replacement.ID = m.nextID
		m.nextID++
		cp := *replacement
		m.rows = append(m.rows, &cp)
		return true, nil
	}
	return false, nil
}

func (m *memorySessionStore) RevokeFamily(ctx context.Context, familyID string, now time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for _, r := range m.rows {
		if r.FamilyID == familyID && r.RevokedAt == nil {
			t := now
			r.RevokedAt = &t
			n++
		}
	}
	return n, nil
}

func (m *memorySessionStore) RevokeByUserID(ctx context.Context, userID uint64, now time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for _, r := range m.rows {
		if r.UserID == userID && r.RevokedAt == nil {
			t := now
			r.RevokedAt = &t
			n++
		}
	}
	return n, nil
}

func (m *memorySessionStore) IsFamilyActive(ctx context.Context, familyID string, now time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.rows {
		if r.FamilyID == familyID && r.RotatedAt == nil && r.RevokedAt == nil && r.ExpiresAt.After(now) {
			return true, nil
		}
	}
	return false, nil
}

func newTestSessionService(t *testing.T) (*SessionService, *memorySessionStore, *fakeClock) {
	t.Helper()
	store := newMemorySessionStore()
	clk := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	tokens := auth.NewTokenManager("test-secret-key-for-jwt-long-enough", 15*time.Minute)
	svc := NewSessionService(store, tokens, clk, 7*24*time.Hour, 10*time.Second)
	return svc, store, clk
}

func TestSessionService_IssueCreatesFamily(t *testing.T) {
	svc, store, _ := newTestSessionService(t)

	pair, err := svc.Issue(context.Background(), 42)
	require.NoError(t, err)
	require.NotEmpty(t, pair.AccessToken)
	require.NotEmpty(t, pair.RefreshToken)
	require.Equal(t, int((15 * time.Minute).Seconds()), pair.ExpiresIn)

	require.Len(t, store.rows, 1)
	row := store.rows[0]
	require.Equal(t, uint64(42), row.UserID)
	require.NotEmpty(t, row.FamilyID)
	// 落库的是哈希，不是明文。
	require.NotEqual(t, pair.RefreshToken, row.TokenHash)
	require.Equal(t, auth.HashRefreshToken(pair.RefreshToken), row.TokenHash)
}

func TestSessionService_RefreshRotatesToken(t *testing.T) {
	svc, store, clk := newTestSessionService(t)
	ctx := context.Background()

	first, err := svc.Issue(ctx, 7)
	require.NoError(t, err)

	clk.Advance(time.Minute)
	second, err := svc.Refresh(ctx, first.RefreshToken)
	require.NoError(t, err)
	require.NotEqual(t, first.RefreshToken, second.RefreshToken, "刷新必须换发新 token")

	// 同一 family 内累计两行：旧行标记 rotated，新行可用。
	require.Len(t, store.rows, 2)
	require.NotNil(t, store.rows[0].RotatedAt)
	require.Nil(t, store.rows[1].RotatedAt)
	require.Equal(t, store.rows[0].FamilyID, store.rows[1].FamilyID)

	// 新 token 可以继续换下一枚。
	clk.Advance(time.Minute)
	third, err := svc.Refresh(ctx, second.RefreshToken)
	require.NoError(t, err)
	require.NotEqual(t, second.RefreshToken, third.RefreshToken)
}

func TestSessionService_RefreshWithinGraceReturnsRace(t *testing.T) {
	svc, store, clk := newTestSessionService(t)
	ctx := context.Background()

	first, err := svc.Issue(ctx, 7)
	require.NoError(t, err)
	_, err = svc.Refresh(ctx, first.RefreshToken)
	require.NoError(t, err)

	// 宽限期内重放旧 token：提示重试，不撤销会话。
	clk.Advance(3 * time.Second)
	_, err = svc.Refresh(ctx, first.RefreshToken)
	require.ErrorIs(t, err, apperror.ErrRefreshRace)

	active, err := svc.IsSessionActive(ctx, store.rows[0].FamilyID)
	require.NoError(t, err)
	require.True(t, active, "并发竞争不能把会话判死")
}

func TestSessionService_RefreshAfterGraceRevokesFamily(t *testing.T) {
	svc, store, clk := newTestSessionService(t)
	ctx := context.Background()

	first, err := svc.Issue(ctx, 7)
	require.NoError(t, err)
	clk.Advance(time.Second)
	second, err := svc.Refresh(ctx, first.RefreshToken)
	require.NoError(t, err)

	// 超出宽限期仍在用旧 token：视为泄露，整条 family 作废。
	clk.Advance(11 * time.Second)
	_, err = svc.Refresh(ctx, first.RefreshToken)
	require.ErrorIs(t, err, apperror.ErrInvalidRefreshToken)

	// 此时连"合法"的那枚新 token 也不能用了，这是 family 撤销的意义。
	_, err = svc.Refresh(ctx, second.RefreshToken)
	require.ErrorIs(t, err, apperror.ErrInvalidRefreshToken)

	for _, r := range store.rows {
		require.NotNil(t, r.RevokedAt)
	}
}

func TestSessionService_RefreshInvalidCases(t *testing.T) {
	svc, _, clk := newTestSessionService(t)
	ctx := context.Background()

	_, err := svc.Refresh(ctx, "")
	require.ErrorIs(t, err, apperror.ErrInvalidRefreshToken)

	_, err = svc.Refresh(ctx, "not-a-real-token")
	require.ErrorIs(t, err, apperror.ErrInvalidRefreshToken)

	pair, err := svc.Issue(ctx, 7)
	require.NoError(t, err)
	// 过期后不能刷新。
	clk.Advance(7*24*time.Hour + time.Minute)
	_, err = svc.Refresh(ctx, pair.RefreshToken)
	require.ErrorIs(t, err, apperror.ErrInvalidRefreshToken)
}

func TestSessionService_Logout(t *testing.T) {
	svc, store, _ := newTestSessionService(t)
	ctx := context.Background()

	first, err := svc.Issue(ctx, 7)
	require.NoError(t, err)
	// 换一次，让 family 里有两行。
	second, err := svc.Refresh(ctx, first.RefreshToken)
	require.NoError(t, err)

	familyID := store.rows[0].FamilyID
	require.NoError(t, svc.Logout(ctx, familyID))

	active, err := svc.IsSessionActive(ctx, familyID)
	require.NoError(t, err)
	require.False(t, active)

	// 登出后 refresh 必须失败。
	_, err = svc.Refresh(ctx, second.RefreshToken)
	require.ErrorIs(t, err, apperror.ErrInvalidRefreshToken)

	// 空 sid 不发 SQL，直接报会话不存在。
	require.ErrorIs(t, svc.Logout(ctx, ""), apperror.ErrSessionNotFound)
}

func TestSessionService_LogoutAllKeepsOtherUsers(t *testing.T) {
	svc, store, _ := newTestSessionService(t)
	ctx := context.Background()

	_, err := svc.Issue(ctx, 7)
	require.NoError(t, err)
	_, err = svc.Issue(ctx, 7) // 同一个用户的第二台设备
	require.NoError(t, err)
	_, err = svc.Issue(ctx, 8) // 另一个用户
	require.NoError(t, err)

	require.NoError(t, svc.LogoutAll(ctx, 7))

	for _, r := range store.rows {
		if r.UserID == 7 {
			require.NotNil(t, r.RevokedAt, "该用户所有会话都应撤销")
		} else {
			require.Nil(t, r.RevokedAt, "不能误伤其它用户")
		}
	}
}
