-- Scheduled off-site backups (#233, docs/contracts/offsite-backup/).
--
-- offsite_backup_settings: the one configuration row. The S3 secret access
-- key or the WebDAV password is sealed with QINQIN_SECRET (secret_ct,
-- secret_nonce, secret_fp; AAD qinqin/offsite/v1|<target>|secret) and never
-- returned. The backup key is an age identity whose private half is
-- encrypted with the admin's passphrase (key_wrapped); the passphrase is
-- never stored. The local target's directory is QINQIN_BACKUP_LOCAL_DIR, not
-- a column. Instance settings: in the server backup, never in a personal
-- export; updated_by is set to NULL when that account is deleted.
CREATE TABLE offsite_backup_settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    enabled INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
    target TEXT NOT NULL CHECK (target IN ('s3', 'webdav', 'local')),
    s3_endpoint TEXT NOT NULL DEFAULT '',
    s3_region TEXT NOT NULL DEFAULT '',
    s3_bucket TEXT NOT NULL DEFAULT '',
    s3_prefix TEXT NOT NULL DEFAULT '',
    s3_path_style INTEGER NOT NULL DEFAULT 1 CHECK (s3_path_style IN (0, 1)),
    s3_access_key TEXT NOT NULL DEFAULT '',
    webdav_url TEXT NOT NULL DEFAULT '',
    webdav_username TEXT NOT NULL DEFAULT '',
    secret_ct BLOB,
    secret_nonce BLOB,
    secret_fp TEXT,
    frequency TEXT NOT NULL DEFAULT 'daily' CHECK (frequency IN ('daily', 'weekly')),
    weekday INTEGER NOT NULL DEFAULT 0 CHECK (weekday BETWEEN 0 AND 6),
    at_time TEXT NOT NULL DEFAULT '03:00',
    time_zone TEXT NOT NULL DEFAULT 'UTC',
    keep INTEGER NOT NULL DEFAULT 7 CHECK (keep BETWEEN 1 AND 90),
    key_id TEXT,
    key_recipient TEXT,
    key_wrapped BLOB,
    key_created_at TEXT,
    updated_at TEXT NOT NULL,
    updated_by INTEGER REFERENCES users(id)
);

-- offsite_backup_runs: the last 50 runs (backups and restore tests). error
-- is a code (never a URL, host or credential); object the backup's name on
-- the target. created_by is who started it by hand (NULL for a scheduled run,
-- and once that account is deleted).
CREATE TABLE offsite_backup_runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    kind TEXT NOT NULL CHECK (kind IN ('backup', 'restore_test')),
    trigger TEXT NOT NULL CHECK (trigger IN ('schedule', 'manual')),
    target TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('running', 'ok', 'failed')),
    error TEXT NOT NULL DEFAULT '',
    object TEXT NOT NULL DEFAULT '',
    bytes INTEGER NOT NULL DEFAULT 0,
    started_at TEXT NOT NULL,
    finished_at TEXT,
    created_by INTEGER REFERENCES users(id)
);
CREATE INDEX idx_offsite_backup_runs_kind ON offsite_backup_runs (kind, trigger, started_at);
