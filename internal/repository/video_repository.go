package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// videoWithAuthorSelect 是列表与详情统一的取列：视频自身字段 + 作者昵称头像，
// 避免前端拿到一条视频后再逐条请求作者信息。
const videoWithAuthorSelect = "v.*, u.nickname AS author_nickname, u.avatar_url AS author_avatar_url, u.status AS author_status"

// defaultListLimit 是各列表查询在未显式指定 limit 时的默认条数。
const defaultListLimit = 20

const (
	keysetDesc keysetOrder = iota // 新的在前：主feed、审核列表、关注列表
	keysetAsc                     // 旧的在前：评论回复按对话顺序读
)

// hotScoreTableExpr 是不带表别名的热度分 SQL 表达式，用于 UPDATE 重算。
const hotScoreTableExpr = "(likes_count * 3 + favorites_count * 4 + comments_count * 2 + views_count DIV 10)"

// likeEscapeChar 是 LIKE 的转义符。不用反斜杠：MySQL 开启 NO_BACKSLASH_ESCAPES
// 后 '\\' 会被当成两个字符，'!' 没有这个歧义。
const likeEscapeChar = "!"

// videoCounterColumns 是 updateCounter 允许更新的计数字段白名单，列名会拼进 SQL，必须先校验。
var videoCounterColumns = map[string]struct{}{"likes_count": {}, "favorites_count": {}, "comments_count": {}, "views_count": {}}

type VideoRepository struct {
	db *gorm.DB
}

// keysetOrder 决定游标比较方向和排序方向，两者必须一致，否则会跳数据。
type keysetOrder int

func NewVideoRepository(db *gorm.DB) *VideoRepository {
	return &VideoRepository{db: db}
}

// GetByID 把驱动层的"没查到"翻成业务错误，service 才不用 import gorm。
// 同时带出作者信息；查询走 LEFT JOIN 之外的 INNER JOIN 是有意的：
// author_id 始终指向存在的用户，缺失即数据异常，不该静默返回空作者。
func (r *VideoRepository) GetByID(ctx context.Context, id uint64) (*model.Video, error) {
	var video model.Video
	err := r.db.WithContext(ctx).Table("videos AS v").Select(videoWithAuthorSelect).Joins("JOIN users AS u ON u.id = v.author_id").Where("v.id = ?", id).Take(&video).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrVideoNotFound
	}
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *VideoRepository) Create(ctx context.Context, video *model.Video) error {
	return r.db.WithContext(ctx).Create(video).Error
}

func (r *VideoRepository) ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	return r.listByStatus(ctx, model.VideoStatusPublished, cursor, limit, true)
}

// ListPending 分页查询待审核视频。
// 管理员要审所有待审内容，所以不做作者启用状态过滤，
// 否则被封禁作者提交的视频会永远卡在队列里没人能处理。
func (r *VideoRepository) ListPending(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	return r.listByStatus(ctx, model.VideoStatusPending, cursor, limit, false)
}

// UpdateStatusIfPending 只允许更新仍处于待审核状态的视频，并记录审核时间。
// 只有拒绝时保留 reject_reason，通过时清空，避免旧原因残留在已发布视频上。
// tx 由调用方传入，保证状态变更与审核流水插入在同一事务内提交。
func (r *VideoRepository) UpdateStatusIfPending(ctx context.Context, tx *gorm.DB, videoID uint64, status uint8, rejectReason *string) error {
	updates := map[string]any{"status": status, "reviewed_at": time.Now(), "reject_reason": nil}
	if status == model.VideoStatusRejected && rejectReason != nil {
		updates["reject_reason"] = *rejectReason
	}
	result := tx.WithContext(ctx).Model(&model.Video{}).Where("id = ? AND status = ?", videoID, model.VideoStatusPending).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		// 区分"视频不存在（404）"和"状态已不是待审核（409）"。
		var count int64
		if err := tx.WithContext(ctx).Model(&model.Video{}).Where("id = ?", videoID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return apperror.ErrVideoNotFound
		}
		return apperror.ErrVideoNotPending
	}
	return nil
}

