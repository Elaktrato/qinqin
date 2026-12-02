package doctor

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/datapkg"
	"qinqin/internal/search"
	"qinqin/internal/storage"
)

// AuditRepair is the audit action of a repair (detail: scope = the repair,
// count = what it did) and AuditRemoveOrphans the one of --remove-orphans.
const (
	AuditRepair        = "health_repair"
	AuditRemoveOrphans = "health_orphans_removed"
)

// Repairer applies the safe repairs to a writable database. None deletes
// user data: a checkpoint moves the write-ahead log into the database, a
// package rebuild removes damaged package files (derived, never backed up)
// and builds every stale package, a reindex rebuilds the derived search
// index from the content.
type Repairer struct {
	DB      *sql.DB
	DataDir string
	// Deep verifies every package file to find the damaged ones (the CLI);
	// otherwise only a wrong size counts as damage.
	Deep bool
	// Reconcile builds what is stale; nil runs Registry.Reconcile here (the
	// CLI). The server hands its builder's kick, so builds never overlap.
	Reconcile func(context.Context) error
	// ActorID is the administrator (0: ActorName names a system actor, "cli").
	ActorID   int64
	ActorName string
	Logf      func(string, ...any)
}

// Outcome is what a repair did: Count is the checkpointed WAL frames, the
// packages found stale or damaged, or the search pieces queued.
type Outcome struct {
	Repair string `json:"repair"`
	Count  int    `json:"count"`
}

func (rp Repairer) logf(format string, args ...any) {
	if rp.Logf != nil {
		rp.Logf(format, args...)
	}
}

// Run applies one repair, logs it and audits it.
func (rp Repairer) Run(ctx context.Context, repair string) (Outcome, error) {
	if !slices.Contains(Repairs, repair) {
		return Outcome{}, fmt.Errorf("doctor: unknown repair %q", repair)
	}
	out := Outcome{Repair: repair}
	var err error
	switch repair {
	case RepairCheckpoint:
		var busy, frames, done int
		err = rp.DB.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &frames, &done)
		out.Count = done
		if err == nil && busy != 0 {
			err = fmt.Errorf("doctor: checkpoint: the database is busy; try again")
		}
	case RepairRebuildPackages:
		reg := datapkg.Registry{DB: rp.DB, Dir: filepath.Join(rp.DataDir, "packages"), AudioDir: filepath.Join(rp.DataDir, "audio")}
		var troubles []datapkg.Trouble
		troubles, err = reg.Check(ctx, rp.Deep)
		for _, t := range troubles {
			if err != nil {
				break
			}
			if t.Reason == datapkg.ReasonDamaged || t.Reason == datapkg.ReasonFile {
				err = reg.Discard(ctx, t.ID)
			}
		}
		out.Count = len(troubles)
		if err == nil {
			if rp.Reconcile != nil {
				err = rp.Reconcile(ctx)
			} else {
				err = reg.Reconcile(ctx)
			}
		}
	case RepairReindexSearch:
		ix := search.Indexer{DB: rp.DB, BooksDir: filepath.Join(rp.DataDir, "books")}
		err = ix.Rebuild(ctx)
		if err == nil {
			err = rp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM search_docs`).Scan(&out.Count)
		}
	}
	if err != nil {
		rp.logf("doctor: repair %s failed: %v", repair, err)
		return out, err
	}
	rp.logf("doctor: repair %s done (%d)", repair, out.Count)
	if aerr := auth.Audit(ctx, rp.DB, auth.AuditEvent{Action: AuditRepair, ActorID: rp.ActorID, ActorName: rp.ActorName,
		Detail: map[string]any{"scope": repair, "count": out.Count}}); aerr != nil {
		return out, fmt.Errorf("doctor: audit: %w", aerr)
	}
	return out, nil
}

// RemoveOrphans removes the folders of users who no longer exist
// (auth.SweepOrphanUserDirs) — files, so only on an explicit flag — and
// logs and audits the count.
func (rp Repairer) RemoveOrphans(ctx context.Context) (int, error) {
	n, err := auth.SweepOrphanUserDirs(ctx, rp.DB, rp.DataDir)
	rp.logf("doctor: removed %d folder(s) of users who no longer exist", n)
	// Then the books and photos of live users that no row points to (#317).
	if err == nil {
		files, _, serr := storage.RemoveOrphanFiles(ctx, rp.DB, rp.DataDir, time.Now())
		rp.logf("doctor: removed %d file(s) no entry points to", files)
		n += int(files)
		err = serr
	}
	if aerr := auth.Audit(ctx, rp.DB, auth.AuditEvent{Action: AuditRemoveOrphans, ActorID: rp.ActorID, ActorName: rp.ActorName,
		Detail: map[string]any{"count": n}}); aerr != nil && err == nil {
		err = fmt.Errorf("doctor: audit: %w", aerr)
	}
	return n, err
}
