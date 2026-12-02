-- The inactive account policy (#341, docs/contracts/inactivity/).
--
-- account_activity: the durable last activity of an account: a sign-in (a
-- new session) or any authenticated request with a session or a personal
-- access token, copied from their last_used_at stamps by the triggers below
-- (those rows go at sign-out, after 90 idle days or at expiry; this one
-- stays). Times are RFC 3339 UTC to the second and compare as text. Personal
-- data, removed with the account (auth/delete.go), never exported.
--
-- inactivity_marks: the policy's state per account: exempt (an administrator
-- marked it), clock_from (the clock starts again: re-enabled, exemption
-- removed), warned_at with the dates the warning named (disable_due_at,
-- delete_due_at; an action never comes earlier), disabled_at (the policy
-- disabled the account; an administrator's disable leaves it NULL).
-- Personal data, removed with the account, never exported.
--
-- inactivity_policy: the one row of the server's policy, off by default
-- (owner decision 2026-11-27); the suggested timeline is a warning at 11
-- months and deletion at 12. A step of 0 months is off. enabled_at is the
-- last time it was switched on. Server data.
--
-- inactivity_exempt_groups: groups whose active members are exempt (#313).
-- Server data; the group deletion removes its row (internal/groups).
--
-- Foreign keys are declarative only (db.go, decision #1).
CREATE TABLE account_activity (
    user_id INTEGER PRIMARY KEY REFERENCES users (id),
    last_active_at TEXT NOT NULL
);

CREATE TABLE inactivity_marks (
    user_id INTEGER PRIMARY KEY REFERENCES users (id),
    exempt INTEGER NOT NULL DEFAULT 0 CHECK (exempt IN (0, 1)),
    clock_from TEXT,
    warned_at TEXT,
    disable_due_at TEXT,
    delete_due_at TEXT,
    disabled_at TEXT
);

CREATE TABLE inactivity_policy (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    enabled INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
    warn_months INTEGER NOT NULL DEFAULT 11,
    disable_months INTEGER NOT NULL DEFAULT 0,
    delete_months INTEGER NOT NULL DEFAULT 12,
    exempt_token_holders INTEGER NOT NULL DEFAULT 1 CHECK (exempt_token_holders IN (0, 1)),
    enabled_at TEXT,
    updated_at TEXT NOT NULL,
    updated_by INTEGER REFERENCES users (id)
);
INSERT INTO inactivity_policy (id, updated_at) VALUES (1, strftime('%Y-%m-%dT%H:%M:%SZ', 'now'));

CREATE TABLE inactivity_exempt_groups (
    group_id INTEGER PRIMARY KEY REFERENCES user_groups (id),
    created_at TEXT NOT NULL
);

-- The backfill: the newest evidence the server has of each account (its
-- sessions, its access tokens' last use, the server's write stamps of its
-- synced rows, its creation), never later than now.
INSERT INTO account_activity (user_id, last_active_at)
SELECT u.id, MIN(strftime('%Y-%m-%dT%H:%M:%SZ', 'now'), MAX(
    u.created_at,
    COALESCE((SELECT MAX(MAX(s.last_used_at, s.created_at)) FROM sessions s WHERE s.user_id = u.id), ''),
    COALESCE((SELECT MAX(t.last_used_at) FROM access_tokens t WHERE t.user_id = u.id), ''),
    COALESCE((SELECT MAX(k.updated_at) FROM keyed_rows k WHERE k.user_id = u.id), ''),
    COALESCE((SELECT MAX(e.updated_at) FROM study_events e WHERE e.user_id = u.id), '')))
FROM users u;

-- A sign-in (a new session) and every stamp of a session's or a token's
-- last use move the account's activity forward (never back).
CREATE TRIGGER account_activity_session_new AFTER INSERT ON sessions
BEGIN
    INSERT INTO account_activity (user_id, last_active_at) VALUES (NEW.user_id, NEW.last_used_at)
    ON CONFLICT (user_id) DO UPDATE SET last_active_at = excluded.last_active_at
    WHERE excluded.last_active_at > account_activity.last_active_at;
END;

CREATE TRIGGER account_activity_session_used AFTER UPDATE OF last_used_at ON sessions
BEGIN
    INSERT INTO account_activity (user_id, last_active_at) VALUES (NEW.user_id, NEW.last_used_at)
    ON CONFLICT (user_id) DO UPDATE SET last_active_at = excluded.last_active_at
    WHERE excluded.last_active_at > account_activity.last_active_at;
END;

CREATE TRIGGER account_activity_token_used AFTER UPDATE OF last_used_at ON access_tokens
WHEN NEW.last_used_at IS NOT NULL
BEGIN
    INSERT INTO account_activity (user_id, last_active_at) VALUES (NEW.user_id, NEW.last_used_at)
    ON CONFLICT (user_id) DO UPDATE SET last_active_at = excluded.last_active_at
    WHERE excluded.last_active_at > account_activity.last_active_at;
END;
