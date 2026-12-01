-- Updates applied from Settings, Admin, Updates (#153, #155,
-- docs/contracts/updates/). One row per attempt: who asked, through which
-- deployment provider, from which version to which, the backup the gate
-- accepted (or that it was skipped), and how it ended. The provider's URL and
-- token are never stored (they live in the environment); the nonce only pairs
-- the host agent's status file with its request. The newest 50 rows are kept.
--
-- state: requested (the provider is being called), sent (it accepted),
-- rejected (it refused or could not be reached; error names the kind),
-- completed (a newer version answered after the restart; result_version),
-- older (an older version answered), timed_out (no new version within 10
-- minutes). A deleted administrator's rows stay with actor_id NULL.
CREATE TABLE update_attempts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    requested_at TEXT NOT NULL,
    actor_id INTEGER,
    provider TEXT NOT NULL CHECK (provider IN ('portainer', 'watchtower', 'agent')),
    from_version TEXT NOT NULL CHECK (length(from_version) <= 64),
    target_version TEXT NOT NULL CHECK (length(target_version) <= 64),
    image TEXT NOT NULL DEFAULT '' CHECK (length(image) <= 300),
    backup_at TEXT,
    backup_skipped INTEGER NOT NULL DEFAULT 0 CHECK (backup_skipped IN (0, 1)),
    state TEXT NOT NULL CHECK (state IN ('requested', 'sent', 'rejected', 'completed', 'older', 'timed_out')),
    error TEXT NOT NULL DEFAULT '' CHECK (length(error) <= 32),
    nonce TEXT NOT NULL DEFAULT '' CHECK (length(nonce) <= 64),
    finished_at TEXT,
    result_version TEXT NOT NULL DEFAULT '' CHECK (length(result_version) <= 64)
);
CREATE INDEX idx_update_attempts_state ON update_attempts (state);

-- The release check contacts GitHub only once an administrator switched it
-- on. Until now it was on by default; it stays on only where an
-- administrator turned it on themselves (an audit record says so).
UPDATE update_settings SET enabled = 0
WHERE NOT EXISTS (
    SELECT 1 FROM auth_audit
    WHERE action = 'settings_changed'
      AND json_extract(detail, '$.field') = 'update_check'
      AND json_extract(detail, '$.to') = 1
);
