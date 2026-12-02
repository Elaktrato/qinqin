-- Defaults for new users and groups (#314, docs/contracts/defaults/).
--
-- server_default_profile: the server's default profile (one row, id 1).
-- group_default_profiles: a group's default profile. data is the profile
-- in normal form (defaults.Parse); no row is the empty profile. Server
-- data (storage group server): they belong to the server and its groups and
-- name no user (the audit log keeps who changed them). Deleting a group
-- deletes its row (internal/groups, in the same transaction: foreign keys
-- are declarative only, db.go decision #1).
--
-- default_marks: the ledger of what a default wrote for a user: target
-- (interfaceLanguage, appearance, feature:<id>, ws:<id>:setting:<key>,
-- ws:<id>:row:<key>, ws:<id>:deck:<deck key>) and the value written, as
-- canonical JSON. A target whose value is still its mark is not the user's
-- choice, so a higher-ranking default may replace it; anything else is
-- never touched. pending marks a deck grant the web client has not copied
-- yet. User data: deleted with the account and with its workspace; never
-- exported and dropped on a personal restore (bookkeeping).
CREATE TABLE server_default_profile (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    data TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE group_default_profiles (
    group_id INTEGER PRIMARY KEY REFERENCES user_groups (id),
    data TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE default_marks (
    user_id INTEGER NOT NULL REFERENCES users (id),
    workspace_id INTEGER REFERENCES workspaces (id),
    target TEXT NOT NULL,
    value TEXT NOT NULL,
    pending INTEGER NOT NULL DEFAULT 0 CHECK (pending IN (0, 1)),
    applied_at TEXT NOT NULL,
    PRIMARY KEY (user_id, target)
);

CREATE INDEX default_marks_pending ON default_marks (user_id) WHERE pending = 1;
