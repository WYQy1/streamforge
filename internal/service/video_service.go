package service

import (
	"context"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

const (
	maxVideoDescriptionLen = 2000
	maxSearchKeywordLen    = 50
)

var allowedReasonCodes = map[string]struct{}{
	"porn": {}, "politics": {}, "copyright": {}, "low_quality": {}, "spam": {}, "other": {},
}

type VideoRepository interface {
	Create(ctx context.Context, video *model.Video) error
	GetByID(ctx context.Context, id uint64) (*model.Video, error)
	ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	ListPending(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	UpdateStatusIfPending(ctx context.Context, tx *gorm.DB, videoID uint64, status uint8, rejectReason *string) error
	DeleteByAuthor(ctx context.Context, videoID, authorID uint64) error
	UpdateContentIfEditable(ctx context.Context, videoID, authorID uint64, updates map[string]any) error
	ResubmitIfRejected(ctx context.Context, tx *gorm.DB, videoID uint64) error
	RestoreDeletedByAuthor(ctx context.Context, tx *gorm.DB, videoID, authorID uint64, cutoff time.Time) error
	RemovePublished(ctx context.Context, tx *gorm.DB, videoID uint64, reason string) error
	RestoreRemoved(ctx context.Context, tx *gorm.DB, videoID uint64) error
	InsertViewLogIfAbsent(ctx context.Context, tx *gorm.DB, videoID uint64, viewerKey string, viewDate string, now time.Time) (bool, error)
	IncrementViewsTx(ctx context.Context, tx *gorm.DB, videoID uint64) error
	RecomputeHotScores(ctx context.Context) error
	HardDeleteExpiredDeleted(ctx context.Context, cutoff time.Time, batchSize int) (int64, error)

	ListFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	ListRecommended(ctx context.Context, cursor *pagination.ScoreCursor, limit int) (pagination.RankedPage[model.Video], error)
	ListPublishedByAuthor(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	ListMine(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	ListDeletedByAuthor(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	SearchPublished(ctx context.Context, keyword string, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
}

type ReviewRepository interface {
	Create(ctx context.Context, tx *gorm.DB, review *model.VideoReview) error
	CountByVideoAndAction(ctx context.Context, tx *gorm.DB, videoID uint64, action string) (int64, error)
	ListByVideoID(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoReview], error)
}

type UserReader interface {
	GetByID(ctx context.Context, id uint64) (*model.User, error)
}

type VideoReader interface {
	GetByID(ctx context.Context, id uint64) (*model.Video, error)
}

type UpdateVideoInput struct {
	Title       *string
	Description *string
	VideoURL    *string
	CoverURL    *string
}

type VideoService struct {
	videoRepo     VideoRepository
	userRepo      UserReader
	reviewRepo    ReviewRepository
	txManager     TransactionManager
	maxResubmit   int
	restoreWindow time.Duration
}

func NewVideoService(videoRepo VideoRepository, userRepo UserReader, reviewRepo ReviewRepository, txManager TransactionManager, maxResubmit int, restoreWindow time.Duration) *VideoService {
	if maxResubmit <= 0 {
		maxResubmit = 3
	}
	if restoreWindow <= 0 {
		restoreWindow = 30 * 24 * time.Hour
	}
	return &VideoService{
		videoRepo:     videoRepo,
		userRepo:      userRepo,
		reviewRepo:    reviewRepo,
		txManager:     txManager,
		maxResubmit:   maxResubmit,
		restoreWindow: restoreWindow,
	}
}

// Create 返回落库后的视频：只读的 author 字段需要回查一次才有值。
func (s *VideoService) Create(ctx context.Context, authorID uint64, video *model.Video) (*model.Video, error) {
	if video == nil || authorID == 0 {
		return nil, apperror.ErrInvalidVideo
	}
	title, err := cleanVideoTitle(video.Title)
	if err != nil {
		return nil, err
	}
	videoURL, err := cleanVideoURL(video.VideoURL)
	if err != nil {
		return nil, err
	}
	description, err := cleanVideoDescription(video.Description)
	if err != nil {
		return nil, err
	}
	var coverURL *string
	if video.CoverURL != nil {
		cover := strings.TrimSpace(*video.CoverURL)
		switch {
		case cover == "":
		case len(cover) > 512 || !isValidHTTPURL(cover):
			return nil, apperror.ErrInvalidCoverURL
		default:
			coverURL = &cover
		}
	}
	if video.Duration == 0 {
		return nil, apperror.ErrInvalidVideoDuration
	}
	clean := &model.Video{
		AuthorID:    authorID,
		Title:       title,
		Description: description,
		VideoURL:    videoURL,
		CoverURL:    coverURL,
		Duration:    video.Duration,
		Status:      model.VideoStatusPending,
	}
	if err := s.videoRepo.Create(ctx, clean); err != nil {
		return nil, err
	}
	return s.videoRepo.GetByID(ctx, clean.ID)
}

func (s *VideoService) GetByID(ctx context.Context, videoID uint64) (*model.Video, error) {
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		return nil, err
	}
	if !canReadPublishedVideo(video) {
		return nil, apperror.ErrVideoUnavailable
	}
	return video, nil
}

func (s *VideoService) ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	return s.videoRepo.ListPublished(ctx, cursor, limit)
}

func (s *VideoService) ListPending(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	return s.videoRepo.ListPending(ctx, cursor, limit)
}

// Approve 审核通过，状态变更与审核流水同事务落库。
func (s *VideoService) Approve(ctx context.Context, reviewerID, videoID uint64) error {
	if videoID == 0 || reviewerID == 0 {
		return apperror.ErrInvalidVideo
	}
	return s.commitReviewTx(ctx, &model.VideoReview{
		VideoID: videoID, ReviewerID: reviewerID, ReviewerType: model.ReviewerTypeHuman,
		Action: model.ReviewActionApprove,
	}, func(tx *gorm.DB) error {
		return s.videoRepo.UpdateStatusIfPending(ctx, tx, videoID, model.VideoStatusPublished, nil)
	})
}

// Reject 审核拒绝：支持枚举原因码 + 自由文本原因，全部写入审核流水。
func (s *VideoService) Reject(ctx context.Context, reviewerID, videoID uint64, reasonCode, reason *string) error {
	if videoID == 0 || reviewerID == 0 {
		return apperror.ErrInvalidVideo
	}
	code, err := normalizeReasonCode(reasonCode)
	if err != nil {
		return err
	}
	text, err := normalizeReasonText(reason)
	if err != nil {
		return err
	}
	return s.commitReviewTx(ctx, &model.VideoReview{
		VideoID: videoID, ReviewerID: reviewerID, ReviewerType: model.ReviewerTypeHuman,
		Action: model.ReviewActionReject, ReasonCode: code, Reason: text,
	}, func(tx *gorm.DB) error {
		return s.videoRepo.UpdateStatusIfPending(ctx, tx, videoID, model.VideoStatusRejected, text)
	})
}

// Update 修改视频内容：仅 pending / rejected 可编辑；已发布内容必须删除重发或走专门流程，绝不绕过审核直接改。
func (s *VideoService) Update(ctx context.Context, authorID, videoID uint64, input UpdateVideoInput) (*model.Video, error) {
	if videoID == 0 || authorID == 0 {
		return nil, apperror.ErrInvalidVideo
	}
	updates := make(map[string]any, 4)
	if input.Title != nil {
		t, err := cleanVideoTitle(*input.Title)
		if err != nil {
			return nil, err
		}
		updates["title"] = t
	}
	if input.VideoURL != nil {
		u, err := cleanVideoURL(*input.VideoURL)
		if err != nil {
			return nil, err
		}
		updates["video_url"] = u
	}
	if input.Description != nil {
		d, err := cleanVideoDescription(input.Description)
		if err != nil {
			return nil, err
		}
		if d == nil {
			updates["description"] = nil
		} else {
			updates["description"] = *d
		}
	}
	if input.CoverURL != nil {
		c := strings.TrimSpace(*input.CoverURL)
		switch {
		case c == "":
			updates["cover_url"] = nil
		case len(c) > 512 || !isValidHTTPURL(c):
			return nil, apperror.ErrInvalidCoverURL
		default:
			updates["cover_url"] = c
		}
	}
	if len(updates) == 0 {
		return nil, apperror.ErrNothingToUpdate
	}
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		return nil, err
	}
	if video.AuthorID != authorID {
		return nil, apperror.ErrForbidden
	}
	if video.Status != model.VideoStatusPending && video.Status != model.VideoStatusRejected {
		return nil, apperror.ErrVideoNotEditable
	}
	if err := s.videoRepo.UpdateContentIfEditable(ctx, videoID, authorID, updates); err != nil {
		return nil, err
	}
	return s.videoRepo.GetByID(ctx, video.ID)
}

// Resubmit 被拒视频重新提交审核：rejected -> pending，受单视频最大重提次数约束。
func (s *VideoService) Resubmit(ctx context.Context, authorID, videoID uint64) error {
	if videoID == 0 || authorID == 0 {
		return apperror.ErrInvalidVideo
	}
	return s.commitReviewTx(ctx, &model.VideoReview{
		VideoID: videoID, ReviewerID: authorID, ReviewerType: model.ReviewerTypeHuman,
		Action: model.ReviewActionResubmit,
	}, func(tx *gorm.DB) error {
		video, err := s.videoRepo.GetByID(ctx, videoID)
		if err != nil {
			return err
		}
		if video.AuthorID != authorID {
			return apperror.ErrForbidden
		}
		if video.Status != model.VideoStatusRejected {
			return apperror.ErrVideoNotRejected
		}
		count, err := s.reviewRepo.CountByVideoAndAction(ctx, tx, videoID, model.ReviewActionResubmit)
		if err != nil {
			return err
		}
		if count >= int64(s.maxResubmit) {
			return apperror.ErrResubmitLimit
		}
		return s.videoRepo.ResubmitIfRejected(ctx, tx, videoID)
	})
}

// Remove 管理员平台下架：published -> removed，原因必填，永不物理删除。
func (s *VideoService) Remove(ctx context.Context, adminID, videoID uint64, reason string) error {
	if videoID == 0 || adminID == 0 {
		return apperror.ErrInvalidVideo
	}
	text, err := normalizeReasonText(&reason)
	if err != nil {
		return err
	}
	if text == nil {
		return apperror.ErrTakedownReasonEmpty
	}
	return s.commitReviewTx(ctx, &model.VideoReview{
		VideoID: videoID, ReviewerID: adminID, ReviewerType: model.ReviewerTypeHuman,
		Action: model.ReviewActionTakedown, Reason: text,
	}, func(tx *gorm.DB) error {
		return s.videoRepo.RemovePublished(ctx, tx, videoID, *text)
	})
}

// RestoreRemoved 管理员恢复已下架视频（申诉通过）：removed -> published。
func (s *VideoService) RestoreRemoved(ctx context.Context, adminID, videoID uint64, reason *string) error {
	if videoID == 0 || adminID == 0 {
		return apperror.ErrInvalidVideo
	}
	text, err := normalizeReasonText(reason)
	if err != nil {
		return err
	}
	return s.commitReviewTx(ctx, &model.VideoReview{
		VideoID: videoID, ReviewerID: adminID, ReviewerType: model.ReviewerTypeHuman,
		Action: model.ReviewActionRestore, Reason: text,
	}, func(tx *gorm.DB) error {
		return s.videoRepo.RestoreRemoved(ctx, tx, videoID)
	})
}

// RestoreDeleted 作者恢复自己软删且在保留期内的视频：deleted -> pending（重走审核），并写 author_restore 审核流水。
func (s *VideoService) RestoreDeleted(ctx context.Context, authorID, videoID uint64) error {
	if videoID == 0 || authorID == 0 {
		return apperror.ErrInvalidVideo
	}
	cutoff := time.Now().UTC().Add(-s.restoreWindow)
	return s.commitReviewTx(ctx, &model.VideoReview{
		VideoID: videoID, ReviewerID: authorID, ReviewerType: model.ReviewerTypeHuman,
		Action: model.ReviewActionAuthorRestore,
	}, func(tx *gorm.DB) error {
		video, err := s.videoRepo.GetByID(ctx, videoID)
		if err != nil {
			return err
		}
		if video.AuthorID != authorID {
			return apperror.ErrForbidden
		}
		if video.Status != model.VideoStatusDeleted {
			return apperror.ErrVideoNotDeleted
		}
		return s.videoRepo.RestoreDeletedByAuthor(ctx, tx, videoID, authorID, cutoff)
	})
}

// ListReviews 管理员分页查询某视频的审核流水（按 created_at, id 倒序 keyset 分页）。
func (s *VideoService) ListReviews(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoReview], error) {
	if videoID == 0 {
		return pagination.Page[model.VideoReview]{}, apperror.ErrVideoNotFound
	}
	if _, err := s.videoRepo.GetByID(ctx, videoID); err != nil {
		return pagination.Page[model.VideoReview]{}, err
	}
	return s.reviewRepo.ListByVideoID(ctx, videoID, cursor, limit)
}

func (s *VideoService) ListFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	if userID == 0 {
		return pagination.Page[model.Video]{}, apperror.ErrUserNotFound
	}
	return s.videoRepo.ListFollowing(ctx, userID, cursor, limit)
}

