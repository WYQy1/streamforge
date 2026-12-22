package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type VideoCommentRepository interface {
	Create(ctx context.Context, tx *gorm.DB, comment *model.VideoComment) error
	GetByID(ctx context.Context, id uint64) (*model.VideoComment, error)
	GetComments(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoComment], error)
	GetReplies(ctx context.Context, parentID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoComment], error)
	Delete(ctx context.Context, tx *gorm.DB, commentID, userID uint64) error
}

type VideoCommentService struct {
	db          *gorm.DB
	commentRepo VideoCommentRepository
	videoRepo   VideoRepository
}

func NewVideoCommentService(db *gorm.DB, commentRepo VideoCommentRepository, videoRepo VideoRepository) *VideoCommentService {
	return &VideoCommentService{db: db, commentRepo: commentRepo, videoRepo: videoRepo}
}

func (s *VideoCommentService) Create(ctx context.Context, userID uint64, comment *model.VideoComment) error {
	if comment == nil {
		return apperror.ErrInvalidComment
	}
	video, err := s.videoRepo.GetByID(ctx, comment.VideoID)
	if err != nil {
		return err
	}
	if video.Status != model.VideoStatusPublished {
		return apperror.ErrInvalidVideo
	}
	if comment.ParentID != nil {
		parentComment, err := s.commentRepo.GetByID(ctx, *comment.ParentID)
		if err != nil {
			return err
		}
		if parentComment.VideoID != comment.VideoID {
			return apperror.ErrInvalidComment
		}
	}
	comment.UserID = userID
	comment.Status = model.CommentStatusActive
	comment.Content = strings.TrimSpace(comment.Content)
	if comment.Content == "" {
		return apperror.ErrInvalidComment
	}
	if utf8.RuneCountInString(comment.Content) > 200 {
		return apperror.ErrCommentToLong
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.commentRepo.Create(ctx, tx, comment); err != nil {
			return err
		}
		return s.videoRepo.UpdateCommentsCount(ctx, tx, comment.VideoID, 1)
	})
}

func (s *VideoCommentService) GetComments(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoComment], error) {
	_, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		return pagination.Page[model.VideoComment]{}, err
	}
	page, err := s.commentRepo.GetComments(ctx, videoID, cursor, limit)
	if err != nil {
		return pagination.Page[model.VideoComment]{}, err
	}
	return page, nil
}

func (s *VideoCommentService) GetReplies(ctx context.Context, parentID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoComment], error) {
	_, err := s.commentRepo.GetByID(ctx, parentID)
	if err != nil {
		return pagination.Page[model.VideoComment]{}, err
	}
	page, err := s.commentRepo.GetReplies(ctx, parentID, cursor, limit)
	if err != nil {
		return pagination.Page[model.VideoComment]{}, err
	}
	return page, nil
}

func (s *VideoCommentService) Delete(ctx context.Context, commentID, userID uint64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		comment, err := s.commentRepo.GetByID(ctx, commentID)
		if err != nil {
			return err
		}
		if err := s.commentRepo.Delete(ctx, tx, commentID, userID); err != nil {
			return err
		}
		return s.videoRepo.UpdateCommentsCount(ctx, tx, comment.VideoID, -1)
	})
}
