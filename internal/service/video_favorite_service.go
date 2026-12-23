package service

import (
	"context"
	"errors"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"gorm.io/gorm"
)

type VideoFavoriteRepository interface {
	Create(ctx context.Context, tx *gorm.DB, favorite *model.VideoFavorite) error
	Delete(ctx context.Context, tx *gorm.DB, userID, videoID uint64) (int64, error)
}

type VideoFavoriteService struct {
	favoriteRepo VideoFavoriteRepository
	videoRepo    VideoRepository
	txManager    TransactionManager
}

func NewVideoFavoriteService(favoriteRepo VideoFavoriteRepository, videoRepo VideoRepository, txManager TransactionManager) *VideoFavoriteService {
	return &VideoFavoriteService{favoriteRepo: favoriteRepo, videoRepo: videoRepo, txManager: txManager}
}

// Favorite 与点赞同理：不对 videos 行加锁，靠唯一键和原子计数保证一致性。
func (s *VideoFavoriteService) Favorite(ctx context.Context, userID, videoID uint64) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		video, err := s.videoRepo.GetByID(ctx, videoID)
		if err != nil {
			return err
		}
		if video.Status != model.VideoStatusPublished {
			return apperror.ErrVideoUnavailable
		}
		favorite := &model.VideoFavorite{UserID: userID, VideoID: videoID}
		if err := s.favoriteRepo.Create(ctx, tx, favorite); err != nil {
			if errors.Is(err, apperror.ErrDuplicateFavorite) {
				return nil
			}
			return err
		}
		return s.videoRepo.UpdateFavoritesCount(ctx, tx, videoID, 1)
	})
}

func (s *VideoFavoriteService) Unfavorite(ctx context.Context, userID, videoID uint64) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		if _, err := s.videoRepo.GetByID(ctx, videoID); err != nil {
			return err
		}
		rowsAffected, err := s.favoriteRepo.Delete(ctx, tx, userID, videoID)
		if err != nil {
			return err
		}
		if rowsAffected == 0 {
			return nil
		}
		return s.videoRepo.UpdateFavoritesCount(ctx, tx, videoID, -1)
	})
}
