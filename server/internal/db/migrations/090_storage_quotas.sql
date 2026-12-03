-- Storage quotas (#317, docs/contracts/storage/quotas.json).
--
-- A limit in bytes for a user's files in total and per counted category
-- (books, journal photos, avatars). NULL: not set here (inherit); 0: no
-- limit, set explicitly. No row anywhere: no limit (quotas are off by
-- default). A quota only refuses new uploads; it never deletes.
--
-- storage_quotas: the server default (scope 'server', group_id NULL, at most
-- one row) and one row per group (scope 'group', #313); a group's row goes
-- with the group (internal/groups). Server data: in the server backup.
--
-- user_storage_quotas: an administrator's override for one user. Removed
-- with the account (auth/delete.go), not in a personal export (it is the
-- administrator's setting), kept on a restore.
CREATE TABLE storage_quotas (
    scope TEXT NOT NULL CHECK (scope IN ('server', 'group')),
    group_id INTEGER REFERENCES user_groups (id),
    total_bytes INTEGER CHECK (total_bytes >= 0),
    books_bytes INTEGER CHECK (books_bytes >= 0),
    journal_photos_bytes INTEGER CHECK (journal_photos_bytes >= 0),
    avatars_bytes INTEGER CHECK (avatars_bytes >= 0),
    updated_at TEXT NOT NULL,
    CHECK ((scope = 'server') = (group_id IS NULL))
);
CREATE UNIQUE INDEX idx_storage_quotas_scope ON storage_quotas (scope, IFNULL(group_id, 0));

CREATE TABLE user_storage_quotas (
    user_id INTEGER PRIMARY KEY REFERENCES users (id),
    total_bytes INTEGER CHECK (total_bytes >= 0),
    books_bytes INTEGER CHECK (books_bytes >= 0),
    journal_photos_bytes INTEGER CHECK (journal_photos_bytes >= 0),
    avatars_bytes INTEGER CHECK (avatars_bytes >= 0),
    updated_at TEXT NOT NULL
);
