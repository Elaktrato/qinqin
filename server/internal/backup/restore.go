package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/avatar"
	"qinqin/internal/library"
	"qinqin/internal/permissions"
	"qinqin/internal/randx"
	"qinqin/internal/storage"
	"qinqin/internal/writehold"
)

// Errors a restore reports before it has changed anything.
var (
	ErrUnresolved = errors.New("backup: the archive refers to entries this server does not have; acknowledge dropping them")
	ErrBlocked    = errors.New("backup: the archive cannot be restored on this server")
	ErrUserGone   = errors.New("backup: the account is gone or disabled")
)

// RestoreDeps are the services a restore needs.
type RestoreDeps struct {
	DB      *sql.DB
	DataDir string
	Users   *auth.Users
	Now     func() time.Time // nil: time.Now
}

// Options of one restore.
type Options struct {
	DropUnresolved bool
	// BeforeCommit, when set, runs inside the transaction after the last
	// insert (tests inject a failure here).
	BeforeCommit func(tx *sql.Tx) error
}

// Result is what a finished restore did.
type Result struct {
	Restored           Counts `json:"restored"`
	DroppedRows        int    `json:"droppedRows"`
	ReidentifiedEvents int    `json:"reidentifiedEvents"`
	RevokedSessions    int64  `json:"revokedSessions"`
	SafetyExport       bool   `json:"safetyExport"`
	// Skipped names what the archive held but the user's #319 permissions
	// do not allow them to set (#330 review authz-1), each kept at the
	// current value or left out: interfaceLanguage, ownThemes, themeChoice,
	// books.
	Skipped []string `json:"skipped"`
}

// What a restore leaves to the user's permissions (#330 review authz-1).
const (
	SkippedInterfaceLanguage = "interfaceLanguage"
	SkippedOwnThemes         = "ownThemes"
	SkippedThemeChoice       = "themeChoice"
	SkippedBooks             = "books"
)

// perms are the #319 decisions a restore applies, as the routes do:
// changeLanguage (the account's and each workspace's interface language),
// changeTheme (the own themes and the appearance row's theme choice) and
// uploadTexts (the library's books).
type perms struct{ language, theme, texts bool }

func permsOf(ctx context.Context, db *sql.DB, userID int64) (perms, error) {
	var p perms
	for _, k := range []struct {
		key permissions.Key
		to  *bool
	}{{permissions.ChangeLanguage, &p.language}, {permissions.ChangeTheme, &p.theme}, {permissions.UploadTexts, &p.texts}} {
		d, err := permissions.AllowedUser(ctx, db, userID, k.key)
		if err != nil {
			return p, fmt.Errorf("backup: permissions: %w", err)
		}
		*k.to = d.Allowed
	}
	return p, nil
}

func (r *Result) skip(what string) {
	if !slices.Contains(r.Skipped, what) {
		r.Skipped = append(r.Skipped, what)
	}
}

func (d RestoreDeps) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