// DeleteByAuthor 软删除视频：仅作者本人可删，且只允许删除 待审/已发布/已拒绝。
// 已下架（removed）不能由作者自行删除：否则会把"永不物理清理、可申诉"的平台下架
// 转成"30 天后可物理删除"的作者删除，绕过平台留证。
func (r *VideoRepository) DeleteByAuthor(ctx context.Context, videoID, authorID uint64) error {
	return r.db.WithContext(ctx).Model(&model.Video{}).
		Where("id = ? AND author_id = ? AND status IN ?", videoID, authorID,
			[]uint8{model.VideoStatusPending, model.VideoStatusPublished, model.VideoStatusRejected}).
		Update("status", model.VideoStatusDeleted).Error
}

// UpdateContentIfEditable 只允许作者修改 待审/已拒绝 视频的内容字段。
// 用条件更新做并发兜底；RowsAffected=0 时再查一次区分"状态已变"和"内容与原来相同"（MySQL 默认无变化不报 affected rows）。
func (r *VideoRepository) UpdateContentIfEditable(ctx context.Context, videoID, authorID uint64, updates map[string]any) error {
	result := r.db.WithContext(ctx).Model(&model.Video{}).
		Where("id = ? AND author_id = ? AND status IN ?", videoID, authorID, []uint8{model.VideoStatusPending, model.VideoStatusRejected}).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		video, err := r.GetByID(ctx, videoID)
		if err != nil {
			return err
		}
		if video.Status != model.VideoStatusPending && video.Status != model.VideoStatusRejected {
			return apperror.ErrVideoNotEditable
		}
	}
	return nil
}

// ResubmitIfRejected 在事务内把 rejected 改回 pending，清空当前拒绝原因（历史在 video_reviews 中完整保留）。
func (r *VideoRepository) ResubmitIfRejected(ctx context.Context, tx *gorm.DB, videoID uint64) error {
	res := tx.WithContext(ctx).Model(&model.Video{}).
		Where("id = ? AND status = ?", videoID, model.VideoStatusRejected).
		Updates(map[string]any{"status": model.VideoStatusPending, "reject_reason": nil})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperror.ErrVideoNotRejected
	}
	return nil
}

// RestoreDeletedByAuthor 把作者在保留期内软删的视频恢复到 pending 重新审核（不直接回 published，防止已违规内容借恢复绕过审核）。
// cutoff 为删除时间下界（updated_at >= cutoff），时间窗口与状态判断必须在同一条 UPDATE 中原子完成。
func (r *VideoRepository) RestoreDeletedByAuthor(ctx context.Context, tx *gorm.DB, videoID, authorID uint64, cutoff time.Time) error {
	res := tx.WithContext(ctx).Model(&model.Video{}).
		Where("id = ? AND author_id = ? AND status = ? AND updated_at >= ?", videoID, authorID, model.VideoStatusDeleted, cutoff).
		Updates(map[string]any{"status": model.VideoStatusPending})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		video, err := r.GetByID(ctx, videoID)
		if err != nil {
			return err
		}
		if video.Status != model.VideoStatusDeleted {
			return apperror.ErrVideoNotDeleted
		}
		return apperror.ErrRestoreExpired
	}
	return nil
}

// RemovePublished 管理员平台下架：published -> removed，记录下架原因。永不进入物理清理。
func (r *VideoRepository) RemovePublished(ctx context.Context, tx *gorm.DB, videoID uint64, reason string) error {
	res := tx.WithContext(ctx).Model(&model.Video{}).
		Where("id = ? AND status = ?", videoID, model.VideoStatusPublished).
		Updates(map[string]any{"status": model.VideoStatusRemoved, "removed_reason": reason, "reviewed_at": time.Now()})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperror.ErrVideoUnavailable
	}
	return nil
}

// RestoreRemoved 管理员恢复已下架视频（申诉通过）：removed -> published。
func (r *VideoRepository) RestoreRemoved(ctx context.Context, tx *gorm.DB, videoID uint64) error {
	res := tx.WithContext(ctx).Model(&model.Video{}).
		Where("id = ? AND status = ?", videoID, model.VideoStatusRemoved).
		Updates(map[string]any{"status": model.VideoStatusPublished, "removed_reason": nil, "reviewed_at": time.Now()})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperror.ErrVideoNotRemoved
	}
	return nil
}

func (r *VideoRepository) UpdateLikesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error {
	return r.updateCounter(ctx, tx, videoID, "likes_count", delta)
}

