package service

import (
	"context"
	"errors"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"gorm.io/gorm"
)

type VideoLikeRepository interface {
	Create(ctx context.Context, tx *gorm.DB, like *model.VideoLike) error
	Delete(ctx context.Context, tx *gorm.DB, userID uint64, videoID uint64) (int64, error)
}

type VideoStatusRepository interface {
	GetByIDForUpdate(ctx context.Context, tx *gorm.DB, videoID uint64) (*model.Video, error)
}

type VideoLikeService struct {
	videoLikeRepo      VideoLikeRepository
	videoLikeCountRepo VideoRepository
	txManager          TransactionManager
	videoRepo          VideoStatusRepository
}

func NewVideoLikeService(videoLikeRepo VideoLikeRepository, videoLikeCountRepo VideoRepository, txManager TransactionManager, videoRepo VideoStatusRepository) *VideoLikeService {
	return &VideoLikeService{videoLikeRepo: videoLikeRepo, videoLikeCountRepo: videoLikeCountRepo, txManager: txManager, videoRepo: videoRepo}
}

func (s *VideoLikeService) Like(ctx context.Context, userID, videoID uint64) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		video, err := s.videoRepo.GetByIDForUpdate(ctx, tx, videoID)
		if err != nil {
			return err
		}
		if video.Status != model.VideoStatusPublished {
			return apperror.ErrVideoUnavailable
		}
		like := &model.VideoLike{UserID: userID, VideoID: videoID}
		err = s.videoLikeRepo.Create(ctx, tx, like)
		if err != nil {
			if errors.Is(err, apperror.ErrDuplicateLike) {
				return nil
			}
			return err
		}
		if err := s.videoLikeCountRepo.UpdateLikesCount(ctx, tx, videoID, 1); err != nil {
			return err
		}
		return nil
	})
}

func (s *VideoLikeService) Unlike(ctx context.Context, userID, videoID uint64) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		RowsAffected, err := s.videoLikeRepo.Delete(ctx, tx, userID, videoID)
		if err != nil {
			return err
		}
		if RowsAffected == 0 {
			return nil
		}
		if err := s.videoLikeCountRepo.UpdateLikesCount(ctx, tx, videoID, -1); err != nil {
			return err
		}
		return nil
	})
}
