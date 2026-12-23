CREATE INDEX idx_follower_created
ON user_follows (follower_id, created_at);