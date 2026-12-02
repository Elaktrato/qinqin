-- Friends (#236, docs/contracts/friends/): study together on one server.
--
-- friend_requests: user_id asks target_id to be friends. target_id is NULL
-- for a request that reached nobody (an unknown name or email, a blocked or
-- switched-off person): it looks the same to the requester, so the form is
-- no account oracle. label is what the requester typed (or the name they
-- picked). Requests end after 30 days.
--
-- friends: one row per direction of a friendship (user_id sees target_id);
-- muted: user_id mutes nudges from target_id.
--
-- friend_sharing: what user_id shares with every friend; no row: nothing.
--
-- friend_nudges: a nudge from user_id to target_id, shown until seen; one
-- unseen per pair (a new one replaces it).
--
-- friend_goals: one shared goal per pair (user_id < target_id): minutes a
-- day in the ISO week starting on week (YYYY-MM-DD, a Monday), proposed by
-- one of the two, active once the other accepted.
--
-- All user data of both people: removed with either account (auth/delete.go),
-- never in a personal export, never restored (the ids are this server's).
CREATE TABLE friend_requests (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id),
    target_id INTEGER REFERENCES users (id),
    label TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE INDEX idx_friend_requests_user ON friend_requests (user_id);
CREATE INDEX idx_friend_requests_target ON friend_requests (target_id) WHERE target_id IS NOT NULL;

CREATE TABLE friends (
    user_id INTEGER NOT NULL REFERENCES users (id),
    target_id INTEGER NOT NULL REFERENCES users (id),
    muted INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    PRIMARY KEY (user_id, target_id),
    CHECK (user_id <> target_id)
);
CREATE INDEX idx_friends_target ON friends (target_id);

CREATE TABLE friend_sharing (
    user_id INTEGER PRIMARY KEY REFERENCES users (id),
    streak INTEGER NOT NULL DEFAULT 0,
    goal INTEGER NOT NULL DEFAULT 0,
    week INTEGER NOT NULL DEFAULT 0,
    course INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL
);

CREATE TABLE friend_nudges (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id),
    target_id INTEGER NOT NULL REFERENCES users (id),
    kind TEXT NOT NULL CHECK (kind IN ('keepGoing', 'studyTogether')),
    created_at TEXT NOT NULL,
    seen_at TEXT
);
CREATE INDEX idx_friend_nudges_target ON friend_nudges (target_id);
CREATE INDEX idx_friend_nudges_user ON friend_nudges (user_id);

CREATE TABLE friend_goals (
    user_id INTEGER NOT NULL REFERENCES users (id),
    target_id INTEGER NOT NULL REFERENCES users (id),
    proposed_by INTEGER NOT NULL,
    minutes INTEGER NOT NULL CHECK (minutes BETWEEN 5 AND 240),
    week TEXT NOT NULL,
    accepted_at TEXT,
    created_at TEXT NOT NULL,
    PRIMARY KEY (user_id, target_id),
    CHECK (user_id < target_id)
);
CREATE INDEX idx_friend_goals_target ON friend_goals (target_id);
