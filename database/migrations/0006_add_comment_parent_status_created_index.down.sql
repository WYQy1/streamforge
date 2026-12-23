ALTER TABLE video_comments
    ADD INDEX idx_parent_id (parent_id),
    DROP INDEX idx_parent_status_created_id;