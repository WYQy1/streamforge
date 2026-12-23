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

type VideoLikeService struct {
	videoLikeRepo VideoLikeRepository
	videoRepo     VideoRepository
	txManager     TransactionManager
}

func NewVideoLikeService(videoLikeRepo VideoLikeRepository, videoRepo VideoRepository, txManager TransactionManager) *VideoLikeService {
	return &VideoLikeService{
		videoLikeRepo: videoLikeRepo,
		videoRepo:     videoRepo,
		txManager:     txManager,
	}
}

// Like 不再对 videos 行加 FOR UPDATE：热门视频上所有人点赞同一条视频，
// 行锁会把它们排成一条队。计数一致性由唯一键防重 + updateCounter 的原子
// UPDATE（带下界守卫）保证，不需要显式锁行。
func (s *VideoLikeService) Like(ctx context.Context, userID, videoID uint64) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		video, err := s.videoRepo.GetByID(ctx, videoID)
		if err != nil {
			return err
		}
		if video.Status != model.VideoStatusPublished {
			return apperror.ErrVideoUnavailable
		}

		like := &model.VideoLike{UserID: userID, VideoID: videoID}
		if err := s.videoLikeRepo.Create(ctx, tx, like); err != nil {
			if errors.Is(err, apperror.ErrDuplicateLike) {
				return nil
			}
			return err
		}

		return s.videoRepo.UpdateLikesCount(ctx, tx, videoID, 1)
	})
}

func (s *VideoLikeService) Unlike(ctx context.Context, userID, videoID uint64) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		if _, err := s.videoRepo.GetByID(ctx, videoID); err != nil {
			return err
		}

		rowsAffected, err := s.videoLikeRepo.Delete(ctx, tx, userID, videoID)
		if err != nil {
			return err
		}
		if rowsAffected == 0 {
			return nil
		}

		return s.videoRepo.UpdateLikesCount(ctx, tx, videoID, -1)
	})
}