func (r *VideoRepository) UpdateFavoritesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error {
	return r.updateCounter(ctx, tx, videoID, "favorites_count", delta)
}

func (r *VideoRepository) UpdateCommentsCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error {
	return r.updateCounter(ctx, tx, videoID, "comments_count", delta)
}

func (r *VideoRepository) ListFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	query := r.db.WithContext(ctx).Table("videos AS v").Select(videoWithAuthorSelect).
		Joins("JOIN user_follows AS f ON v.author_id = f.followee_id").
		Joins("JOIN users AS u ON v.author_id = u.id").
		Where("f.follower_id = ?", userID).
		Where("v.status = ?", model.VideoStatusPublished).
		Where("u.status = ?", model.UserStatusActive)
	return listVideoPage(ctx, query, cursor, limit)
}

// InsertViewLogIfAbsent 用 INSERT IGNORE 写去重日志，唯一键冲突时 RowsAffected=0。
// 必须在事务里与 IncrementViewsTx 一起提交，避免"记了日志没加计数"或反过来。
func (r *VideoRepository) InsertViewLogIfAbsent(ctx context.Context, tx *gorm.DB, videoID uint64, viewerKey string, viewDate string, now time.Time) (bool, error) {
	res := tx.WithContext(ctx).Exec(
		"INSERT IGNORE INTO video_view_logs (video_id, viewer_key, view_date, created_at) VALUES (?, ?, ?, ?)",
		videoID, viewerKey, viewDate, now,
	)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

// IncrementViewsTx 给已发布视频浏览数原子 +1，条件更新防止视频中途下架仍加计数。
func (r *VideoRepository) IncrementViewsTx(ctx context.Context, tx *gorm.DB, videoID uint64) error {
	result := tx.WithContext(ctx).
		Model(&model.Video{}).
		Where("id = ? AND status = ?", videoID, model.VideoStatusPublished).
		UpdateColumn("views_count", gorm.Expr("views_count + ?", 1))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.ErrVideoUnavailable
	}
	return nil
}

// RecomputeHotScores 批量物化热度分。两次重算之间 hot_score 列不变，翻页游标严格单调。
func (r *VideoRepository) RecomputeHotScores(ctx context.Context) error {
	err := r.db.WithContext(ctx).Model(&model.Video{}).
		Where("status = ?", model.VideoStatusPublished).
		UpdateColumn("hot_score", gorm.Expr(hotScoreTableExpr)).Error
	if err != nil {
		return err
	}
	// 非已发布视频分数清零，重新发布后再由下一次重算恢复。
	return r.db.WithContext(ctx).Model(&model.Video{}).
		Where("status <> ? AND hot_score <> 0", model.VideoStatusPublished).
		UpdateColumn("hot_score", 0).Error
}

// ListRecommended 按物化热度倒序返回已发布视频，使用 (hot_score, id) keyset 游标。
func (r *VideoRepository) ListRecommended(ctx context.Context, cursor *pagination.ScoreCursor, limit int) (pagination.RankedPage[model.Video], error) {
	limit = normalizeLimit(limit)
	query := r.db.WithContext(ctx).
		Table("videos AS v").
		Select(videoWithAuthorSelect).
		Joins("JOIN users AS u ON u.id = v.author_id").
		Where("v.status = ?", model.VideoStatusPublished).
		Where("u.status = ?", model.UserStatusActive)
	if cursor != nil {
		query = query.Where(
			"(v.hot_score < ? OR (v.hot_score = ? AND v.id < ?))",
			cursor.Score, cursor.Score, cursor.ID,
		)
	}
	query = query.Order("v.hot_score DESC, v.id DESC")
	videos := make([]model.Video, 0, limit+1)
	if err := query.Limit(limit + 1).Find(&videos).Error; err != nil {
		return pagination.RankedPage[model.Video]{}, err
	}
	page := pagination.RankedPage[model.Video]{HasMore: len(videos) > limit}
	if page.HasMore {
		videos = videos[:limit]
		last := videos[len(videos)-1]
		page.NextCursor = &pagination.ScoreCursor{Score: last.HotScore, ID: last.ID}
	}
	page.Items = videos
	return page, nil
}