func (s *VideoService) Delete(ctx context.Context, videoID, authorID uint64) error {
	if videoID == 0 || authorID == 0 {
		return apperror.ErrInvalidVideo
	}
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		return err
	}
	if video.AuthorID != authorID {
		return apperror.ErrForbidden
	}
	if video.Status == model.VideoStatusRemoved {
		// 平台下架内容不能由作者删除，避免把留证数据带进可物理清理通道。
		return apperror.ErrForbidden
	}
	if video.Status == model.VideoStatusDeleted {
		return nil
	}
	return s.videoRepo.DeleteByAuthor(ctx, videoID, authorID)
}

// IncrementViews 按"同一 viewer 每天同一视频最多 1 次"去重累计浏览量。
// viewerKey 由 handler 生成（登录用户 u:<id>，匿名 ip+ua 的哈希）。返回是否真的加了浏览量。
func (s *VideoService) IncrementViews(ctx context.Context, videoID uint64, viewerKey string) (bool, error) {
	if videoID == 0 || strings.TrimSpace(viewerKey) == "" {
		return false, apperror.ErrInvalidVideo
	}
	now := time.Now().UTC()
	viewDate := now.Format("2006-01-02")
	counted := false
	err := s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		// 公开互动统一走公开可见性：已发布且作者账号正常，封禁作者的视频不再累计浏览量。
		video, err := s.videoRepo.GetByID(ctx, videoID)
		if err != nil {
			return err
		}
		if !canReadPublishedVideo(video) {
			return apperror.ErrVideoUnavailable
		}
		inserted, err := s.videoRepo.InsertViewLogIfAbsent(ctx, tx, videoID, viewerKey, viewDate, now)
		if err != nil {
			return err
		}
		if !inserted {
			return nil
		}
		if err := s.videoRepo.IncrementViewsTx(ctx, tx, videoID); err != nil {
			return err
		}
		counted = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return counted, nil
}

