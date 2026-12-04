-- Pending changes of a confirmed email address (#378, docs/contracts/auth/README.md
-- "Changing a confirmed address").
--
-- email_changes: at most one per user. new_email/new_email_norm: the address
-- asked for (both NULL: the address is being removed). old_email_norm: the
-- confirmed address the change started from (completion re-checks it).
-- token_hash: SHA-256 of the 256-bit token of the link mailed to the old
-- address (the token itself is never stored). new_confirmed_at: the code
-- mailed to the new address was entered (set at once for a removal);
-- old_confirmed_at: the old address's link was confirmed. Both set: the change
-- is applied and the row deleted. A row lives 24 hours (expires_at), the
-- janitor removes it afterwards.
-- User data: security data, never exported; goes with the account
-- (auth/delete.go) and with every containment action (auth/session.go).
-- Foreign keys are declarative only (db.go, decision #1).
CREATE TABLE email_changes (
    user_id INTEGER PRIMARY KEY REFERENCES users (id),
    new_email TEXT,
    new_email_norm TEXT,
    old_email_norm TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    new_confirmed_at TEXT,
    old_confirmed_at TEXT,
    created_at TEXT NOT NULL,
    expires_at TEXT NOT NULL
);
CREATE INDEX idx_email_changes_expires ON email_changes (expires_at);
