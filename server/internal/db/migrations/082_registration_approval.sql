-- Registration approval queue (#321, docs/contracts/auth/registrations.json).
--
-- auth_settings gains the mode 'approval': anyone may ask for an account and
-- an administrator approves it first. SQLite cannot change a CHECK, so the
-- one-row table is rebuilt (create, copy, drop, rename; 032's pattern), keeping
-- every column, #316's password policy (080) included.
--
-- registration_requests: the waiting sign-ups. A request is NOT an account:
-- no users row exists until an administrator approves it, so no session,
-- token, reset link or data can exist for it. username_key (NFKC + case
-- fold) is unique among the waiting ones; the users table is checked by the
-- code. hash: the argon2id digest, moved to users on approval. email: as
-- typed, unverified (#325). language: the decision mail's language.
-- group_id: the group of a group admin's invite, pre-selected on approval
-- (cleared when the group is deleted). Expired requests (30 days) are
-- deleted by the auth janitor. Server data: in the server backup, in no
-- personal export (nobody's account yet).
--
-- invites: every invite now expires (#325 finding 10, capped at 90 days by
-- the code); the ones that never expired get 30 days from this upgrade.
CREATE TABLE auth_settings_new (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    registration TEXT NOT NULL DEFAULT 'closed' CHECK (registration IN ('closed','invite','approval','open')),
    email_policy TEXT NOT NULL DEFAULT 'off' CHECK (email_policy IN ('off','optional','required')),
    mfa_enforced INTEGER NOT NULL DEFAULT 0,
    email_code_login INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL,
    updated_by INTEGER,
    -- #316 (migration 080): the password policy's adjustable part.
    password_min_length INTEGER NOT NULL DEFAULT 12
        CHECK (password_min_length BETWEEN 12 AND 128),
    password_max_age_days INTEGER NOT NULL DEFAULT 0
        CHECK (password_max_age_days BETWEEN 0 AND 3650)
);
INSERT INTO auth_settings_new (id, registration, email_policy, mfa_enforced, email_code_login, updated_at, updated_by,
    password_min_length, password_max_age_days)
SELECT id, registration, email_policy, mfa_enforced, email_code_login, updated_at, updated_by,
    password_min_length, password_max_age_days FROM auth_settings;
DROP TABLE auth_settings;
ALTER TABLE auth_settings_new RENAME TO auth_settings;

CREATE TABLE registration_requests (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    username_key TEXT NOT NULL UNIQUE,
    hash TEXT NOT NULL,
    email TEXT,
    email_norm TEXT,
    language TEXT NOT NULL DEFAULT '',
    group_id INTEGER REFERENCES user_groups (id),
    created_at TEXT NOT NULL,
    expires_at TEXT NOT NULL
);
CREATE INDEX idx_registration_requests_expires ON registration_requests (expires_at);

UPDATE invites SET expires_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now', '+30 days') WHERE expires_at IS NULL;
