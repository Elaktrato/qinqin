package offsite

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"qinqin/internal/backup"
	"qinqin/internal/db"
	"qinqin/internal/metrics"
)

// Runner makes off-site backups and restore tests, one job at a time.
type Runner struct {
	DB      *sql.DB
	DataDir string
	Store   *Store
	Net     Net // certificate pool and resolver (tests); the policy is the Store's
	// Meta is the backup's metadata (app version, schema version, the
	// pictures' lock); Now is set by the runner.
	Meta func(ctx context.Context) backup.Meta
	// Exclusive takes the server's one-server-backup-at-a-time slot, which
	// the download shares; nil: no other backup to wait for.
	Exclusive func() (release func(), ok bool)
	// Notify hears about a failed scheduled backup (the mail to the
	// administrators); nil: nobody.
	Notify func(ctx context.Context, code string)
	Logf   func(string, ...any)
	Now    func() time.Time

	mu      sync.Mutex
	running bool
	// Done, when set, receives each finished job's run id (tests).
	Done chan int64
}

// ErrRunning means a backup or a restore test is running already.
var ErrRunning = errors.New("offsite: a backup or a restore test is running")

func (r *Runner) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

func (r *Runner) logf(format string, a ...any) {
	if r.Logf != nil {
		r.Logf(format, a...)
		return
	}
	log.Printf(format, a...)
}

// Job is a started run: Begin recorded it, Backup or RestoreTest does it.
type Job struct {
	r       *Runner
	ID      int64
	kind    string
	trigger string
	ready   *Ready
	release func()
	once    sync.Once
	started time.Time
}

// Running reports whether a job is running.
func (r *Runner) Running() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

// Begin starts a job of kind: ErrRunning when one runs (or, for a backup,
// a server backup download does), a coded error when the configuration is
// not ready. A scheduled backup that cannot start is recorded as a failed
// run (the admins hear of it); a manual one is answered to its caller.
func (r *Runner) Begin(ctx context.Context, kind, trigger string, by int64) (*Job, error) {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return nil, ErrRunning
	}
	r.running = true
	r.mu.Unlock()
	unlock := func() {
		r.mu.Lock()
		r.running = false
		r.mu.Unlock()
	}
	// A panic before the job is handed out frees the runner again (and the
	// server backup slot, once taken), then goes on to the caller's
	// recovery (#596).
	release := func() {}
	defer func() {
		if p := recover(); p != nil {
			release()
			unlock()
			panic(p)
		}
	}()
	ready, err := r.Store.Prepare(ctx, r.Net)
	if err != nil {
		unlock()
		if trigger == TriggerSchedule {
			target := ""
			if s, lerr := r.Store.Load(ctx); lerr == nil {
				target = s.Target
			}
			if id, serr := r.Store.startRun(ctx, kind, trigger, target, 0); serr == nil {
				_ = r.Store.finishRun(id, StatusFailed, CodeOf(err), "", 0) // the log line below says it either way
			}
			r.logf("off-site backup: not started: %s", CodeOf(err))
			if r.Notify != nil && kind == KindBackup {
				r.Notify(ctx, CodeOf(err))
			}
		}
		return nil, err
	}
	if kind == KindBackup && r.Exclusive != nil {
		rel, ok := r.Exclusive()
		if !ok {
			unlock()
			return nil, ErrRunning
		}
		release = rel
	}
	id, err := r.Store.startRun(ctx, kind, trigger, ready.Settings.Target, by)
	if err != nil {
		release()
		unlock()
		return nil, err
	}
	return &Job{r: r, ID: id, kind: kind, trigger: trigger, ready: ready, release: func() { release(); unlock() }, started: time.Now()}, nil
}

// Abandon ends a job that will not run (its goroutine was refused).
func (j *Job) Abandon() { j.finish(fail(CodeInterrupted, nil), "", 0) }

