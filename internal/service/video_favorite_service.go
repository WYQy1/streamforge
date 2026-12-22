package service

import (
	"context"

	"errors"
	"github.com/WYQy1/streamforge/internal/apperror"
	"gorm.io/gorm"

	"github.com/WYQy1/streamforge/internal/model"
)

type VideoFavoriteRepository interface {
	Create(ctx context.Context, tx *gorm.DB, favorite *model.VideoFavorite) error
	Delete(ctx context.Context, tx *gorm.DB, userID, videoID uint64) (int64, error)
}

type VideoFavoriteService struct {
	favoriteRepo      VideoFavoriteRepository
	favoriteCountRepo VideoRepository
	txManager         TransactionManager
	videoRepo         VideoStatusRepository
}

func NewVideoFavoriteService(favoriteRepo VideoFavoriteRepository, favoriteCountRepo VideoRepository, txManager TransactionManager, videoRepo VideoStatusRepository) *VideoFavoriteService {
	return &VideoFavoriteService{favoriteRepo: favoriteRepo, favoriteCountRepo: favoriteCountRepo, txManager: txManager, videoRepo: videoRepo}
}

func (s *VideoFavoriteService) Favorite(ctx context.Context, userID, videoID uint64) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		video, err := s.videoRepo.GetByIDForUpdate(ctx, tx, videoID)
		if err != nil {
			return err
		}
		if video.Status != model.VideoStatusPublished {
			return apperror.ErrVideoUnavailable
		}
		favorite := &model.VideoFavorite{UserID: userID, VideoID: videoID}
		err = s.favoriteRepo.Create(ctx, tx, favorite)
		if err != nil {
			if errors.Is(err, apperror.ErrDuplicateFavorite) {
				return nil
			}
			return err
		}
		if err := s.favoriteCountRepo.UpdateFavoritesCount(ctx, tx, videoID, 1); err != nil {
			return err
		}
		return nil
	})
}

func (s *VideoFavoriteService) Unfavorite(ctx context.Context, userID, videoID uint64) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		rowsAffected, err := s.favoriteRepo.Delete(ctx, tx, userID, videoID)
		if err != nil {
			return err
		}
		if rowsAffected == 0 {
			return nil
		}
		if err := s.favoriteCountRepo.UpdateFavoritesCount(ctx, tx, videoID, -1); err != nil {
			return err
		}
		return nil
	})
}