// CountPublishedByAuthor 统计某用户已发布的视频数，用于公开主页。
func (r *VideoRepository) CountPublishedByAuthor(ctx context.Context, authorID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Video{}).
		Where("author_id = ? AND status = ?", authorID, model.VideoStatusPublished).
		Count(&count).Error
	return count, err
}

// SumLikesByAuthor 统计某作者所有已发布视频的累计获赞数（下架/软删不计）。
func (r *VideoRepository) SumLikesByAuthor(ctx context.Context, authorID uint64) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&model.Video{}).
		Where("author_id = ? AND status = ?", authorID, model.VideoStatusPublished).
		Select("COALESCE(SUM(likes_count), 0)").Scan(&total).Error
	return total, err
}

// ListPublishedByAuthor 按创建时间倒序返回某用户已发布的视频。
func (r *VideoRepository) ListPublishedByAuthor(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	query := r.db.WithContext(ctx).
		Table("videos AS v").
		Select(videoWithAuthorSelect).
		Joins("JOIN users AS u ON u.id = v.author_id").
		Where("v.author_id = ? AND v.status = ? AND u.status = ?", authorID, model.VideoStatusPublished, model.UserStatusActive)
	return listVideoPage(ctx, query, cursor, limit)
}

func (r *VideoRepository) ListMine(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	query := r.db.WithContext(ctx).
		Table("videos AS v").
		Select(videoWithAuthorSelect).
		Joins("JOIN users AS u ON u.id = v.author_id").
		Where("v.author_id = ? AND v.status IN ?", authorID,
			[]uint8{model.VideoStatusPending, model.VideoStatusPublished, model.VideoStatusRejected, model.VideoStatusRemoved})
	return listVideoPage(ctx, query, cursor, limit)
}

// ListDeletedByAuthor 查询作者回收站：仅返回作者本人软删（deleted）的视频，updated_at 即软删时间。
func (r *VideoRepository) ListDeletedByAuthor(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	query := r.db.WithContext(ctx).
		Table("videos AS v").
		Select(videoWithAuthorSelect).
		Joins("JOIN users AS u ON u.id = v.author_id").
		Where("v.author_id = ? AND v.status = ?", authorID, model.VideoStatusDeleted)
	return listVideoPage(ctx, query, cursor, limit)
}

func (r *VideoRepository) SearchPublished(ctx context.Context, keyword string, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	keyword = "%" + escapeLikeKeyword(keyword) + "%"
	query := r.db.WithContext(ctx).
		Table("videos AS v").
		Select(videoWithAuthorSelect).
		Joins("JOIN users AS u ON u.id = v.author_id").
		Where("v.status = ? AND u.status = ?", model.VideoStatusPublished, model.UserStatusActive).
		Where("(v.title LIKE ? ESCAPE '!' OR v.description LIKE ? ESCAPE '!')", keyword, keyword)
	return listVideoPage(ctx, query, cursor, limit)
}

// HardDeleteExpiredDeleted 物理清理"作者软删超过保留期"的视频及其关联数据。
// 严格只处理 status = deleted（绝不含 removed，平台下架永不物理删）；
// 分批小事务执行，重跑幂等（已删掉的行不会再次命中）。
func (r *VideoRepository) HardDeleteExpiredDeleted(ctx context.Context, cutoff time.Time, batchSize int) (int64, error) {
	if batchSize <= 0 {
		batchSize = 200
	}
	deletedTotal := int64(0)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// FOR UPDATE 锁住这批主表行，防止选出 id 后作者并发恢复，结果子表被删、主表却留下。
		var ids []uint64
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&model.Video{}).
			Where("status = ? AND updated_at < ?", model.VideoStatusDeleted, cutoff).
			Order("id ASC").Limit(batchSize).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		for _, tbl := range []string{"video_view_logs", "video_comments", "video_likes", "video_favorites", "video_tags"} {
			if err := tx.Exec("DELETE FROM "+tbl+" WHERE video_id IN ?", ids).Error; err != nil {
				return err
			}
		}
		// 审核流水 video_reviews 故意保留不删，留作审计依据。
		res := tx.Where("id IN ? AND status = ?", ids, model.VideoStatusDeleted).Delete(&model.Video{})
		if res.Error != nil {
			return res.Error
		}
		deletedTotal = res.RowsAffected
		return nil
	})
	return deletedTotal, err
}

