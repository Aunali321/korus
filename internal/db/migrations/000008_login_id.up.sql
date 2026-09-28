-- A login is the chain of refresh tokens that rotation produces from one sign-in.
-- Media tokens are bound to it, so they outlive rotation but not logout.
ALTER TABLE refresh_tokens ADD COLUMN login_id TEXT NOT NULL DEFAULT '';
UPDATE refresh_tokens SET login_id = session_token;
CREATE INDEX idx_refresh_tokens_login_id ON refresh_tokens(login_id);
