package doctor

import (
	"context"
	"database/sql"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/offsite"
	"qinqin/internal/storage"
)

// The disk thresholds: below either warning threshold a warning, below
// either problem threshold a problem.
const (
	diskWarnShare    = 0.10
	diskWarnBytes    = 2 << 30
	diskProblemShare = 0.02
	diskProblemBytes = 500 << 20
	backupMaxAge     = 7 * 24 * time.Hour
)

func checkStorage(ctx context.Context, env Env, r *Report) {
	check(r, CheckDisk, "", nil, func(c *collector) error {
		diskOf := env.DiskOf
		if diskOf == nil {
			diskOf = storage.DiskOf
		}
		d := diskOf(env.DataDir)
		if d == nil || d.TotalBytes <= 0 {
			c.add("ok", OK, nil, nil, "The free space of the data volume cannot be read here.")
			return nil
		}
		params := map[string]any{"freeBytes": d.FreeBytes, "totalBytes": d.TotalBytes}
		share := float64(d.FreeBytes) / float64(d.TotalBytes)
		switch {
		case share < diskProblemShare || d.FreeBytes < diskProblemBytes:
			c.add("critical", Problem, params, &Fix{Settings: "storage"},
				"Only %s of %s is free on the data volume: writes, backups and package builds will fail.", bytesText(d.FreeBytes), bytesText(d.TotalBytes))
		case share < diskWarnShare || d.FreeBytes < diskWarnBytes:
			c.add("low", Warning, params, &Fix{Settings: "storage"},
				"%s of %s is free on the data volume.", bytesText(d.FreeBytes), bytesText(d.TotalBytes))
		default:
			c.add("ok", OK, params, nil, "%s of %s is free on the data volume.", bytesText(d.FreeBytes), bytesText(d.TotalBytes))
		}
		return nil
	})

	check(r, CheckUserDirsOrphans, "No folder belongs to a user who no longer exists.", nil, func(c *collector) error {
		dirs, err := auth.OrphanUserDirs(ctx, env.DB, env.DataDir)
		if err != nil {
			return err
		}
		if len(dirs) > 0 {
			c.add("orphans", Warning, map[string]any{"count": len(dirs)}, &Fix{Command: "qinqin doctor --remove-orphans"},
				"%d folder(s) belong to users who no longer exist. The server removes them at its next start, or run qinqin doctor --remove-orphans.", len(dirs))
		}
		// Books and journal photos of live users that no row points to (#317).
		orphans, err := storage.FindOrphanFiles(ctx, env.DB, env.DataDir, env.now())
		if err != nil {
			return err
		}
		var strays int64
		for _, o := range orphans {
			if o.UserExists {
				strays += o.Files
			}
		}
		if strays > 0 {
			c.add("strays", Warning, map[string]any{"count": strays}, &Fix{Command: "qinqin doctor --remove-orphans", Settings: "storage"},
				"%d file(s) of books or journal photos belong to no entry any more. Remove them in Settings → Storage, or run qinqin doctor --remove-orphans.", strays)
		}
		return nil
	})

	check(r, CheckBackup, "", nil, func(c *collector) error {
		// The newer of the last server backup made in Settings and the last
		// successful off-site backup (#233).
		var at sql.NullString
		if err := env.DB.QueryRowContext(ctx, `SELECT MAX(at) FROM auth_audit WHERE action = 'server_backup_created'`).Scan(&at); err != nil {
			return err
		}
		var t time.Time
		if at.Valid {
			var err error
			if t, err = time.Parse(time.RFC3339, at.String); err != nil {
				return err
			}
		}
		off, err := offsite.LastSuccess(ctx, env.DB)
		if err != nil {
			return err
		}
		if off.After(t) {
			t = off
		}
		if t.IsZero() {
			c.add("none", Warning, nil, &Fix{Settings: "backup"},
				"No server backup made in Settings or off-site backup is recorded (in the last 180 days). Backups written by qinqin backup are not recorded; if you run it on a schedule, you can ignore this.")
			return nil
		}
		days := int(env.now().Sub(t) / (24 * time.Hour))
		if env.now().Sub(t) > backupMaxAge {
			c.add("old", Warning, map[string]any{"days": days}, &Fix{Settings: "backup"},
				"The last server backup (made in Settings or off-site) is %d days old.", days)
			return nil
		}
		c.add("ok", OK, map[string]any{"days": days}, nil, "The last server backup (made in Settings or off-site) is %d day(s) old.", days)
		return nil
	})
}