func (s *VideoService) ListRecommended(ctx context.Context, cursor *pagination.ScoreCursor, limit int) (pagination.RankedPage[model.Video], error) {
	return s.videoRepo.ListRecommended(ctx, cursor, limit)
}

// RecomputeHotScores 物化重算已发布视频的热度分（供定时任务与启动预热调用）。
func (s *VideoService) RecomputeHotScores(ctx context.Context) error {
	return s.videoRepo.RecomputeHotScores(ctx)
}

// CleanupDeletedVideos 分批物理清理超期作者软删视频，单轮最多 2000 条防止大事务。
func (s *VideoService) CleanupDeletedVideos(ctx context.Context) (int64, error) {
	cutoff := time.Now().UTC().Add(-s.restoreWindow)
	var total int64
	const batchSize = 200
	for i := 0; i < 10; i++ {
		n, err := s.videoRepo.HardDeleteExpiredDeleted(ctx, cutoff, batchSize)
		if err != nil {
			return total, err
		}
		total += n
		if n < batchSize {
			break
		}
	}
	return total, nil
}

func (s *VideoService) ListPublishedByAuthor(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	user, err := s.userRepo.GetByID(ctx, authorID)
	if err != nil {
		return pagination.Page[model.Video]{}, err
	}
	if user.Status != model.UserStatusActive {
		return pagination.Page[model.Video]{}, apperror.ErrUserNotFound
	}
	return s.videoRepo.ListPublishedByAuthor(ctx, authorID, cursor, limit)
}

