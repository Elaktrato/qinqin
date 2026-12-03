-- Group challenges (#334, docs/contracts/challenges/).
--
-- challenges: a time-limited challenge of group_id, made by user_id (a group
-- admin, or a member where the group allows it). start_date and end_date are
-- learner dates (YYYY-MM-DD), inclusive. total_kind and total_amount are the
-- optional shared total (both NULL: none); ranking is the ranking switch.
-- challenge_members: user_id joined challenge_id with their own target: a
-- kind, the workspace it counts in, the amount, and for a course target the
-- course pack and unit. met_seen and end_seen mark the notices dismissed.
-- challenge_group_settings: a group's switch that lets members create
-- challenges (no row: off).
-- User data: a challenge goes with its creator's account and its group, a
-- target with its person and its workspace (auth/delete.go,
-- groups.Delete, workspaces/delete.go); never in a personal export.
-- Foreign keys are declarative only (db.go, decision #1).
CREATE TABLE challenges (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id INTEGER NOT NULL, -- user_groups.id
    user_id INTEGER NOT NULL REFERENCES users (id),
    name TEXT NOT NULL,
    start_date TEXT NOT NULL,
    end_date TEXT NOT NULL,
    total_kind TEXT,
    total_amount INTEGER,
    ranking INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);
CREATE INDEX idx_challenges_group ON challenges (group_id, end_date);
CREATE INDEX idx_challenges_user ON challenges (user_id);

CREATE TABLE challenge_members (
    challenge_id INTEGER NOT NULL, -- challenges.id
    user_id INTEGER NOT NULL REFERENCES users (id),
    workspace_id INTEGER NOT NULL REFERENCES workspaces (id),
    kind TEXT NOT NULL,
    amount INTEGER NOT NULL,
    course TEXT NOT NULL DEFAULT '',
    unit TEXT NOT NULL DEFAULT '',
    met_seen INTEGER NOT NULL DEFAULT 0,
    end_seen INTEGER NOT NULL DEFAULT 0,
    joined_at TEXT NOT NULL,
    PRIMARY KEY (challenge_id, user_id)
);
CREATE INDEX idx_challenge_members_user ON challenge_members (user_id);
CREATE INDEX idx_challenge_members_workspace ON challenge_members (workspace_id);

CREATE TABLE challenge_group_settings (
    group_id INTEGER PRIMARY KEY, -- user_groups.id
    members_create INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL
);
