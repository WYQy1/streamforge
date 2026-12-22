package service

import (
	"context"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/repository"
)

type UserFollowRepository interface {
	Create(ctx context.Context, follow *model.UserFollow) error
	Delete(ctx context.Context, followerID uint64, followeeID uint64) error
	Exists(ctx context.Context, followerID uint64, followeeID uint64) (bool, error)
	CountByFollowerID(ctx context.Context, followerID uint64) (int64, error)
	CountByFolloweeID(ctx context.Context, followeeID uint64) (int64, error)
	GetFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[repository.FollowingItem], error)
	GetFollowers(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[repository.FollowingItem], error)
}

type UserFollowService struct {
	followrepo UserFollowRepository
	userrepo   UserRepository
}

func NewUserFollowService(followrepo UserFollowRepository, userrepo UserRepository) *UserFollowService {
	return &UserFollowService{followrepo: followrepo, userrepo: userrepo}
}

func (s *UserFollowService) Follow(ctx context.Context, followerID uint64, followeeID uint64) error {
	if followerID == followeeID {
		return apperror.ErrCannotFollowYourself
	}
	if _, err := s.userrepo.GetByID(ctx, followeeID); err != nil {
		return err
	}
	exists, err := s.followrepo.Exists(ctx, followerID, followeeID)
	if err != nil {
		return err
	}
	if exists {
		return apperror.ErrAlreadyFollowing
	}
	follow := &model.UserFollow{FollowerID: followerID, FolloweeID: followeeID}
	if err := s.followrepo.Create(ctx, follow); err != nil {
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
	err := s.followrepo.Delete(ctx, followerID, followeeID)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserFollowService) GetFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[repository.FollowingItem], error) {
	page, err := s.followrepo.GetFollowing(ctx, userID, cursor, limit)
	if err != nil {
		return pagination.Page[repository.FollowingItem]{}, err
	}
	return page, nil
}

func (s *UserFollowService) GetFollowers(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[repository.FollowingItem], error) {
	page, err := s.followrepo.GetFollowers(ctx, userID, cursor, limit)
	if err != nil {
		return pagination.Page[repository.FollowingItem]{}, err
	}
	return page, nil
}