func (s *VideoService) ListMine(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	if authorID == 0 {
		return pagination.Page[model.Video]{}, apperror.ErrUserNotFound
	}
	return s.videoRepo.ListMine(ctx, authorID, cursor, limit)
}

// ListDeleted 作者回收站列表：已软删视频按时间倒序分页，updated_at 即软删时间。
func (s *VideoService) ListDeleted(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	if authorID == 0 {
		return pagination.Page[model.Video]{}, apperror.ErrUserNotFound
	}
	return s.videoRepo.ListDeletedByAuthor(ctx, authorID, cursor, limit)
}

func (s *VideoService) SearchPublished(ctx context.Context, keyword string, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" || utf8.RuneCountInString(keyword) > maxSearchKeywordLen {
		return pagination.Page[model.Video]{}, apperror.ErrInvalidSearch
	}
	return s.videoRepo.SearchPublished(ctx, keyword, cursor, limit)
}

// commitReviewTx 保证业务状态变更与 append-only 审核流水在同一事务提交，流水失败则状态变更回滚。
func (s *VideoService) commitReviewTx(ctx context.Context, review *model.VideoReview, update func(tx *gorm.DB) error) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		if err := update(tx); err != nil {
			return err
		}
		review.CreatedAt = time.Now().UTC()
		return s.reviewRepo.Create(ctx, tx, review)
	})
}

