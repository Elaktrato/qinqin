-- The pending old token of a session that moved to the cookie (#377 follow-up, retire on first use, owner 2026-12-07;
-- docs/superpowers/plans/2026-12-07-377-cookie-move-race.md). POST /api/auth/session/cookie replaces a bearer
-- session's token in place and keeps the SHA-256 of the token it replaced here, so a move whose answer was lost does
-- not sign the user out: that token still works as a bearer, and may move again, until the first request with the new
-- cookie clears it. NULL: none pending. A hash only, like token_hash; it goes with the row (sign-out, revocation,
-- expiry, deletion) and every credential revocation clears it.
ALTER TABLE sessions ADD COLUMN old_token_hash TEXT;

CREATE UNIQUE INDEX idx_sessions_old_token ON sessions (old_token_hash) WHERE old_token_hash IS NOT NULL;