func (j *Job) finish(err error, object string, bytes int64) {
	j.once.Do(func() {
		status, code := StatusOK, ""
		if err != nil {
			status, code = StatusFailed, CodeOf(err)
		}
		if j.kind == KindBackup {
			metrics.BackupFinished("offsite", err == nil, time.Since(j.started))
		}
		if ferr := j.r.Store.finishRun(j.ID, status, code, object, bytes); ferr != nil {
			j.r.logf("off-site backup: %v", ferr)
		}
		j.release()
		what := "backup"
		if j.kind == KindRestoreTest {
			what = "restore test"
		}
		if err != nil {
			// The code goes to clients; the log also gets the error, which
			// names no URL, host or credential (targets cut them out).
			j.r.logf("off-site %s (%s) failed: %s: %v", what, j.trigger, code, err)
			if j.kind == KindBackup && j.trigger == TriggerSchedule && j.r.Notify != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				j.r.Notify(ctx, code)
				cancel()
			}
		} else {
			j.r.logf("off-site %s (%s) done: %d bytes", what, j.trigger, bytes)
		}
		if j.r.Done != nil {
			j.r.Done <- j.ID
		}
	})
}

// counter counts bytes written.
type counter struct{ n int64 }

func (c *counter) Write(p []byte) (int, error) { c.n += int64(len(p)); return len(p), nil }

