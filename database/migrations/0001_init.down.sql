-- 回滚到"迁移接管前"的状态：只删 0001 建的表。
-- 顺序按读写依赖倒着来，虽然当前没有物理外键，但保持这个习惯。

DROP TABLE IF EXISTS outbox_messages;
DROP TABLE IF EXISTS video_tags;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS user_follows;
DROP TABLE IF EXISTS video_comments;
DROP TABLE IF EXISTS video_favorites;
DROP TABLE IF EXISTS video_likes;
DROP TABLE IF EXISTS videos;
DROP TABLE IF EXISTS users;
