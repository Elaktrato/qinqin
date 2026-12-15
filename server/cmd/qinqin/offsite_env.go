package main

import (
	"context"
	"database/sql"

	"qinqin/internal/config"
	"qinqin/internal/mail"
	"qinqin/internal/netguard"
	"qinqin/internal/offsite"
)

// newOffsiteRunner builds the off-site backup runner (#233): the settings
// live in the database, QINQIN_SECRET seals the S3 or WebDAV credential,
// cfg.AllowPrivate (QINQIN_BACKUP_ALLOW_PRIVATE) lets it reach loopback and
// private networks (a NAS, a LAN MinIO) and cfg.LocalDir
// (QINQIN_BACKUP_LOCAL_DIR) names the local target
// (an absolute directory outside the data directory). At start it re-seals
// a credential sealed with QINQIN_SECRET_PREVIOUS and marks runs a stop
// interrupted. It never fails and logs state words and counts only.
func newOffsiteRunner(ctx context.Context, sqlDB *sql.DB, data string, sec config.Secrets, mailSvc *mail.Service, cfg config.Backup, logf func(string, ...any)) *offsite.Runner {
	policy := netguard.GuardPolicy{AllowPrivate: cfg.AllowPrivate}
	if policy.AllowPrivate {
		logf("off-site backups: targets may be on private addresses")
	}
	store := &offsite.Store{DB: sqlDB, Current: sec.Current, Previous: sec.Previous, Policy: policy}
	if dir := cfg.LocalDir; dir != "" {
		if real, err := offsite.CheckLocalDir(dir, data); err != nil {
			logf("off-site backups: QINQIN_BACKUP_LOCAL_DIR is not used: it must be an absolute, existing directory outside the data directory")
		} else {
			store.LocalDir = real
		}
	}
	if n, err := store.Rotate(ctx); err != nil {
		logf("rotating the off-site backup credential to the new QINQIN_SECRET failed: %v", err)
	} else if n > 0 {
		logf("rotated the off-site backup credential to the new QINQIN_SECRET")
	}
	if paused, err := store.PausedByRestore(ctx); err == nil && paused {
		logf("off-site backups: this server was restored from a server backup, so scheduled off-site backups are off; turn them on again in Server admin → Backups once the server it was copied from no longer writes to the same target")
	}
	if n, err := store.MarkInterrupted(ctx); err != nil {
		logf("off-site backups: %v", err)
	} else if n > 0 {
		logf("off-site backups: %d run(s) were interrupted by the last stop", n)
	}
	return &offsite.Runner{DB: sqlDB, DataDir: data, Store: store, Notify: offsite.MailNotifier(sqlDB, mailSvc, logf), Logf: logf}
}
