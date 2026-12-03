-- User groups with group admins (#313, docs/contracts/groups/).
--
-- user_groups: a group of users on this server (a family, a class, a team).
-- name_norm is the case-folded name, unique. locked: members cannot leave
-- (a group admin still can, unless the last one). allow_new_accounts: the
-- group admins' invites may create accounts (only the server admin sets it).
-- Server data: in the server backup, never in a personal export.
--
-- group_members: who is in which group. role member | group_admin; status
-- pending (a group admin asked, the person has not accepted) | active.
-- join_seq is set when the membership becomes active, from one server-wide
-- counter: the join order the group defaults (#314) apply in. Personal
-- data: removed with the account (auth/delete.go); a personal backup lists
-- the memberships for information only.
--
-- invites.group_id: a group invite is an ordinary invite that also names a
-- group (the same hashing, counting, expiry and revocation).
--
-- Foreign keys are declarative only (db.go, decision #1): deleting a group
-- removes its members and invites by explicit statements (internal/groups).
CREATE TABLE user_groups (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    name_norm TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    locked INTEGER NOT NULL DEFAULT 0 CHECK (locked IN (0, 1)),
    allow_new_accounts INTEGER NOT NULL DEFAULT 0 CHECK (allow_new_accounts IN (0, 1)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE group_members (
    group_id INTEGER NOT NULL REFERENCES user_groups (id),
    user_id INTEGER NOT NULL REFERENCES users (id),
    role TEXT NOT NULL CHECK (role IN ('member', 'group_admin')),
    status TEXT NOT NULL CHECK (status IN ('pending', 'active')),
    join_seq INTEGER,
    joined_at TEXT,
    created_at TEXT NOT NULL,
    PRIMARY KEY (group_id, user_id),
    CHECK ((status = 'active') = (join_seq IS NOT NULL AND joined_at IS NOT NULL))
);
CREATE INDEX idx_group_members_user ON group_members (user_id);

ALTER TABLE invites ADD COLUMN group_id INTEGER REFERENCES user_groups (id);
CREATE INDEX idx_invites_group ON invites (group_id) WHERE group_id IS NOT NULL;
