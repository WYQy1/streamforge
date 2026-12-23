ALTER TABLE user_sessions
ADD COLUMN rotated_to_token_ciphertext TEXT NULL AFTER rotated_at;