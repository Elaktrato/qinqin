package storage

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"qinqin/internal/auth"
)

// StrayAge is how old a file in a live user's folder must be before it can
// be an orphan: a create writes its file before its row, and is never caught
// in between (#317).
const StrayAge = time.Hour

// OrphanFiles is one group of files no row points to (#317): a folder of a
// user who no longer exists (#309), or a live user's book (its content and
// derived files) or journal photo without its row. It names no file: a
// category, the owner's id, sizes.
type OrphanFiles struct {
	Category   string `json:"category"`
	UserID     int64  `json:"userId"`
	UserExists bool   `json:"userExists"`
	Bytes      int64  `json:"bytes"`
	Files      int64  `json:"files"`
	paths      []string
	dir        bool
}

// dirCategory maps auth.UserDirs to the categories.
var dirCategory = map[string]string{"books": CatBooks, "journal": CatJournalPhotos, "avatars": CatAvatars,
	"backups/pre-restore": CatBackups, "ai-speech": CatAIAudio}

// FindOrphanFiles lists the orphaned files of dataDir, by category and owner.
// It removes nothing.
func FindOrphanFiles(ctx context.Context, db *sql.DB, dataDir string, now time.Time) ([]OrphanFiles, error) {
	dirs, err := auth.OrphanUserDirs(ctx, db, dataDir)
	if err != nil {
		return nil, err
	}
	var out []OrphanFiles
	for _, rel := range dirs {
		parent, name := filepath.Split(rel)
		uid, _ := strconv.ParseInt(name, 10, 64)
		o := OrphanFiles{Category: dirCategory[strings.TrimSuffix(parent, "/")], UserID: uid, dir: true,
			paths: []string{filepath.Join(dataDir, filepath.FromSlash(rel))}}
		u := UserFiles(dataDir, uid) // the folder's files, measured the same way
		o.Bytes, o.Files = u[o.Category].Bytes, u[o.Category].Files
		out = append(out, o)
	}
	strays, err := strayFiles(ctx, db, dataDir, now)
	if err != nil {
		return nil, err
	}
	return append(out, strays...), nil
}

// strayFiles lists the books and photos of live users without their row.
func strayFiles(ctx context.Context, db *sql.DB, dataDir string, now time.Time) ([]OrphanFiles, error) {
	kinds := []struct {
		cat, dir string
		id       func(name string) (string, bool)
		query    string
	}{
		{CatBooks, "books", func(name string) (string, bool) {
			id, _, _ := strings.Cut(name, ".")
			n, err := strconv.ParseInt(id, 10, 64)
			return id, err == nil && n > 0 && strings.HasSuffix(name, ".json")
		}, `SELECT 1 FROM library_books WHERE id = ? AND user_id = ?`},
		{CatJournalPhotos, "journal", func(name string) (string, bool) {
			id, ok := strings.CutSuffix(name, ".jpg")
			return id, ok && id != ""
		}, `SELECT 1 FROM journal_photos WHERE id = ? AND user_id = ?`},
	}
	var out []OrphanFiles
	for _, k := range kinds {
		users, err := os.ReadDir(filepath.Join(dataDir, k.dir))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, ud := range users {
			uid, ok := owner(ud.Name())
			if !ok || !ud.IsDir() {
				continue
			}
			var one int
			if err := db.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, uid).Scan(&one); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					continue // the whole folder is an orphan, listed above
				}
				return nil, err
			}
			files, err := os.ReadDir(filepath.Join(dataDir, k.dir, ud.Name()))
			if err != nil {
				return nil, err
			}
			sum := OrphanFiles{Category: k.cat, UserID: uid, UserExists: true}
			for _, f := range files {
				if !f.Type().IsRegular() || strings.HasPrefix(f.Name(), ".") {
					continue
				}
				id, ok := k.id(f.Name())
				if !ok {
					continue
				}
				info, err := f.Info()
				if err != nil || now.Sub(info.ModTime()) < StrayAge {
					continue
				}
				err = db.QueryRowContext(ctx, k.query, id, uid).Scan(&one)
				if err == nil {
					continue
				}
				if !errors.Is(err, sql.ErrNoRows) {
					return nil, err
				}
				sum.Bytes += info.Size()
				sum.Files++
				sum.paths = append(sum.paths, filepath.Join(dataDir, k.dir, ud.Name(), f.Name()))
			}
			if sum.Files > 0 { // one row per user and category: the stray files together
				out = append(out, sum)
			}
		}
	}
	slices.SortFunc(out, func(a, b OrphanFiles) int {
		return cmp.Or(cmp.Compare(a.Category, b.Category), cmp.Compare(a.UserID, b.UserID))
	})
	return out, nil
}

// RemoveOrphanFiles lists the orphans again and removes exactly those,
// answering how many files and bytes went.
func RemoveOrphanFiles(ctx context.Context, db *sql.DB, dataDir string, now time.Time) (files, bytes int64, err error) {
	orphans, err := FindOrphanFiles(ctx, db, dataDir, now)
	if err != nil {
		return 0, 0, err
	}
	var errs []error
	for _, o := range orphans {
		failed := false
		for _, p := range o.paths {
			var rerr error
			if o.dir {
				rerr = os.RemoveAll(p)
			} else {
				rerr = os.Remove(p)
			}
			if rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
				errs = append(errs, rerr)
				failed = true
			}
		}
		if !failed {
			files += o.Files
			bytes += o.Bytes
		}
	}
	return files, bytes, errors.Join(errs...)
}
