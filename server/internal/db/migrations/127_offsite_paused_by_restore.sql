-- Off-site backups paused by a restore (#579). A server backup's copy of the
-- database has scheduled off-site backups turned off (enabled = 0) and this
-- flag set (whenever off-site settings exist: manual runs prune too), so a server restored from it does not write to
-- (and prune) the same target as the server it was copied from. Server admin
-- → Backups says so until an admin saves the off-site settings again, which
-- clears it.
ALTER TABLE offsite_backup_settings ADD COLUMN paused_by_restore INTEGER NOT NULL DEFAULT 0 CHECK (paused_by_restore IN (0, 1));
