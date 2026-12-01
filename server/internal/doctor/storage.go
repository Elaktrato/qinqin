package doctor

import (
	"context"
	"database/sql"
	"time"

	"qinqin/internal/auth"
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

// diskOf reads the data volume (tests replace it).
var diskOf = storage.DiskOf

func checkStorage(ctx context.Context, env Env, r *Report) {
	check(r, CheckDisk, "", nil, func(c *collector) error {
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
		return nil
	})

	check(r, CheckBackup, "", nil, func(c *collector) error {
		var at sql.NullString
		if err := env.DB.QueryRowContext(ctx, `SELECT MAX(at) FROM auth_audit WHERE action = 'server_backup_created'`).Scan(&at); err != nil {
			return err
		}
		if !at.Valid {
			c.add("none", Warning, nil, &Fix{Settings: "backup"},
				"No server backup made in Settings is recorded (in the last 180 days). Backups written by qinqin backup are not recorded; if you run it on a schedule, you can ignore this.")
			return nil
		}
		t, err := time.Parse(time.RFC3339, at.String)
		if err != nil {
			return err
		}
		days := int(env.now().Sub(t) / (24 * time.Hour))
		if env.now().Sub(t) > backupMaxAge {
			c.add("old", Warning, map[string]any{"days": days}, &Fix{Settings: "backup"},
				"The last server backup made in Settings is %d days old.", days)
			return nil
		}
		c.add("ok", OK, map[string]any{"days": days}, nil, "The last server backup made in Settings is %d day(s) old.", days)
		return nil
	})
}
