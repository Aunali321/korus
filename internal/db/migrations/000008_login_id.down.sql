DROP INDEX idx_refresh_tokens_login_id;
ALTER TABLE refresh_tokens DROP COLUMN login_id;
