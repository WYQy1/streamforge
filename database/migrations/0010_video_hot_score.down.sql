DROP INDEX idx_status_score_id ON videos;

ALTER TABLE videos
    DROP COLUMN hot_score;
