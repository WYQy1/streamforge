package service

import (
	"context"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/dto"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
)

type UserFollowRepository interface {
	Create(ctx context.Context, follow *model.UserFollow) error
	Delete(ctx context.Context, followerID uint64, followeeID uint64) error
	Exists(ctx context.Context, followerID uint64, followeeID uint64) (bool, error)
	CountByFollowerID(ctx context.Context, followerID uint64) (int64, error)
	CountByFolloweeID(ctx context.Context, followeeID uint64) (int64, error)
	GetFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.FollowingItem], error)
	GetFollowers(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.FollowingItem], error)
}

type UserFollowService struct {
	followRepo UserFollowRepository
	userRepo   UserRepository
}

func NewUserFollowService(followRepo UserFollowRepository, userRepo UserRepository) *UserFollowService {
	return &UserFollowService{followRepo: followRepo, userRepo: userRepo}
}

func (s *UserFollowService) Follow(ctx context.Context, followerID uint64, followeeID uint64) error {
	if followerID == followeeID {
		return apperror.ErrCannotFollowYourself
	}
	followee, err := s.userRepo.GetByID(ctx, followeeID)
	if err != nil {
		return err
	}
	if !canViewUser(followee) {
		return apperror.ErrUserNotFound
	}
	exists, err := s.followRepo.Exists(ctx, followerID, followeeID)
	if err != nil {
		return err
	}
	if exists {
		return apperror.ErrAlreadyFollowing
	}
	follow := &model.UserFollow{FollowerID: followerID, FolloweeID: followeeID}
	if err := s.followRepo.Create(ctx, follow); err != nil {
		if apperror.IsDuplicateKeyError(err) {
			return apperror.ErrAlreadyFollowing
		}
		return err
	}
	return nil
}

func (s *UserFollowService) Unfollow(ctx context.Context, followerID uint64, followeeID uint64) error {
	if followerID == followeeID {
		return apperror.ErrCannotFollowYourself
	}
	return s.followRepo.Delete(ctx, followerID, followeeID)
}

func (s *UserFollowService) GetFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.FollowingItem], error) {
	return s.followRepo.GetFollowing(ctx, userID, cursor, limit)
}

func (s *UserFollowService) GetFollowers(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.FollowingItem], error) {
	return s.followRepo.GetFollowers(ctx, userID, cursor, limit)
}
