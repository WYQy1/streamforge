-- 浏览量去重日志：同一 viewer_key 对同一视频每天最多计 1 次。
-- 唯一键是防重兜底，写入用 INSERT IGNORE，RowsAffected=1 才给 views_count +1。
CREATE TABLE IF NOT EXISTS video_view_logs (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    video_id   BIGINT UNSIGNED NOT NULL,
    viewer_key VARCHAR(128) NOT NULL,
    view_date  DATE NOT NULL,
    created_at DATETIME(3) NOT NULL,
    UNIQUE KEY uk_video_viewer_date (video_id, viewer_key, view_date),
    KEY idx_view_date (view_date)
);
