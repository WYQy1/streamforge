-- 回复列表按 (parent_id, status) 过滤，并按 (created_at, id) 倒序翻页。
-- 原来的单列 idx_parent_id 只覆盖过滤、覆盖不了排序，回复量大时会回表 + filesort。
-- 新索引以 parent_id 为最左前缀，完全覆盖旧索引，因此一并删掉。
ALTER TABLE video_comments
    ADD INDEX idx_parent_status_created_id (parent_id, status, created_at, id),
    DROP INDEX idx_parent_id;