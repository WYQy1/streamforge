package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
)

type SessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, s *model.UserSession) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *SessionRepository) GetByTokenHash(ctx context.Context, hash string) (*model.UserSession, error) {
	if hash == "" {
		return nil, apperror.ErrSessionNotFound
	}
	var s model.UserSession
	err := r.db.WithContext(ctx).Where("token_hash = ?", hash).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// Rotate 在同一事务中标记旧凭证已轮换，并插入新凭证。
// 旧行保留 token_hash，用于检测 Refresh Token 重用。
// 同时保存新 Refresh Token 的密文，以支持宽限期内的幂等恢复。
func (r *SessionRepository) Rotate(ctx context.Context, oldID uint64, ciphertext string, replacement *model.UserSession) (bool, error) {
	if ciphertext == "" || replacement == nil {
		return false, errors.New("invalid session rotation data")
	}
	rotated := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.UserSession{}).Where("id = ? AND rotated_at IS NULL AND revoked_at IS NULL", oldID).
			Updates(map[string]any{"rotated_at": replacement.CreatedAt, "last_used_at": replacement.CreatedAt, "rotated_to_token_ciphertext": ciphertext})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		if err := tx.Create(replacement).Error; err != nil {
			return err
		}
		rotated = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return rotated, nil
}

func (r *SessionRepository) RevokeFamily(ctx context.Context, familyID string, now time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Model(&model.UserSession{}).Where("family_id = ? AND revoked_at IS NULL", familyID).Updates(map[string]any{"revoked_at": now})
	return res.RowsAffected, res.Error
}

func (r *SessionRepository) RevokeByUserID(ctx context.Context, userID uint64, now time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Model(&model.UserSession{}).Where("user_id = ? AND revoked_at IS NULL", userID).Updates(map[string]any{"revoked_at": now})
	return res.RowsAffected, res.Error
}

// IsFamilyActive 供敏感接口校验：会话是否仍然有效。
func (r *SessionRepository) IsFamilyActive(ctx context.Context, familyID string, now time.Time) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.UserSession{}).Where("family_id = ? AND rotated_at IS NULL AND revoked_at IS NULL AND expires_at > ?", familyID, now).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
