-- 审核留痕：reject_reason 给作者看被拒原因，reviewed_at 记录最近一次审核时间。
-- 两者都可为空：待审核、以及已发布但从未被拒过的视频不需要。
ALTER TABLE videos
    ADD COLUMN reject_reason VARCHAR(255) NULL AFTER status,
    ADD COLUMN reviewed_at DATETIME(3) NULL AFTER reject_reason;