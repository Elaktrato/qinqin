-- A code mailed to confirm a sensitive change (#424): an account whose
-- sign-in asks for an emailed code re-confirms adding a passkey or an
-- authenticator, an access token, deleting the account and the like with one
-- (kind reauth). SQLite cannot change a CHECK in place: the table is rebuilt
-- with the same columns and indexes.
CREATE TABLE auth_challenges_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    token_hash TEXT NOT NULL UNIQUE,
    kind TEXT NOT NULL CHECK (kind IN ('mfa','email_login','email_verify','mfa_enable','reauth')),
    user_id INTEGER,
    email_norm TEXT NOT NULL DEFAULT '',
    code_hash TEXT NOT NULL DEFAULT '',
    sends INTEGER NOT NULL DEFAULT 0,
    last_sent_at TEXT,
    attempts INTEGER NOT NULL DEFAULT 0,
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL,
    device TEXT NOT NULL DEFAULT '',
    first_factor TEXT NOT NULL DEFAULT 'password',
    methods TEXT NOT NULL DEFAULT ''
);
INSERT INTO auth_challenges_new (id, token_hash, kind, user_id, email_norm, code_hash, sends, last_sent_at, attempts,
    expires_at, created_at, device, first_factor, methods)
SELECT id, token_hash, kind, user_id, email_norm, code_hash, sends, last_sent_at, attempts,
    expires_at, created_at, device, first_factor, methods FROM auth_challenges;
DROP TABLE auth_challenges;
ALTER TABLE auth_challenges_new RENAME TO auth_challenges;
CREATE INDEX idx_auth_challenges_user ON auth_challenges (user_id);
CREATE INDEX idx_auth_challenges_expires ON auth_challenges (expires_at);
