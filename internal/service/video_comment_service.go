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
	ListRecentReplies(ctx context.Context, parentIDs []uint64, perParent int) ([]dto.CommentItem, error)
	HasThreadCommenter(ctx context.Context, videoID, parentID, targetUserID uint64) (bool, error)
	Delete(ctx context.Context, tx *gorm.DB, commentID uint64) error
	DeleteRepliesByParentID(ctx context.Context, tx *gorm.DB, parentID uint64) (int64, error)
}

type VideoCommentTarget interface {
	VideoReader
	UpdateCommentsCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error
}

type VideoCommentService struct {
	txManager   TransactionManager
	commentRepo VideoCommentRepository
	videoRepo   VideoCommentTarget
	userRepo    UserReader
}

func NewVideoCommentService(txManager TransactionManager, commentRepo VideoCommentRepository, videoRepo VideoCommentTarget, userRepo UserReader) *VideoCommentService {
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
	if !canReadPublishedVideo(video) {
		return dto.CommentItem{}, apperror.ErrVideoUnavailable
	}
	if comment.ParentID != nil {
		if *comment.ParentID == 0 {
			return dto.CommentItem{}, apperror.ErrInvalidComment
		}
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
		// 指定了 reply_to_user_id 时，对方必须是这条楼里的参与者（楼主或楼内已发言者），
		// 不允许借评论 @ 一个和本楼无关的人；没指定时默认回复楼主。
		replyTo := parentComment.UserID
		if comment.ReplyToUserID != nil {
			if *comment.ReplyToUserID == 0 {
				return dto.CommentItem{}, apperror.ErrInvalidComment
			}
			if err := s.validateReplyTarget(ctx, comment.VideoID, *comment.ParentID, *comment.ReplyToUserID); err != nil {
				return dto.CommentItem{}, err
			}
			replyTo = *comment.ReplyToUserID
		}
		comment.ReplyToUserID = &replyTo
	} else if comment.ReplyToUserID != nil {
		// 顶层评论没有回复对象。
		return dto.CommentItem{}, apperror.ErrInvalidComment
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
	if !canReadPublishedVideo(video) {
		return pagination.Page[dto.CommentItem]{}, apperror.ErrVideoUnavailable
	}
	page, err := s.commentRepo.GetComments(ctx, videoID, cursor, limit)
	if err != nil {
		return pagination.Page[dto.CommentItem]{}, err
	}
	if len(page.Items) == 0 {
		return page, nil
	}
	// 每条顶层评论都初始化空切片，保证前端拿到的是 [] 而不是 null。
	parentIDs := make([]uint64, 0, len(page.Items))
	indexByID := make(map[uint64]int, len(page.Items))
	for i := range page.Items {
		page.Items[i].RecentReplies = []dto.CommentItem{}
		parentIDs = append(parentIDs, page.Items[i].ID)
		indexByID[page.Items[i].ID] = i
	}
	previews, err := s.commentRepo.ListRecentReplies(ctx, parentIDs, 2)
	if err != nil {
		return pagination.Page[dto.CommentItem]{}, err
	}
	for _, r := range previews {
		if idx, ok := indexByID[ptrValue(r.ParentID)]; ok {
			page.Items[idx].RecentReplies = append(page.Items[idx].RecentReplies, r)
		}
	}
	return page, nil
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
	// 只支持"顶层评论 → 回复"这一层。拿一条回复的 ID 来查回复列表，
	// 和 Create 里禁止回复回复是同一条规则，这里必须一起挡住；
	// 否则同样的输入在发评论时是 400，在查列表时却是一个空 200。
	if parentComment.ParentID != nil {
		return pagination.Page[dto.CommentItem]{}, apperror.ErrInvalidComment
	}
	video, err := s.videoRepo.GetByID(ctx, parentComment.VideoID)
	if err != nil {
		return pagination.Page[dto.CommentItem]{}, err
	}
	if !canReadPublishedVideo(video) {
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

// validateReplyTarget 限制"回复谁"必须是该顶层评论楼里的参与者（楼主或已在楼内发言的用户）。
func (s *VideoCommentService) validateReplyTarget(ctx context.Context, videoID, parentID, targetUserID uint64) error {
	if targetUserID == 0 {
		return apperror.ErrInvalidComment
	}
	ok, err := s.commentRepo.HasThreadCommenter(ctx, videoID, parentID, targetUserID)
	if err != nil {
		return err
	}
	if !ok {
		return apperror.ErrInvalidComment
	}
	return nil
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

func ptrValue(p *uint64) uint64 {
	if p == nil {
		return 0
	}
	return *p
}
