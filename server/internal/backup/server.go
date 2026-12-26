package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"qinqin/internal/randx"

	_ "modernc.org/sqlite" // the snapshot is opened once more to pause the off-site schedule (#579)
)

// ServerFormat names the whole-server archive.
const (
	ServerFormat        = "qinqin-server-backup"
	ServerFormatVersion = 1
	spaceMargin         = 64 << 20
)

// ErrInsufficientStorage means the data volume cannot hold the snapshot.
var ErrInsufficientStorage = errors.New("backup: not enough free space for a snapshot of the database")

// Include chooses what a server backup carries.
type Include struct{ DB, Books, Packs, Audio bool }

// AllIncluded carries everything a server backup can.
var AllIncluded = Include{DB: true, Books: true, Packs: true, Audio: true}

// ParseInclude reads the include list of a request; an empty list means all.
func ParseInclude(names []string) (Include, error) {
	if len(names) == 0 {
		return AllIncluded, nil
	}
	var inc Include
	for _, n := range names {
		switch n {
		case "db":
			inc.DB = true
		case "books":
			inc.Books = true
		case "packs":
			inc.Packs = true
		case "audio":
			inc.Audio = true
		default:
			return Include{}, fmt.Errorf("unknown part %q", n)
		}
	}
	return inc, nil
}

// Names lists the parts in a fixed order.
func (i Include) Names() []string {
	var out []string
	for _, p := range []struct {
		on   bool
		name string
	}{{i.DB, "db"}, {i.Books, "books"}, {i.Packs, "packs"}, {i.Audio, "audio"}} {
		if p.on {
			out = append(out, p.name)
		}
	}
	return out
}

// freeBytes and afterSnapshot are seams for tests.
var (
	freeBytes = func(dir string) (uint64, error) {
		var st syscall.Statfs_t
		err := syscall.Statfs(dir, &st)
		return st.Bavail * uint64(st.Bsize), err
	}
	afterSnapshot = func() {}
)

// DBPath is the database file of a data directory.
func DBPath(dataDir string) string { return filepath.Join(dataDir, "qinqin.db") }

// CheckSpace says whether the volume of dataDir can take a VACUUM INTO of the
// database: free space >= database + WAL + 64 MiB + extra (the size of the
// output archive when it is written to the same volume).
func CheckSpace(dataDir string, extra int64) error {
	need := int64(spaceMargin) + extra
	for _, p := range []string{DBPath(dataDir), DBPath(dataDir) + "-wal"} {
		if st, err := os.Stat(p); err == nil {
			need += st.Size()
		}
	}
	free, err := freeBytes(dataDir)
	if err != nil {
		return fmt.Errorf("backup: free space: %w", err)
	}
	if free < uint64(need) {
		return ErrInsufficientStorage
	}
	return nil
}

// ServerInfo is BACKUP-INFO.json, the last entry of a server backup.
type ServerInfo struct {
	Format        string      `json:"format"`
	FormatVersion int         `json:"formatVersion"`
	AppVersion    string      `json:"appVersion"`
	SchemaVersion string      `json:"schemaVersion"`
	CreatedAt     string      `json:"createdAt"`
	Include       []string    `json:"include"`
	Files         []FileEntry `json:"files"`
}

// SnapshotDB writes a consistent copy of the database with VACUUM INTO to a
// new file under <data>/tmp and returns its path. The caller removes it. The
// copy is made for a server backup and is changed for a restore: scheduled
// off-site backups are off in it and runs still running are left out
// (pauseOffsite, #579), so it is not an exact copy for any other use.
func SnapshotDB(ctx context.Context, db *sql.DB, dataDir string) (string, error) {
	dir := filepath.Join(dataDir, "tmp")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("backup: tmp dir: %w", err)
	}
	path := filepath.Join(dir, "backup-"+time.Now().UTC().Format("20060102-150405")+"-"+randx.Hex(8)+".db")
	// The name is generated here from fixed characters, never from input.
	if _, err := db.ExecContext(ctx, `VACUUM INTO `+quoteSQL(path)); err != nil {
		os.Remove(path)
		return "", fmt.Errorf("backup: snapshot: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		os.Remove(path)
		return "", fmt.Errorf("backup: snapshot: %w", err)
	}
	if err := pauseOffsite(ctx, path); err != nil {
		os.Remove(path)
		return "", fmt.Errorf("backup: snapshot: %w", err)
	}
	return path, nil
}

