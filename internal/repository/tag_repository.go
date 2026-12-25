package repository

import (
	"context"
	"errors"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type TagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

func (r *TagRepository) Create(ctx context.Context, tag *model.Tag) error {
	return createRelation(ctx, r.db, tag, apperror.ErrTagAlreadyExists)
}

func (r *TagRepository) GetByID(ctx context.Context, id uint64) (*model.Tag, error) {
	var tag model.Tag
	err := r.db.WithContext(ctx).First(&tag, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrTagNotFound
	}
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func (r *TagRepository) List(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Tag], error) {
	limit = normalizeLimit(limit)
	query := applyKeyset(
		r.db.WithContext(ctx).Model(&model.Tag{}),
		"created_at", "id", cursor, keysetDesc,
	)
	tags := make([]model.Tag, 0, limit+1)
	if err := query.Limit(limit + 1).Find(&tags).Error; err != nil {
		return pagination.Page[model.Tag]{}, err
	}
	return buildPage(tags, limit, func(t model.Tag) pagination.Cursor {
		return pagination.Cursor{CreatedAt: t.CreatedAt, ID: t.ID}
	}), nil
}

func (r *TagRepository) ListByIDs(ctx context.Context, ids []uint64) ([]model.Tag, error) {
	tags := make([]model.Tag, 0, len(ids))
	if len(ids) == 0 {
		return tags, nil
	}
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&tags).Error; err != nil {
		return nil, err
	}
	return tags, nil
}

func (r *TagRepository) ListByVideoID(ctx context.Context, videoID uint64) ([]model.Tag, error) {
	tags := make([]model.Tag, 0)
	err := r.db.WithContext(ctx).
		Table("tags AS t").
		Select("t.id, t.name, t.created_at").
		Joins("JOIN video_tags AS vt ON vt.tag_id = t.id").
		Where("vt.video_id = ?", videoID).
		Order("vt.id ASC").
		Find(&tags).Error
	if err != nil {
		return nil, err
	}
	return tags, nil
}

// Delete 在同一个事务里删除标签及其视频关联；标签不存在时返回 ErrTagNotFound。
func (r *TagRepository) Delete(ctx context.Context, tx *gorm.DB, tagID uint64) error {
	if err := tx.WithContext(ctx).Where("tag_id = ?", tagID).Delete(&model.VideoTag{}).Error; err != nil {
		return err
	}
	result := tx.WithContext(ctx).Delete(&model.Tag{}, tagID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.ErrTagNotFound
	}
	return nil
}

// SetVideoTags 整体覆盖某个视频的标签：先删旧关联，再批量插入新关联。
func (r *TagRepository) SetVideoTags(ctx context.Context, tx *gorm.DB, videoID uint64, tagIDs []uint64) error {
	if err := tx.WithContext(ctx).Where("video_id = ?", videoID).Delete(&model.VideoTag{}).Error; err != nil {
		return err
	}
	if len(tagIDs) == 0 {
		return nil
	}
	rows := make([]model.VideoTag, 0, len(tagIDs))
	for _, tagID := range tagIDs {
		rows = append(rows, model.VideoTag{VideoID: videoID, TagID: tagID})
	}
	return tx.WithContext(ctx).Create(&rows).Error
}

func (r *TagRepository) ListPublishedByTag(ctx context.Context, tagID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	query := r.db.WithContext(ctx).
		Table("videos AS v").
		Select(videoWithAuthorSelect).
		Joins("JOIN users AS u ON u.id = v.author_id").
		Joins("JOIN video_tags AS vt ON vt.video_id = v.id").
		Where("vt.tag_id = ? AND v.status = ? AND u.status = ?", tagID, model.VideoStatusPublished, model.UserStatusActive)
	return listVideoPage(ctx, query, cursor, limit)
}
