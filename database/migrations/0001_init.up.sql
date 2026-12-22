-- 0001 基线：把"接管迁移之前就存在的库"原样描述出来。
-- 之后任何表结构变化都新增 000N_xxx.up.sql，不再回头改这个文件。
-- 建库由 `make db-init` 负责（库名走变量），所以这里不写 CREATE DATABASE / USE。

CREATE TABLE IF NOT EXISTS users (
    id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username      VARCHAR(64)  NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    nickname      VARCHAR(64)  NOT NULL,
    avatar_url    VARCHAR(512),
    status        TINYINT UNSIGNED NOT NULL DEFAULT 1,
    created_at    DATETIME(3) NOT NULL,
    updated_at    DATETIME(3) NOT NULL,
    UNIQUE KEY uk_username (username)
);

CREATE TABLE IF NOT EXISTS videos (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    author_id       BIGINT UNSIGNED NOT NULL,
    title           VARCHAR(255) NOT NULL,
    description     TEXT,
    video_url       VARCHAR(512) NOT NULL,
    cover_url       VARCHAR(512),
    duration        INT UNSIGNED NOT NULL DEFAULT 0,
    status          TINYINT UNSIGNED NOT NULL DEFAULT 0,
    likes_count     BIGINT UNSIGNED NOT NULL DEFAULT 0,
    favorites_count BIGINT UNSIGNED NOT NULL DEFAULT 0,
    comments_count  BIGINT UNSIGNED NOT NULL DEFAULT 0,
    views_count     BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at      DATETIME(3) NOT NULL,
    updated_at      DATETIME(3) NOT NULL,
    KEY idx_author_status_created_id (author_id, status, created_at, id),
    KEY idx_status_created_id (status, created_at, id)
);

CREATE TABLE IF NOT EXISTS video_likes (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id    BIGINT UNSIGNED NOT NULL,
    video_id   BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(3) NOT NULL,
    UNIQUE KEY uk_user_video (user_id, video_id),
    KEY idx_video_created (video_id, created_at)
);

CREATE TABLE IF NOT EXISTS video_favorites (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id    BIGINT UNSIGNED NOT NULL,
    video_id   BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(3) NOT NULL,
    UNIQUE KEY uk_user_video (user_id, video_id),
    KEY idx_video_created (video_id, created_at)
);

CREATE TABLE IF NOT EXISTS video_comments (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id    BIGINT UNSIGNED NOT NULL,
    video_id   BIGINT UNSIGNED NOT NULL,
    parent_id  BIGINT UNSIGNED,
    content    TEXT NOT NULL,
    status     TINYINT UNSIGNED NOT NULL DEFAULT 1,
    created_at DATETIME(3) NOT NULL,
    updated_at DATETIME(3) NOT NULL,
    KEY idx_video_status_created_id (video_id, status, created_at, id),
    KEY idx_parent_id (parent_id)
);

CREATE TABLE IF NOT EXISTS user_follows (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    follower_id BIGINT UNSIGNED NOT NULL,
    followee_id BIGINT UNSIGNED NOT NULL,
    created_at  DATETIME(3) NOT NULL,
    UNIQUE KEY uk_follower_followee (follower_id, followee_id),
    KEY idx_followee_created (followee_id, created_at)
);

CREATE TABLE IF NOT EXISTS tags (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name       VARCHAR(64) NOT NULL,
    created_at DATETIME(3) NOT NULL,
    UNIQUE KEY uk_name (name)
);

CREATE TABLE IF NOT EXISTS video_tags (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    video_id   BIGINT UNSIGNED NOT NULL,
    tag_id     BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(3) NOT NULL,
    UNIQUE KEY uk_video_tag (video_id, tag_id),
    KEY idx_tag_video (tag_id, video_id)
);

CREATE TABLE IF NOT EXISTS outbox_messages (
    id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    aggregate_type VARCHAR(64) NOT NULL,
    aggregate_id   BIGINT UNSIGNED NOT NULL,
    event_type     VARCHAR(128) NOT NULL,
    payload        JSON NOT NULL,
    status         TINYINT UNSIGNED NOT NULL DEFAULT 0,
    created_at     DATETIME(3) NOT NULL,
    KEY idx_status_created_id (status, created_at, id)
);