func (r *VideoRepository) listByStatus(ctx context.Context, status uint8, cursor *pagination.Cursor, limit int, activeAuthorsOnly bool) (pagination.Page[model.Video], error) {
	// 关联 users 后 id/status/created_at 在三张表里重名，必须统一带 v. 前缀。
	query := r.db.WithContext(ctx).Table("videos AS v").Select(videoWithAuthorSelect).Joins("JOIN users AS u ON u.id = v.author_id").Where("v.status = ?", status)
	// 公开列表要和 /users/:id 保持一致：作者被禁用后内容不再出现在任何信息流里。
	if activeAuthorsOnly {
		query = query.Where("u.status = ?", model.UserStatusActive)
	}
	return listVideoPage(ctx, query, cursor, limit)
}

// listVideoPage 按 v.created_at DESC, v.id DESC 做 keyset 分页，统一处理 limit 兜底、多取一条和游标生成。
func listVideoPage(ctx context.Context, query *gorm.DB, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	limit = normalizeLimit(limit)
	query = applyKeyset(query.WithContext(ctx), "v.created_at", "v.id", cursor, keysetDesc)
	videos := make([]model.Video, 0, limit+1)
	if err := query.Limit(limit + 1).Find(&videos).Error; err != nil {
		return pagination.Page[model.Video]{}, err
	}
	return buildPage(videos, limit, func(v model.Video) pagination.Cursor {
		return pagination.Cursor{CreatedAt: v.CreatedAt, ID: v.ID}
	}), nil
}

// updateCounter 原子增减视频的计数字段；减到负数前先做下界保护，避免无符号列下溢。
func (r *VideoRepository) updateCounter(ctx context.Context, tx *gorm.DB, videoID uint64, column string, delta int64) error {
	if _, ok := videoCounterColumns[column]; !ok {
		return fmt.Errorf("unsupported video counter column: %s", column)
	}
	query := tx.WithContext(ctx).Model(&model.Video{}).Where("id = ?", videoID)
	if delta < 0 {
		// -(delta+1)+1 的写法避免 delta 为 math.MinInt64 时取反溢出。
		query = query.Where(column+" >= ?", uint64(-(delta+1))+1)
	}
	result := query.UpdateColumn(column, gorm.Expr(column+" + ?", delta))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		var count int64
		if err := tx.WithContext(ctx).Model(&model.Video{}).Where("id = ?", videoID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return apperror.ErrVideoNotFound
		}
		return fmt.Errorf("video %s underflow", column)
	}
	return nil
}

// normalizeLimit 把非法或未指定的 limit 兜底成默认值。
func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}
	return limit
}

// applyKeyset 给查询追加 keyset 分页条件，并按 (timeCol, idCol) 排序。
// 列名由各 repository 以常量形式传入（如 "created_at"、"uf.created_at"），不接受外部输入。
func applyKeyset(query *gorm.DB, timeCol, idCol string, cursor *pagination.Cursor, order keysetOrder) *gorm.DB {
	ascending := order == keysetAsc
	if cursor != nil {
		if ascending {
			query = query.Where("("+timeCol+" > ? OR ("+timeCol+" = ? AND "+idCol+" > ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
		} else {
			query = query.Where("("+timeCol+" < ? OR ("+timeCol+" = ? AND "+idCol+" < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
		}
	}
	if ascending {
		return query.Order(timeCol + " ASC, " + idCol + " ASC")
	}
	return query.Order(timeCol + " DESC, " + idCol + " DESC")
}

// buildPage 把多取一条的结果裁成 limit 条，并用最后一条生成下一页游标。
func buildPage[T any](items []T, limit int, key func(T) pagination.Cursor) pagination.Page[T] {
	page := pagination.Page[T]{HasMore: len(items) > limit}
	if page.HasMore {
		items = items[:limit]
		last := key(items[len(items)-1])
		page.NextCursor = &last
	}
	page.Items = items
	return page
}

// escapeLikeKeyword 转义用户输入里的 LIKE 通配符。
// 不转义的话 q=% 会命中全站、q=_ 会按单字符通配，搜出来的东西完全不受控。
func escapeLikeKeyword(keyword string) string {
	return strings.NewReplacer(likeEscapeChar, likeEscapeChar+likeEscapeChar, "%", likeEscapeChar+"%", "_", likeEscapeChar+"_").Replace(keyword)
}
