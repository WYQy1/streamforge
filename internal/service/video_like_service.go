package service

import (
	"context"
	"errors"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type VideoLikeRepository interface {
	Create(ctx context.Context, tx *gorm.DB, like *model.VideoLike) error
	Delete(ctx context.Context, tx *gorm.DB, userID uint64, videoID uint64) (int64, error)
	ListLikedVideos(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
}

type VideoLikeTarget interface {
	VideoReader
	UpdateLikesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error
}

type VideoLikeService struct {
	videoLikeRepo VideoLikeRepository
	videoRepo     VideoLikeTarget
	txManager     TransactionManager
}

func NewVideoLikeService(videoLikeRepo VideoLikeRepository, videoRepo VideoLikeTarget, txManager TransactionManager) *VideoLikeService {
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
	return runInteractionAdd(ctx, s.txManager, s.videoRepo.GetByID, videoID, apperror.ErrDuplicateLike,
		func(tx *gorm.DB) error {
			return s.videoLikeRepo.Create(ctx, tx, &model.VideoLike{UserID: userID, VideoID: videoID})
		},
		s.videoRepo.UpdateLikesCount,
	)
}

func (s *VideoLikeService) Unlike(ctx context.Context, userID, videoID uint64) error {
	return runInteractionRemove(ctx, s.txManager, s.videoRepo.GetByID, videoID,
		func(tx *gorm.DB) (int64, error) {
			return s.videoLikeRepo.Delete(ctx, tx, userID, videoID)
		},
		s.videoRepo.UpdateLikesCount,
	)
}

func (s *VideoLikeService) ListLikedVideos(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	if userID == 0 {
		return pagination.Page[model.Video]{}, apperror.ErrUserNotFound
	}
	return s.videoLikeRepo.ListLikedVideos(ctx, userID, cursor, limit)
}

// runInteractionAdd / runInteractionRemove 供点赞与收藏共用的加/减交互事务骨架：
// 前者要求视频已发布、靠唯一键防重，后者只要求视频存在、按实际删除行数扣减计数。
func runInteractionAdd(
	ctx context.Context,
	txManager TransactionManager,
	getVideo func(context.Context, uint64) (*model.Video, error),
	videoID uint64,
	dupErr error,
	insert func(*gorm.DB) error,
	bumpCount func(context.Context, *gorm.DB, uint64, int64) error,
) error {
	return txManager.Transaction(ctx, func(tx *gorm.DB) error {
		video, err := getVideo(ctx, videoID)
		if err != nil {
			return err
		}
		if !canReadPublishedVideo(video) {
			return apperror.ErrVideoUnavailable
		}
		if err := insert(tx); err != nil {
			if errors.Is(err, dupErr) {
				return nil
			}
			return err
		}
		return bumpCount(ctx, tx, videoID, 1)
	})
}

func runInteractionRemove(
	ctx context.Context,
	txManager TransactionManager,
	getVideo func(context.Context, uint64) (*model.Video, error),
	videoID uint64,
	remove func(*gorm.DB) (int64, error),
	bumpCount func(context.Context, *gorm.DB, uint64, int64) error,
) error {
	return txManager.Transaction(ctx, func(tx *gorm.DB) error {
		if _, err := getVideo(ctx, videoID); err != nil {
			return err
		}
		rowsAffected, err := remove(tx)
		if err != nil {
			return err
		}
		if rowsAffected == 0 {
			return nil
		}
		return bumpCount(ctx, tx, videoID, -1)
	})
}
