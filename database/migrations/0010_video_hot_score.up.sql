-- 推荐热度分物化：不再每次查询现算表达式，由定时任务周期性重算。
-- 两次重算之间排序键不变，保证翻页在窗口内单调（不漏数据）。
ALTER TABLE videos
    ADD COLUMN hot_score BIGINT NOT NULL DEFAULT 0 AFTER views_count;

CREATE INDEX idx_status_score_id ON videos (status, hot_score, id);
