package service

import (
	"context"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"

	"gorm.io/gorm"
)

type VideoFavoriteRepository interface {
	Create(ctx context.Context, tx *gorm.DB, favorite *model.VideoFavorite) error
	Delete(ctx context.Context, tx *gorm.DB, userID, videoID uint64) (int64, error)
	ListFavoritedVideos(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
}

type VideoFavoriteTarget interface {
	VideoReader
	UpdateFavoritesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error
}

type VideoFavoriteService struct {
	favoriteRepo VideoFavoriteRepository
	videoRepo    VideoFavoriteTarget
	txManager    TransactionManager
}

func NewVideoFavoriteService(favoriteRepo VideoFavoriteRepository, videoRepo VideoFavoriteTarget, txManager TransactionManager) *VideoFavoriteService {
	return &VideoFavoriteService{favoriteRepo: favoriteRepo, videoRepo: videoRepo, txManager: txManager}
}

// Favorite 与点赞同理：不对 videos 行加锁，靠唯一键和原子计数保证一致性。
func (s *VideoFavoriteService) Favorite(ctx context.Context, userID, videoID uint64) error {
	return runInteractionAdd(ctx, s.txManager, s.videoRepo.GetByID, videoID, apperror.ErrDuplicateFavorite,
		func(tx *gorm.DB) error {
			return s.favoriteRepo.Create(ctx, tx, &model.VideoFavorite{UserID: userID, VideoID: videoID})
		},
		s.videoRepo.UpdateFavoritesCount,
	)
}

func (s *VideoFavoriteService) Unfavorite(ctx context.Context, userID, videoID uint64) error {
	return runInteractionRemove(ctx, s.txManager, s.videoRepo.GetByID, videoID,
		func(tx *gorm.DB) (int64, error) {
			return s.favoriteRepo.Delete(ctx, tx, userID, videoID)
		},
		s.videoRepo.UpdateFavoritesCount,
	)
}

func (s *VideoFavoriteService) ListFavoritedVideos(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	if userID == 0 {
		return pagination.Page[model.Video]{}, apperror.ErrUserNotFound
	}
	return s.favoriteRepo.ListFavoritedVideos(ctx, userID, cursor, limit)
}
