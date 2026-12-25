-- 审核域留痕与下架/回复对象扩展。
-- video_reviews 为 append-only 流水：approve / reject / resubmit / takedown / restore 全部落一行，
-- 不在此表做 UPDATE / DELETE。重提次数直接统计 action='resubmit' 的行数，不额外维护计数列。
CREATE TABLE IF NOT EXISTS video_reviews (
    id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    video_id      BIGINT UNSIGNED NOT NULL,
    reviewer_id   BIGINT UNSIGNED NOT NULL,
    reviewer_type VARCHAR(16)  NOT NULL DEFAULT 'human',
    action        VARCHAR(32)  NOT NULL,
    reason_code   VARCHAR(32)  NULL,
    reason        VARCHAR(255) NULL,
    created_at    DATETIME(3)  NOT NULL,
    KEY idx_video_action_created (video_id, action, created_at),
    KEY idx_reviewer_created (reviewer_id, created_at)
);

ALTER TABLE videos
    ADD COLUMN removed_reason VARCHAR(255) NULL AFTER reviewed_at;

ALTER TABLE video_comments
    ADD COLUMN reply_to_user_id BIGINT UNSIGNED NULL AFTER parent_id;
