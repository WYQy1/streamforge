ALTER TABLE video_comments
    DROP COLUMN reply_to_user_id;

ALTER TABLE videos
    DROP COLUMN removed_reason;

DROP TABLE IF EXISTS video_reviews;
