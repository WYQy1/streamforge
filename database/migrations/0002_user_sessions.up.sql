CREATE TABLE IF NOT EXISTS user_sessions (
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id      BIGINT UNSIGNED NOT NULL,
    family_id    CHAR(36)    NOT NULL,
    token_hash   CHAR(64)    NOT NULL,
    expires_at   DATETIME(3) NOT NULL,
    created_at   DATETIME(3) NOT NULL,
    last_used_at DATETIME(3) NULL,
    rotated_at   DATETIME(3) NULL,
    revoked_at   DATETIME(3) NULL,
    UNIQUE KEY uk_token_hash (token_hash),
    KEY idx_family (family_id),
    KEY idx_user (user_id),
    KEY idx_expires_at (expires_at)
);