// Backup makes the encrypted archive in <data>/tmp, uploads the key file
// when the target lacks it, uploads the archive and applies retention.
func (j *Job) Backup(ctx context.Context) (err error) {
	var object string
	var size int64
	defer func() {
		if p := recover(); p != nil {
			// Recorded as a failure, then passed on to the caller's recovery (#596).
			j.finish(fail(CodeBackup, fmt.Errorf("panic: %v", p)), object, size)
			panic(p)
		}
		if err != nil && ctx.Err() != nil {
			err = fail(CodeInterrupted, err)
		}
		j.finish(err, object, size)
	}()
	r, rd := j.r, j.ready
	if err := rd.Target.Prepare(ctx); err != nil {
		return err
	}
	if err := backup.CheckSpace(r.DataDir, backup.EstimateServerBytes(r.DataDir, backup.AllIncluded)); err != nil {
		if errors.Is(err, backup.ErrInsufficientStorage) {
			return fail(CodeInsufficient, err)
		}
		return fail(CodeBackup, err)
	}
	tmpDir := filepath.Join(r.DataDir, "tmp")
	if err := os.MkdirAll(tmpDir, 0o700); err != nil {
		return fail(CodeBackup, err)
	}
	// backup-* files older than an hour are swept at start (CleanBackupTemp).
	f, err := os.CreateTemp(tmpDir, "backup-offsite-*.age")
	if err != nil {
		return fail(CodeBackup, err)
	}
	defer func() {
		f.Close()
		os.Remove(f.Name())
	}()
	h, cw := sha256.New(), &counter{}
	enc, err := Encrypt(io.MultiWriter(f, h, cw), rd.Key.Recipient)
	if err != nil {
		return fail(CodeBackup, err)
	}
	now := r.now()
	meta := backup.Meta{}
	if r.Meta != nil {
		meta = r.Meta(ctx)
	}
	meta.Now = now
	if err := backup.WriteServer(ctx, r.DB, r.DataDir, backup.AllIncluded, enc, meta); err != nil {
		if errors.Is(err, backup.ErrInsufficientStorage) {
			return fail(CodeInsufficient, err)
		}
		return fail(CodeBackup, err)
	}
	if err := enc.Close(); err != nil {
		return fail(CodeBackup, err)
	}
	if err := f.Sync(); err != nil {
		return fail(CodeBackup, err)
	}
	size = cw.n
	if rd.Settings.Target == TargetS3 && size > MaxObject {
		return fail(CodeTooLarge, fmt.Errorf("offsite: %d bytes", size))
	}
	names, err := rd.Target.List(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(names, KeyName(rd.Key.ID)) {
		if err := rd.Target.Put(ctx, KeyName(rd.Key.ID), bytes.NewReader(rd.Key.Wrapped), int64(len(rd.Key.Wrapped)), hexSHA256(rd.Key.Wrapped)); err != nil {
			return err
		}
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return fail(CodeBackup, err)
	}
	name := BackupName(now, rd.Key.ID)
	if err := rd.Target.Put(ctx, name, f, size, hex.EncodeToString(h.Sum(nil))); err != nil {
		return err
	}
	object = name
	// A server restored from a backup may share the target with the server
	// it was copied from (#579): a manual run then prunes nothing until an
	// admin has saved the settings; nor when that cannot be read.
	if paused, err := r.Store.PausedByRestore(ctx); err != nil {
		r.logf("off-site backup: old backups kept: %v", err)
		return nil
	} else if paused {
		r.logf("off-site backup: old backups kept: this server was restored from a backup and its off-site settings were not saved since")
		return nil
	}
	for _, old := range PruneList(append(names, name), rd.Settings.Keep) {
		if err := rd.Target.Delete(ctx, old); err != nil {
			// The backup is stored: a failed removal is retried by the next run.
			r.logf("off-site backup: removing an old backup failed: %s", CodeOf(err))
		}
	}
	return nil
}

// RestoreTest downloads the newest backup and its key file from the
// target, opens the key with the passphrase, decrypts and unpacks the
// archive, checks every file against BACKUP-INFO.json and opens the
// database it holds (quick_check, schema version). Only the database is
// written to disk (<data>/tmp), and removed again. Live data is never
// touched.
func (j *Job) RestoreTest(ctx context.Context, passphrase string) (err error) {
	var object string
	var downloaded int64
	defer func() {
		if p := recover(); p != nil {
			// Recorded as a failure, then passed on to the caller's recovery (#596).
			j.finish(fail(CodeBackup, fmt.Errorf("panic: %v", p)), object, downloaded)
			panic(p)
		}
		if err != nil && ctx.Err() != nil {
			err = fail(CodeInterrupted, err)
		}
		j.finish(err, object, downloaded)
	}()
	r, rd := j.r, j.ready
	names, err := rd.Target.List(ctx)
	if err != nil {
		return err
	}
	newest := Newest(names)
	if newest == "" {
		return fail(CodeNoBackup, nil)
	}
	object = newest
	b, _ := ParseBackupName(newest)
	kr, err := rd.Target.Get(ctx, KeyName(b.KeyID))
	if err != nil {
		if CodeOf(err) == CodeNotFound {
			return fail(CodeKeyMissing, err)
		}
		return err
	}
	wrapped, err := io.ReadAll(io.LimitReader(kr, maxKeyFile))
	kr.Close()
	if err != nil {
		return netError("get", err)
	}
	id, err := OpenKey(wrapped, passphrase)
	if errors.Is(err, ErrWrongPassphrase) {
		return fail(CodeWrongPassphrase, nil)
	}
	if err != nil {
		return fail(CodeCorrupt, err)
	}
	body, err := rd.Target.Get(ctx, newest)
	if err != nil {
		return err
	}
	defer body.Close()
	cr := &countReader{r: body}
	defer func() { downloaded = cr.n }()
	plain, err := Decrypt(cr, id)
	if err != nil {
		return fail(CodeCorrupt, err)
	}
	// Only the database is written to disk; the archive is untrusted input,
	// so its database may take the free space less a margin, no more.
	free, err := freeBytes(r.DataDir)
	if err != nil {
		return fail(CodeBackup, err)
	}
	if free <= checkMargin {
		return fail(CodeInsufficient, errors.New("offsite: no free space for the restore test"))
	}
	dbPath, err := VerifyArchive(ctx, plain, filepath.Join(r.DataDir, "tmp"), int64(free-checkMargin))
	if dbPath != "" {
		defer os.Remove(dbPath)
	}
	if err != nil {
		return err
	}
	if dbPath != "" {
		if err := checkDatabase(ctx, dbPath); err != nil {
			return err
		}
	}
	return nil
}

// checkMargin is the free space a restore test leaves on the data volume.
const checkMargin = 64 << 20

// maxEntries bounds the entries of an archive a restore test reads.
const maxEntries = 5_000_000

// freeBytes is the free space of the data volume (a seam for tests).
var freeBytes = func(dir string) (uint64, error) {
	var st syscall.Statfs_t
	err := syscall.Statfs(dir, &st)
	return st.Bavail * uint64(st.Bsize), err
}

type countReader struct {
	r io.Reader
	n int64
}

func (c *countReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// maxInfo bounds BACKUP-INFO.json.
const maxInfo = 16 << 20

// VerifyArchive reads a decrypted server backup (tar.gz): every entry's
// SHA-256 and size must match BACKUP-INFO.json, which must name exactly the
// entries there are. qinqin.db is written to a new file in tmpDir and its
// path returned ("" when the archive has no database); the caller removes
// it. A database larger than maxDB bytes is insufficient_storage, any other
// failure corrupt: the archive is read as untrusted input.
func VerifyArchive(ctx context.Context, plain io.Reader, tmpDir string, maxDB int64) (dbPath string, err error) {
	gz, err := gzip.NewReader(plain)
	if err != nil {
		return "", fail(CodeCorrupt, err)
	}
	tr := tar.NewReader(gz)
	type seen struct {
		bytes int64
		sum   string
	}
	got := map[string]seen{}
	var info *backup.ServerInfo
	for {
		if err := ctx.Err(); err != nil {
			return dbPath, err
		}
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return dbPath, fail(CodeCorrupt, err)
		}
		name := hdr.Name
		if hdr.Typeflag != tar.TypeReg || name == "" || strings.HasPrefix(name, "/") || path.Clean(name) != name || strings.HasPrefix(name, "../") || name == ".." {
			return dbPath, fail(CodeCorrupt, fmt.Errorf("offsite: unexpected entry %q", name))
		}
		if len(got) >= maxEntries {
			return dbPath, fail(CodeCorrupt, errors.New("offsite: too many entries"))
		}
		if _, dup := got[name]; dup {
			return dbPath, fail(CodeCorrupt, fmt.Errorf("offsite: entry %q twice", name))
		}
		if name == "BACKUP-INFO.json" {
			raw, err := io.ReadAll(io.LimitReader(tr, maxInfo+1))
			if err != nil || len(raw) > maxInfo {
				return dbPath, fail(CodeCorrupt, errors.New("offsite: BACKUP-INFO.json unreadable"))
			}
			info = &backup.ServerInfo{}
			if err := json.Unmarshal(raw, info); err != nil {
				return dbPath, fail(CodeCorrupt, err)
			}
			got[name] = seen{}
			continue
		}
		h := sha256.New()
		var w io.Writer = h
		var f *os.File
		if name == "qinqin.db" {
			if hdr.Size > maxDB {
				return dbPath, fail(CodeInsufficient, fmt.Errorf("offsite: the database of %d bytes does not fit", hdr.Size))
			}
			if err := os.MkdirAll(tmpDir, 0o700); err != nil {
				return dbPath, fail(CodeBackup, err)
			}
			if f, err = os.CreateTemp(tmpDir, "backup-check-*.db"); err != nil {
				return dbPath, fail(CodeBackup, err)
			}
			dbPath = f.Name()
			w = io.MultiWriter(h, f)
		}
		n, err := io.Copy(w, tr)
		if f != nil {
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			return dbPath, fail(CodeCorrupt, err)
		}
		got[name] = seen{bytes: n, sum: hex.EncodeToString(h.Sum(nil))}
	}
	if info == nil || info.Format != backup.ServerFormat {
		return dbPath, fail(CodeCorrupt, errors.New("offsite: not a qinqin server backup"))
	}
	if len(info.Files)+1 != len(got) {
		return dbPath, fail(CodeCorrupt, fmt.Errorf("offsite: %d entries, %d listed", len(got)-1, len(info.Files)))
	}
	for _, fe := range info.Files {
		s, ok := got[fe.Name]
		if !ok || s.bytes != fe.Bytes || s.sum != fe.SHA256 {
			return dbPath, fail(CodeCorrupt, fmt.Errorf("offsite: %q does not match BACKUP-INFO.json", fe.Name))
		}
	}
	return dbPath, nil
}

// checkDatabase opens a restored database read-only: quick_check must say
// ok and the schema must have a version.
func checkDatabase(ctx context.Context, p string) error {
	sqlDB, err := db.OpenReadOnly(p)
	if err != nil {
		return fail(CodeCorrupt, err)
	}
	defer sqlDB.Close()
	var res string
	if err := sqlDB.QueryRowContext(ctx, `PRAGMA quick_check`).Scan(&res); err != nil || res != "ok" {
		return fail(CodeCorrupt, fmt.Errorf("offsite: quick_check: %q %v", res, err))
	}
	if backup.SchemaVersion(ctx, sqlDB) == "" {
		return fail(CodeCorrupt, errors.New("offsite: no schema version"))
	}
	return nil
}

// Ready reports, without starting anything, whether a job could start: a
// coded error names what the setup lacks.
func (r *Runner) Ready(ctx context.Context) error {
	_, err := r.Store.Prepare(ctx, r.Net)
	return err
}
