package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/dto"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type VideoCommentRepository interface {
	Create(ctx context.Context, tx *gorm.DB, comment *model.VideoComment) error
	GetByID(ctx context.Context, id uint64) (*model.VideoComment, error)
	GetItemByID(ctx context.Context, id uint64) (dto.CommentItem, error)
	GetComments(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.CommentItem], error)
	GetReplies(ctx context.Context, parentID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.CommentItem], error)
	Delete(ctx context.Context, tx *gorm.DB, commentID uint64) error
	DeleteRepliesByParentID(ctx context.Context, tx *gorm.DB, parentID uint64) (int64, error)
}

type VideoCommentService struct {
	txManager   TransactionManager
	commentRepo VideoCommentRepository
	videoRepo   VideoRepository
	userRepo    UserRepository
}

func NewVideoCommentService(txManager TransactionManager, commentRepo VideoCommentRepository, videoRepo VideoRepository, userRepo UserRepository) *VideoCommentService {
	return &VideoCommentService{txManager: txManager, commentRepo: commentRepo, videoRepo: videoRepo, userRepo: userRepo}
}

func (s *VideoCommentService) Create(ctx context.Context, userID uint64, comment *model.VideoComment) (dto.CommentItem, error) {
	if comment == nil {
		return dto.CommentItem{}, apperror.ErrInvalidComment
	}
	video, err := s.videoRepo.GetByID(ctx, comment.VideoID)
	if err != nil {
		return dto.CommentItem{}, err
	}
	if video.Status != model.VideoStatusPublished {
		return dto.CommentItem{}, apperror.ErrVideoUnavailable
	}
	if comment.ParentID != nil {
		parentComment, err := s.commentRepo.GetByID(ctx, *comment.ParentID)
		if err != nil {
			return dto.CommentItem{}, err
		}
		// 回复只能挂在该视频下仍然有效的顶层评论上，避免出现永远查不到的二级回复。
		if parentComment.VideoID != comment.VideoID ||
			parentComment.ParentID != nil ||
			parentComment.Status != model.CommentStatusActive {
			return dto.CommentItem{}, apperror.ErrInvalidComment
		}
	}
	comment.UserID = userID
	comment.Status = model.CommentStatusActive
	comment.Content = strings.TrimSpace(comment.Content)
	if comment.Content == "" {
		return dto.CommentItem{}, apperror.ErrInvalidComment
	}
	if utf8.RuneCountInString(comment.Content) > 200 {
		return dto.CommentItem{}, apperror.ErrCommentTooLong
	}
	if err := s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		if err := s.commentRepo.Create(ctx, tx, comment); err != nil {
			return err
		}
		return s.videoRepo.UpdateCommentsCount(ctx, tx, comment.VideoID, 1)
	}); err != nil {
		return dto.CommentItem{}, err
	}
	// 事务提交后再回查，保证返回的 author 信息和列表接口完全一致。
	return s.commentRepo.GetItemByID(ctx, comment.ID)
}

func (s *VideoCommentService) GetComments(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.CommentItem], error) {
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		return pagination.Page[dto.CommentItem]{}, err
	}
	if video.Status != model.VideoStatusPublished {
		return pagination.Page[dto.CommentItem]{}, apperror.ErrVideoUnavailable
	}
	return s.commentRepo.GetComments(ctx, videoID, cursor, limit)
}

func (s *VideoCommentService) GetReplies(ctx context.Context, videoID, parentID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.CommentItem], error) {
	parentComment, err := s.commentRepo.GetByID(ctx, parentID)
	if err != nil {
		return pagination.Page[dto.CommentItem]{}, err
	}
	// 评论必须属于路径里的视频，且本身仍然有效。
	if parentComment.VideoID != videoID || parentComment.Status != model.CommentStatusActive {
		return pagination.Page[dto.CommentItem]{}, apperror.ErrCommentNotFound
	}
	video, err := s.videoRepo.GetByID(ctx, parentComment.VideoID)
	if err != nil {
		return pagination.Page[dto.CommentItem]{}, err
	}
	if video.Status != model.VideoStatusPublished {
		return pagination.Page[dto.CommentItem]{}, apperror.ErrVideoUnavailable
	}
	return s.commentRepo.GetReplies(ctx, parentID, cursor, limit)
}

func (s *VideoCommentService) Delete(ctx context.Context, commentID, userID uint64) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		comment, err := s.commentRepo.GetByID(ctx, commentID)
		if err != nil {
			return err
		}
		if comment.Status != model.CommentStatusActive {
			return apperror.ErrCommentNotFound
		}
		if err := s.authorizeDelete(ctx, comment, userID); err != nil {
			return err
		}
		if err := s.commentRepo.Delete(ctx, tx, commentID); err != nil {
			return err
		}
		// 删除顶层评论时连同其回复一起软删除，并一次性扣减计数，避免留下孤儿回复。
		removed := int64(1)
		if comment.ParentID == nil {
			replies, err := s.commentRepo.DeleteRepliesByParentID(ctx, tx, commentID)
			if err != nil {
				return err
			}
			removed += replies
		}
		return s.videoRepo.UpdateCommentsCount(ctx, tx, comment.VideoID, -removed)
	})
}

// authorizeDelete 允许三种人删评论：评论作者、视频作者、管理员。
// 视频作者能管自己视频下的评论，但不具备全站管理权。
func (s *VideoCommentService) authorizeDelete(ctx context.Context, comment *model.VideoComment, userID uint64) error {
	if comment.UserID == userID {
		return nil
	}
	// 视频查不到（不该发生）时继续走管理员判定，不让缺数据的视频把管理员也挡在外面。
	if video, err := s.videoRepo.GetByID(ctx, comment.VideoID); err == nil && video.AuthorID == userID {
		return nil
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Status == model.UserStatusActive && user.Role == model.UserRoleAdmin {
		return nil
	}
	return apperror.ErrForbidden
}