func cleanVideoTitle(raw string) (string, error) {
	t := strings.TrimSpace(raw)
	if t == "" || utf8.RuneCountInString(t) > 255 {
		return "", apperror.ErrInvalidVideoTitle
	}
	return t, nil
}

func cleanVideoURL(raw string) (string, error) {
	u := strings.TrimSpace(raw)
	if u == "" || len(u) > 512 || !isValidHTTPURL(u) {
		return "", apperror.ErrInvalidVideoURL
	}
	return u, nil
}

func normalizeReasonCode(code *string) (*string, error) {
	if code == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*code)
	if trimmed == "" {
		return nil, nil
	}
	if _, ok := allowedReasonCodes[trimmed]; !ok {
		return nil, apperror.ErrInvalidReasonCode
	}
	return &trimmed, nil
}

func normalizeReasonText(reason *string) (*string, error) {
	if reason == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*reason)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > 255 {
		return nil, apperror.ErrInvalidRejectReason
	}
	return &trimmed, nil
}

// canReadPublishedVideo 统一公开可见性口径：仅已发布且作者账号正常启用。
// 仅供公开读接口使用；作者自身管理与管理员审核不得调用。
func canReadPublishedVideo(v *model.Video) bool {
	return v != nil && v.Status == model.VideoStatusPublished && v.AuthorStatus == model.UserStatusActive
}

func canViewUser(u *model.User) bool {
	return u != nil && u.Status == model.UserStatusActive
}

func cleanVideoDescription(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	d := strings.TrimSpace(*raw)
	if d == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(d) > maxVideoDescriptionLen {
		return nil, apperror.ErrInvalidVideo
	}
	return &d, nil
}

func isValidHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}