// Restore replaces ALL of the user's data with the archive's, in one
// transaction. Order: plan (nothing written), safety export, book files into
// a staging directory, then under the users lock one transaction (guarded
// first statement, every statement on tx), and only after the commit the
// staged files move into place and the old ones go. Account identity is never
// touched; the user's other sessions are revoked (keepSessionID stays).
func Restore(ctx context.Context, d RestoreDeps, userID, keepSessionID int64, a *Archive, opts Options) (Result, Report, error) {
	res := Result{Skipped: []string{}}
	rep, maps, err := Plan(ctx, d.DB, a, userID)
	if err != nil {
		return res, rep, err
	}
	var pm perms
	if len(rep.Blocking) > 0 {
		return res, rep, ErrBlocked
	}
	if (rep.Unresolved.EntryCount > 0 || rep.Unresolved.Sentences > 0) && !opts.DropUnresolved {
		return res, rep, ErrUnresolved
	}
	uid := strconv.FormatInt(userID, 10)
	userBooks := filepath.Join(d.DataDir, "books", uid)
	stage := filepath.Join(userBooks, ".restore-"+randx.Hex(8))
	cleanStage := func() { os.RemoveAll(stage) }

	var oldBooks []int64
	var committed bool
	// Everything that touches files or rows of the user runs under the lock a
	// deletion holds, taken BEFORE the transaction opens.
	err = d.Users.WithUserLock(func() error {
		var one int
		if err := d.DB.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ? AND disabled_at IS NULL`, userID).Scan(&one); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserGone
			}
			return err
		}
		var err error
		if pm, err = permsOf(ctx, d.DB, userID); err != nil {
			return err
		}
		// The books go through the books quota exactly as an import would
		// (#330 review uploads-2); the restore replaces every book, so what
		// the user holds there now is not counted.
		if len(a.bookFiles) > 0 && pm.texts {
			var adding int64
			for id := range a.bookFiles {
				adding += a.sizes[BookName(id)]
			}
			if err := storage.CheckQuota(ctx, d.DB, d.DataDir, userID, storage.CatBooks, adding, true); err != nil {
				return err
			}
		}
		if _, err := WriteSafetyExport(ctx, d, userID); err != nil {
			return err
		}
		res.SafetyExport = true
		if len(a.bookFiles) > 0 && pm.texts {
			if err := os.MkdirAll(stage, 0o700); err != nil {
				return fmt.Errorf("backup: stage books: %w", err)
			}
			for id := range a.bookFiles {
				if err := copyBook(a, id, filepath.Join(stage, strconv.FormatInt(id, 10)+".json")); err != nil {
					return err
				}
			}
		}
		// The picture's files are written before the transaction (named by
		// their content, so the current ones stay); Prune keeps whatever the
		// row names once the transaction has ended, either way.
		pics := avatar.Store{DB: d.DB, Dir: avatar.Dir(d.DataDir)}
		var picHash string
		if a.Avatar != nil {
			if picHash, err = pics.WriteFiles(userID, *a.Avatar); err != nil {
				return err
			}
		}
		defer func() {
			if err := pics.Prune(context.WithoutCancel(ctx), userID); err != nil {
				log.Printf("restore of user %d: prune profile pictures: %v", userID, err)
			}
		}()
		// A large restore writes for longer than a pull's cursor margin, every
		// row stamped from its start: while it runs, pulls keep their cursors
		// before that start (#806).
		defer writehold.Begin(d.DB, userID, d.now())()
		tx, err := d.DB.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("backup: begin restore: %w", err)
		}
		defer tx.Rollback()
		ob, err := applyRestore(ctx, tx, d, userID, keepSessionID, a, maps, opts, pm, &res)
		if err != nil {
			return err
		}
		oldBooks = ob
		// The registry cleared user_avatars (RestoreReplace); the archive's
		// picture, if any, takes its place.
		if picHash != "" {
			if err := avatar.SetTx(ctx, tx, userID, picHash, d.now().UTC().Format(time.RFC3339)); err != nil {
				return fmt.Errorf("backup: profile picture: %w", err)
			}
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("backup: commit restore: %w", err)
		}
		committed = true
		// Files follow the commit; a failure here is logged, the database is right.
		for oldID, newID := range maps.Books {
			if !a.bookFiles[oldID] {
				continue
			}
			if err := os.MkdirAll(userBooks, 0o755); err == nil {
				err = os.Rename(filepath.Join(stage, strconv.FormatInt(oldID, 10)+".json"), filepath.Join(userBooks, strconv.FormatInt(newID, 10)+".json"))
				if err != nil {
					log.Printf("restore of user %d: move book %d: %v", userID, newID, err)
				}
			}
		}
		// The replaced books' content and derived files (a read-next tally):
		// no later delete names those ids again.
		if err := (library.Store{Dir: filepath.Join(d.DataDir, "books")}).RemoveContent(userID, oldBooks); err != nil {
			log.Printf("restore of user %d: remove old books: %v", userID, err)
		}
		if err := os.RemoveAll(filepath.Join(d.DataDir, "journal", uid)); err != nil {
			log.Printf("restore of user %d: remove journal photos: %v", userID, err)
		}
		return nil
	})
	cleanStage()
	if err != nil && !committed {
		return res, rep, err
	}
	return res, rep, err
}

func copyBook(a *Archive, id int64, dst string) error {
	rc, err := a.OpenBook(id)
	if err != nil {
		return err
	}
	defer rc.Close()
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("backup: stage book %d: %w", id, err)
	}
	if _, err := io.Copy(f, rc); err != nil {
		f.Close()
		return zipErr(err)
	}
	return f.Close()
}

// applyRestore runs the restore's transaction step by step (restore_apply.go, restore_events.go); it returns the
// ids of the books it replaced, whose files go after the commit.
func applyRestore(ctx context.Context, tx *sql.Tx, d RestoreDeps, userID, keepSession int64, a *Archive, m *Maps, opts Options, pm perms, res *Result) ([]int64, error) {
	now := d.now().UTC().Format(time.RFC3339)
	// 1. guarded first write: a deleted or disabled account aborts.
	r, err := tx.ExecContext(ctx, `UPDATE users SET updated_at = ? WHERE id = ? AND disabled_at IS NULL`, now, userID)
	if err != nil {
		return nil, fmt.Errorf("backup: guard: %w", err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return nil, ErrUserGone
	}
	st := &restoreTx{ctx: ctx, tx: tx, userID: userID, now: now, a: a, m: m, pm: pm, res: res}
	// 2. what goes: collect book ids, then run the registry's own deletion
	// statements for every table that is replaced or dropped.
	oldBooks, keptAppearance, err := st.clear()
	if err != nil {
		return nil, err
	}
	// 3. account state: feature switches (an id this build does not know is
	// skipped) and the time zone history
	if err := st.account(); err != nil {
		return nil, err
	}
	// 4. workspaces (new ids)
	if err := st.workspaces(); err != nil {
		return nil, err
	}
	// 5. own sentences (new ids), overlays
	sourceBooks, err := st.sentences()
	if err != nil {
		return nil, err
	}
	// 6. library. Every restored library row is a new row of this server:
	// updated_at = the restore time (a delta pull from an earlier cursor ships
	// it, like a restored keyed row); createdAt is the archive's.
	if err := st.library(sourceBooks); err != nil {
		return nil, err
	}
	// 7. rows: decide every card id and note winner first (one pass over the OLD ids), then insert
	if err := st.rows(keptAppearance); err != nil {
		return nil, err
	}
	// 8. events, in chunks inside this one transaction: ids are kept; an id owned
	// by another user gets a new ULID of the same millisecond; ts is normalised
	// to UTC whole seconds like a normal push.
	if err := st.events(); err != nil {
		return nil, err
	}
	// 9. other devices must reload instead of pushing stale rows into the restored state
	rv, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND id <> ?`, userID, keepSession)
	if err != nil {
		return nil, fmt.Errorf("backup: revoke sessions: %w", err)
	}
	res.RevokedSessions, _ = rv.RowsAffected()
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "data_restored", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"count": res.Restored.Events, "revoked": res.RevokedSessions}}); err != nil {
		return nil, err
	}
	if opts.BeforeCommit != nil {
		if err := opts.BeforeCommit(tx); err != nil {
			return nil, err
		}
	}
	return oldBooks, nil
}
