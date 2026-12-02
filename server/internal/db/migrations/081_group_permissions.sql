-- Permissions per group (#319, docs/contracts/group-permissions/).
--
-- permission_defaults: the server default of a permission key, for users
-- in no group and for groups that inherit. A row only for a default the
-- administrator changed; no row is the built-in default (allowed).
--
-- group_permissions: what a group gives its members for one key. value is
-- the server admin's choice: NULL (inherit the default), 'allow' or 'deny'.
-- narrowed is a group admin's narrowing: 1 makes the group's value deny. A
-- row with value NULL and narrowed 0 is deleted. Rows of a key this
-- version does not know are ignored on read.
--
-- Server data (storage group server): they belong to the server and its
-- groups, not to a person, and name no user (the audit log keeps who
-- changed what). Deleting a group deletes its rows (internal/groups, in the
-- same transaction: foreign keys are declarative only, db.go decision #1).
CREATE TABLE permission_defaults (
    perm_key TEXT PRIMARY KEY,
    allowed INTEGER NOT NULL CHECK (allowed IN (0, 1)),
    updated_at TEXT NOT NULL
);

CREATE TABLE group_permissions (
    group_id INTEGER NOT NULL REFERENCES user_groups (id),
    perm_key TEXT NOT NULL,
    value TEXT CHECK (value IN ('allow', 'deny')),
    narrowed INTEGER NOT NULL DEFAULT 0 CHECK (narrowed IN (0, 1)),
    updated_at TEXT NOT NULL,
    PRIMARY KEY (group_id, perm_key)
);