// pauseOffsite changes the snapshot (never the live database) so that a
// server restored from it does not take over the off-site schedule of the
// server it was copied from (#579): both would write to the same target and
// prune each other's backups. Scheduled off-site backups are turned off and
// the settings, when there are any, are marked paused_by_restore, also when
// only manual runs were used (Server admin → Backups says so, and a manual
// run prunes nothing, until an admin saves the settings again), and the runs that were still
// running when the snapshot was taken (the off-site run that makes this very
// backup among them) are left out: their outcome is the old server's, and the
// restored one would otherwise count them as interrupted by its last stop.
// The SQL stays here, not in internal/offsite, which imports this package.
func pauseOffsite(ctx context.Context, path string) error {
	abs, err := filepath.Abs(path) // a relative path would read as the URI's authority
	if err != nil {
		return err
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	snap, err := sql.Open("sqlite", u.String()+"?mode=rw&_pragma=busy_timeout(5000)&_pragma=journal_mode(DELETE)")
	if err != nil {
		return err
	}
	defer snap.Close()
	snap.SetMaxOpenConns(1)
	tx, err := snap.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// qinqin backup never migrates (db.OpenReadOnly): an older database may
	// lack the off-site tables (before 071) or the flag (before 127).
	has := func(table, column string) (bool, error) {
		var n int
		err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, column).Scan(&n)
		return n > 0, err
	}
	switch flag, err := has("offsite_backup_settings", "paused_by_restore"); {
	case err != nil:
		return err
	case flag:
		_, err = tx.ExecContext(ctx, `UPDATE offsite_backup_settings SET enabled = 0, paused_by_restore = 1`)
		if err != nil {
			return err
		}
	default:
		if on, err := has("offsite_backup_settings", "enabled"); err != nil {
			return err
		} else if on {
			if _, err := tx.ExecContext(ctx, `UPDATE offsite_backup_settings SET enabled = 0`); err != nil {
				return err
			}
		}
	}
	if runs, err := has("offsite_backup_runs", "status"); err != nil {
		return err
	} else if runs {
		if _, err := tx.ExecContext(ctx, `DELETE FROM offsite_backup_runs WHERE status = 'running'`); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return snap.Close()
}

func quoteSQL(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// SpeechPacksDir is the speech packs' folder under <data>/packs
// (packs.SpeechStore): the Kokoro and Piper models, voices and dictionary
// of the natural voice. A server backup leaves it out, as it leaves out the clip
// cache <data>/speech-cache/ (never a part): both are fetched or made again,
// and a restored server marks such a pack "Files missing: reinstall"
// (docs/contracts/speech/README.md).
const SpeechPacksDir = "speech"

// WriteServer streams a tar.gz of the chosen parts: qinqin.db (a VACUUM INTO
// snapshot taken first; WAL writers continue) with avatars/ (the profile
// pictures its rows name), books/, packs/ (but packs/speech/), audio/ and BACKUP-INFO.json last. Never journal/, cache/, tmp/, backups/, ai-speech/ or speech-cache/. Files that
// vanish between the walk and the read are skipped; symbolic links and other
// non-regular files are never followed.
func WriteServer(ctx context.Context, db *sql.DB, dataDir string, inc Include, w io.Writer, meta Meta) error {
	var snap, pictures string
	if inc.DB {
		lock := meta.Lock
		if lock == nil {
			lock = func(fn func() error) error { return fn() }
		}
		// The snapshot and a hard-linked copy of avatars/ are taken together
		// under the pictures' lock: a picture replaced afterwards cannot take
		// away the files the snapshot's rows name.
		err := lock(func() error {
			var err error
			if snap, err = SnapshotDB(ctx, db, dataDir); err != nil {
				return err
			}
			pictures, err = stagePictures(dataDir)
			return err
		})
		if snap != "" {
			defer os.Remove(snap)
		}
		if pictures != "" {
			defer os.RemoveAll(filepath.Dir(pictures))
		}
		if err != nil {
			return err
		}
		afterSnapshot()
	}
	gz, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	var files []FileEntry
	add := func(name, path string) error {
		f, err := os.Open(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() {
			return nil
		}
		hdr := &tar.Header{Name: name, Mode: 0o600, Size: st.Size(), ModTime: st.ModTime(), Typeflag: tar.TypeReg}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(tw, h), io.LimitReader(f, st.Size()))
		if err != nil {
			return err
		}
		if n != st.Size() {
			return fmt.Errorf("backup: %s changed while it was read", name)
		}
		files = append(files, FileEntry{Name: name, Bytes: n, SHA256: hex.EncodeToString(h.Sum(nil))})
		return ctx.Err()
	}
	if inc.DB {
		if err := add("qinqin.db", snap); err != nil {
			return err
		}
	}
	for _, part := range []struct {
		on   bool
		dir  string
		skip string
	}{{inc.Books, "books", ".restore-"}, {inc.Packs, "packs", ".stage-"}, {inc.Audio, "audio", ""}, {inc.DB, "avatars", ".tmp-"}} {
		if !part.on {
			continue
		}
		root, base := filepath.Join(dataDir, part.dir), dataDir
		if part.dir == "avatars" {
			if pictures == "" {
				continue
			}
			root, base = pictures, filepath.Dir(pictures)
		}
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					return nil
				}
				return err
			}
			if d.IsDir() {
				if part.skip != "" && strings.HasPrefix(d.Name(), part.skip) {
					return filepath.SkipDir
				}
				if part.dir == "packs" && p == filepath.Join(root, SpeechPacksDir) {
					return filepath.SkipDir // speech packs are fetched again, never backed up
				}
				return nil
			}
			if part.dir == "avatars" && strings.HasPrefix(d.Name(), part.skip) {
				return nil // a picture being written
			}
			if !d.Type().IsRegular() {
				return nil // a symlink or special file: never followed
			}
			rel, err := filepath.Rel(base, p)
			if err != nil || strings.HasPrefix(rel, "..") {
				return nil
			}
			return add(filepath.ToSlash(rel), p)
		})
		if err != nil {
			return err
		}
	}
	slices.SortFunc(files, func(a, b FileEntry) int { return strings.Compare(a.Name, b.Name) })
	info := ServerInfo{Format: ServerFormat, FormatVersion: ServerFormatVersion, AppVersion: meta.AppVersion, SchemaVersion: meta.SchemaVersion,
		CreatedAt: meta.Now.UTC().Format(time.RFC3339), Include: inc.Names(), Files: files}
	body, err := json.MarshalIndent(info, "", " ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	if err := tw.WriteHeader(&tar.Header{Name: "BACKUP-INFO.json", Mode: 0o600, Size: int64(len(body)), ModTime: meta.Now, Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	if _, err := tw.Write(body); err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

// SetFreeBytesForTest swaps the free-space probe (tests of other packages)
// and returns a func that restores it.
func SetFreeBytesForTest(f func(string) (uint64, error)) (restore func()) {
	old := freeBytes
	freeBytes = f
	return func() { freeBytes = old }
}

// EstimateServerBytes is an upper bound of the archive: the uncompressed size
// of the database, its WAL and the chosen directories.
func EstimateServerBytes(dataDir string, inc Include) int64 {
	var total int64
	speechPacks := filepath.Join(dataDir, "packs", SpeechPacksDir)
	add := func(p string) {
		// The walk skips what it cannot read (the callback never fails), so it has no error to give.
		_ = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err == nil && d.IsDir() && path == speechPacks {
				return filepath.SkipDir // not in the archive (WriteServer)
			}
			if err == nil && d.Type().IsRegular() {
				if info, ierr := d.Info(); ierr == nil {
					total += info.Size()
				}
			}
			return nil
		})
	}
	if inc.DB {
		add(DBPath(dataDir))
		add(DBPath(dataDir) + "-wal")
	}
	for _, p := range []struct {
		on  bool
		dir string
	}{{inc.Books, "books"}, {inc.Packs, "packs"}, {inc.Audio, "audio"}, {inc.DB, "avatars"}} {
		if p.on {
			add(filepath.Join(dataDir, p.dir))
		}
	}
	return total
}

// SameVolume reports whether two paths live on one filesystem (the output of
// a backup written beside the data takes the same free space).
func SameVolume(a, b string) bool {
	var sa, sb syscall.Stat_t
	if syscall.Stat(a, &sa) != nil || syscall.Stat(b, &sb) != nil {
		return true // unknown: assume the worst
	}
	return sa.Dev == sb.Dev
}

// stagePictures links (or, across volumes, copies) every file of
// <data>/avatars into <data>/tmp/backup-<rand>/avatars and returns that
// avatars folder ("" when there are no pictures). The caller removes its
// parent.
func stagePictures(dataDir string) (string, error) {
	src := filepath.Join(dataDir, "avatars")
	if _, err := os.Stat(src); errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	stage := filepath.Join(dataDir, "tmp", "backup-"+randx.Hex(8), "avatars")
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		dst := filepath.Join(stage, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(dst, 0o700)
		case !d.Type().IsRegular() || strings.HasPrefix(d.Name(), ".tmp-"):
			return nil // a link or a picture being written
		}
		if os.Link(p, dst) == nil {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o600)
	})
	if err != nil {
		os.RemoveAll(filepath.Dir(stage))
		return "", fmt.Errorf("backup: stage pictures: %w", err)
	}
	return stage, nil
}
