package offsite

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/backup"
	"qinqin/internal/db"
	"qinqin/internal/dbtest"
	"qinqin/internal/netguard"
	"qinqin/internal/secretbox"
)

const testPass = "a long enough passphrase"

type world struct {
	t       *testing.T
	db      *sql.DB
	data    string
	store   *Store
	runner  *Runner
	now     time.Time
	logs    []string
	notices []string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	sqlDB, p := dbtest.OpenPath(t)
	w := &world{t: t, db: sqlDB, data: filepath.Dir(p), now: time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC)}
	ctx := context.Background()
	if _, err := auth.CreateUser(ctx, sqlDB, "alice", "a password of alice", true); err != nil {
		t.Fatal(err)
	}
	for rel, c := range map[string]string{"books/1/1.json": `{"title":"x"}`, "packs/p/manifest.json": "{}", "audio/aa/clip.mp3": "AUDIO", "journal/1/photo": "PHOTO"} {
		os.MkdirAll(filepath.Join(w.data, filepath.Dir(rel)), 0o700)
		os.WriteFile(filepath.Join(w.data, rel), []byte(c), 0o600)
	}
	sec := secretbox.NewSealer(bytes.Repeat([]byte{7}, 32))
	w.store = &Store{DB: sqlDB, Current: sec, Policy: netguard.GuardPolicy{AllowPrivate: true}, Now: func() time.Time { return w.now }}
	w.runner = &Runner{DB: sqlDB, DataDir: w.data, Store: w.store, Now: func() time.Time { return w.now },
		Meta: func(ctx context.Context) backup.Meta {
			return backup.Meta{AppVersion: "test", SchemaVersion: backup.SchemaVersion(ctx, sqlDB)}
		},
		Logf:   func(f string, a ...any) { w.logs = append(w.logs, f) },
		Notify: func(_ context.Context, code string) { w.notices = append(w.notices, code) }}
	return w
}

func (w *world) key() Key {
	k, err := NewKey(testPass)
	if err != nil {
		w.t.Fatal(err)
	}
	if err := w.store.SetKey(context.Background(), k, 1); err != nil {
		w.t.Fatal(err)
	}
	return k
}

func ptr(s string) *string { return &s }

func (w *world) s3(f *fakeS3, srv *httptest.Server) {
	w.t.Helper()
	w.runner.Net = testNet(srv)
	in := Input{Settings: Settings{Enabled: true, Target: TargetS3, S3: S3Settings{Endpoint: srv.URL, Region: f.region, Bucket: f.bucket, Prefix: "qq",
		PathStyle: true, AccessKey: f.access}, Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 2}, SecretValue: ptr(f.secret)}
	if _, err := w.store.Save(context.Background(), in, 1); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) backup(trigger string) (RunRecord, error) {
	w.t.Helper()
	job, err := w.runner.Begin(context.Background(), KindBackup, trigger, 1)
	if err != nil {
		return RunRecord{}, err
	}
	berr := job.Backup(context.Background())
	r, _ := w.store.Last(context.Background(), KindBackup, "")
	return *r, berr
}

func (w *world) restoreTest(pass string) (RunRecord, error) {
	w.t.Helper()
	job, err := w.runner.Begin(context.Background(), KindRestoreTest, TriggerManual, 1)
	if err != nil {
		return RunRecord{}, err
	}
	terr := job.RestoreTest(context.Background(), pass)
	r, _ := w.store.Last(context.Background(), KindRestoreTest, "")
	return *r, terr
}

// restoreOffline is the documented restore: decrypt with the key file and
// the passphrase, then unpack into an empty data directory.
func restoreOffline(t *testing.T, keyFile, enc []byte, pass, dest string) {
	t.Helper()
	var plain bytes.Buffer
	if err := DecryptBackup(bytes.NewReader(keyFile), pass, bytes.NewReader(enc), &plain); err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	zr, err := gzip.NewReader(&plain)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dest, filepath.FromSlash(h.Name))
		os.MkdirAll(filepath.Dir(p), 0o700)
		b, _ := io.ReadAll(tr)
		os.WriteFile(p, b, 0o600)
	}
}

func TestS3BackupRestoresEndToEnd(t *testing.T) {
	w := newWorld(t)
	k := w.key()
	f, srv := newFakeS3(t)
	w.s3(f, srv)
	run, err := w.backup(TriggerManual)
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	name := "qinqin-backup-20261201T020000Z-" + k.ID + ".tar.gz.age"
	if run.Status != StatusOK || run.Object != name || run.Bytes == 0 || run.Target != TargetS3 {
		t.Fatalf("run = %+v", run)
	}
	if got := f.keys(); !slices.Equal(got, []string{"qq/" + name, "qq/" + KeyName(k.ID)}) {
		t.Fatalf("objects = %v", got)
	}
	enc := f.objects["qq/"+name]
	for _, plain := range [][]byte{[]byte("SQLite format 3"), []byte("BACKUP-INFO"), []byte(`{"title":"x"}`)} {
		if bytes.Contains(enc, plain) {
			t.Fatalf("the uploaded backup holds %q in clear", plain)
		}
	}
	// Nothing temporary is left behind.
	if left, _ := filepath.Glob(filepath.Join(w.data, "tmp", "backup-*")); len(left) != 0 {
		t.Fatalf("left in tmp: %v", left)
	}

	// The restore test, from what is on the target alone.
	rt, err := w.restoreTest(testPass)
	if err != nil || rt.Status != StatusOK || rt.Object != name {
		t.Fatalf("restore test = %+v, %v", rt, err)
	}
	if rt, err := w.restoreTest("not the passphrase"); CodeOf(err) != CodeWrongPassphrase || rt.Error != CodeWrongPassphrase {
		t.Fatalf("wrong passphrase = %+v, %v", rt, err)
	}

	// The full offline restore into an empty data directory opens with the
	// same users and files.
	dest := t.TempDir()
	restoreOffline(t, f.objects["qq/"+KeyName(k.ID)], enc, testPass, dest)
	restored, err := db.OpenReadOnly(filepath.Join(dest, "qinqin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var user string
	if err := restored.QueryRow(`SELECT username FROM users WHERE id = 1`).Scan(&user); err != nil || user != "alice" {
		t.Fatalf("restored user = %q, %v", user, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "books/1/1.json")); string(b) != `{"title":"x"}` {
		t.Fatalf("restored book = %q", b)
	}
	if _, err := os.Stat(filepath.Join(dest, "journal")); !os.IsNotExist(err) {
		t.Fatal("journal photos are not part of a server backup")
	}
	// The live data is untouched by the restore test.
	if b, _ := os.ReadFile(filepath.Join(w.data, "books/1/1.json")); string(b) != `{"title":"x"}` {
		t.Fatal("live data changed")
	}
}

func TestRetentionKeepsTheNewestAndForeignFiles(t *testing.T) {
	w := newWorld(t)
	k := w.key()
	f, srv := newFakeS3(t)
	w.s3(f, srv) // keep 2
	f.objects["qq/notes.txt"] = []byte("mine")
	for i := 0; i < 4; i++ {
		if _, err := w.backup(TriggerManual); err != nil {
			t.Fatal(err)
		}
		w.now = w.now.Add(24 * time.Hour)
	}
	want := []string{"qq/notes.txt", "qq/qinqin-backup-20261203T020000Z-" + k.ID + ".tar.gz.age", "qq/qinqin-backup-20261204T020000Z-" + k.ID + ".tar.gz.age", "qq/" + KeyName(k.ID)}
	if got := f.keys(); !slices.Equal(got, want) {
		t.Fatalf("objects = %v\nwant %v", got, want)
	}
	// A new passphrase makes a new key: its file joins the old one, which a
	// kept backup still needs.
	k2 := w.key()
	if _, err := w.backup(TriggerManual); err != nil {
		t.Fatal(err)
	}
	got := f.keys()
	if !slices.Contains(got, "qq/"+KeyName(k.ID)) || !slices.Contains(got, "qq/"+KeyName(k2.ID)) || len(got) != 5 {
		t.Fatalf("objects after a new key = %v", got)
	}
}

func TestWebDAVAndLocalBackupsRestore(t *testing.T) {
	t.Run("webdav", func(t *testing.T) {
		w := newWorld(t)
		w.key()
		_, srv := newWebDAV(t, "me", "dav password")
		w.runner.Net = testNet(srv)
		in := Input{Settings: Settings{Enabled: true, Target: TargetWebDAV, WebDAV: WebDAVSettings{URL: srv.URL + "/qinqin", Username: "me"},
			Frequency: "weekly", Weekday: 1, Time: "03:00", TimeZone: "Europe/Berlin", Keep: 7}, SecretValue: ptr("dav password")}
		if _, err := w.store.Save(context.Background(), in, 1); err != nil {
			t.Fatal(err)
		}
		if _, err := w.backup(TriggerManual); err != nil {
			t.Fatal(err)
		}
		if rt, err := w.restoreTest(testPass); err != nil || rt.Status != StatusOK {
			t.Fatalf("restore test = %+v, %v", rt, err)
		}
	})
	t.Run("local", func(t *testing.T) {
		w := newWorld(t)
		k := w.key()
		dir := t.TempDir()
		w.store.LocalDir = dir
		if _, err := w.store.Save(context.Background(), Input{Settings: Settings{Enabled: true, Target: TargetLocal, Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 7}}, 1); err != nil {
			t.Fatal(err)
		}
		run, err := w.backup(TriggerManual)
		if err != nil {
			t.Fatal(err)
		}
		enc, _ := os.ReadFile(filepath.Join(dir, run.Object))
		keyFile, _ := os.ReadFile(filepath.Join(dir, KeyName(k.ID)))
		dest := t.TempDir()
		restoreOffline(t, keyFile, enc, testPass, dest)
		if _, err := os.Stat(filepath.Join(dest, "qinqin.db")); err != nil {
			t.Fatal(err)
		}
		if rt, err := w.restoreTest(testPass); err != nil || rt.Status != StatusOK {
			t.Fatalf("restore test = %+v, %v", rt, err)
		}
	})
}

func TestRestoreTestFindsDamage(t *testing.T) {
	w := newWorld(t)
	k := w.key()
	f, srv := newFakeS3(t)
	w.s3(f, srv)
	run, err := w.backup(TriggerManual)
	if err != nil {
		t.Fatal(err)
	}
	obj := "qq/" + run.Object
	good := append([]byte(nil), f.objects[obj]...)
	f.objects[obj][len(good)/2] ^= 1
	if rt, err := w.restoreTest(testPass); CodeOf(err) != CodeCorrupt || rt.Error != CodeCorrupt {
		t.Fatalf("a flipped byte = %+v, %v", rt, err)
	}
	f.objects[obj] = good[:len(good)-100]
	if _, err := w.restoreTest(testPass); CodeOf(err) != CodeCorrupt {
		t.Fatalf("a cut backup = %v", err)
	}
	f.objects[obj] = good
	delete(f.objects, "qq/"+KeyName(k.ID))
	if _, err := w.restoreTest(testPass); CodeOf(err) != CodeKeyMissing {
		t.Fatalf("no key file = %v", err)
	}
	for k := range f.objects {
		delete(f.objects, k)
	}
	if _, err := w.restoreTest(testPass); CodeOf(err) != CodeNoBackup {
		t.Fatalf("nothing on the target = %v", err)
	}
}

func TestVerifyArchiveRefusesAnArchiveThatDoesNotMatchItsInfo(t *testing.T) {
	mk := func(entries map[string]string, info string) []byte {
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		tw := tar.NewWriter(zw)
		names := make([]string, 0, len(entries))
		for n := range entries {
			names = append(names, n)
		}
		slices.Sort(names)
		for _, n := range names {
			tw.WriteHeader(&tar.Header{Name: n, Mode: 0o600, Size: int64(len(entries[n])), Typeflag: tar.TypeReg})
			io.WriteString(tw, entries[n])
		}
		tw.WriteHeader(&tar.Header{Name: "BACKUP-INFO.json", Mode: 0o600, Size: int64(len(info)), Typeflag: tar.TypeReg})
		io.WriteString(tw, info)
		tw.Close()
		zw.Close()
		return buf.Bytes()
	}
	sumA := sum([]byte("a"))
	ok := `{"format":"qinqin-server-backup","formatVersion":1,"files":[{"name":"books/a","bytes":1,"sha256":"` + sumA + `"}]}`
	if _, err := VerifyArchive(context.Background(), bytes.NewReader(mk(map[string]string{"books/a": "a"}, ok)), t.TempDir(), 1<<20); err != nil {
		t.Fatalf("a good archive: %v", err)
	}
	// A database larger than the free space is refused before it is written.
	sumDB := sum([]byte("SQLITE"))
	withDB := `{"format":"qinqin-server-backup","formatVersion":1,"files":[{"name":"qinqin.db","bytes":6,"sha256":"` + sumDB + `"}]}`
	tmp := t.TempDir()
	if _, err := VerifyArchive(context.Background(), bytes.NewReader(mk(map[string]string{"qinqin.db": "SQLITE"}, withDB)), tmp, 5); CodeOf(err) != CodeInsufficient {
		t.Fatalf("a database over the limit: %v", err)
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Fatalf("written although too large: %v", left)
	}
	for name, c := range map[string]struct {
		entries map[string]string
		info    string
	}{
		"changed file":   {map[string]string{"books/a": "b"}, ok},
		"extra file":     {map[string]string{"books/a": "a", "books/b": "b"}, ok},
		"missing file":   {map[string]string{}, ok},
		"path traversal": {map[string]string{"../a": "a"}, strings.Replace(ok, "books/a", "../a", 1)},
		"not a backup":   {map[string]string{"books/a": "a"}, strings.Replace(ok, "qinqin-server-backup", "qinqin-backup", 1)},
	} {
		if _, err := VerifyArchive(context.Background(), bytes.NewReader(mk(c.entries, c.info)), t.TempDir(), 1<<20); CodeOf(err) != CodeCorrupt {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestFailuresAreRecordedWithACodeOnly(t *testing.T) {
	w := newWorld(t)
	w.key()
	f, srv := newFakeS3(t)
	w.s3(f, srv)
	f.failPut = 403
	run, err := w.backup(TriggerSchedule)
	if CodeOf(err) != CodeDenied || run.Status != StatusFailed || run.Error != CodeDenied || run.Object != "" {
		t.Fatalf("run = %+v, %v", run, err)
	}
	if !slices.Equal(w.notices, []string{CodeDenied}) {
		t.Fatalf("notices = %v", w.notices)
	}
	f.failPut = 0
	// A manual failure is not mailed.
	f.failList = 500
	if _, err := w.backup(TriggerManual); CodeOf(err) != CodeTarget {
		t.Fatalf("list failure: %v", err)
	}
	if len(w.notices) != 1 {
		t.Fatalf("a manual run was mailed: %v", w.notices)
	}
	for _, l := range w.logs {
		if strings.Contains(l, f.secret) || strings.Contains(l, testPass) {
			t.Fatalf("log line holds a secret: %s", l)
		}
	}
}

func TestOneJobAtATime(t *testing.T) {
	w := newWorld(t)
	w.key()
	w.store.LocalDir = t.TempDir()
	w.store.Save(context.Background(), Input{Settings: Settings{Target: TargetLocal, Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 7}}, 1)
	job, err := w.runner.Begin(context.Background(), KindBackup, TriggerManual, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.runner.Begin(context.Background(), KindRestoreTest, TriggerManual, 1); !errors.Is(err, ErrRunning) {
		t.Fatalf("second job: %v", err)
	}
	job.Backup(context.Background())
	// The server backup download holds the slot: a backup waits.
	w.runner.Exclusive = func() (func(), bool) { return nil, false }
	if _, err := w.runner.Begin(context.Background(), KindBackup, TriggerManual, 1); !errors.Is(err, ErrRunning) {
		t.Fatalf("backup beside a download: %v", err)
	}
	// A restore test does not need it.
	if job, err := w.runner.Begin(context.Background(), KindRestoreTest, TriggerManual, 1); err != nil {
		t.Fatalf("restore test beside a download: %v", err)
	} else {
		job.Abandon()
	}
	// A run interrupted by a stop is marked at the next start.
	w.runner.Exclusive = nil
	job, _ = w.runner.Begin(context.Background(), KindBackup, TriggerManual, 1)
	if n, err := w.store.MarkInterrupted(context.Background()); err != nil || n != 1 {
		t.Fatalf("MarkInterrupted = %d, %v", n, err)
	}
	if r, _ := w.store.Last(context.Background(), KindBackup, ""); r.Status != StatusFailed || r.Error != CodeInterrupted {
		t.Fatalf("interrupted run = %+v", r)
	}
	_ = job
}

func TestTickRunsWhenDueOnceAndCatchesUpOnce(t *testing.T) {
	w := newWorld(t)
	w.key()
	w.store.LocalDir = t.TempDir()
	// Saved at 02:00 UTC, daily at 03:00.
	if _, err := w.store.Save(context.Background(), Input{Settings: Settings{Enabled: true, Target: TargetLocal, Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 7}}, 1); err != nil {
		t.Fatal(err)
	}
	count := func() int {
		var n int
		w.db.QueryRow(`SELECT COUNT(*) FROM offsite_backup_runs WHERE trigger = 'schedule'`).Scan(&n)
		return n
	}
	next, _ := w.runner.NextRun(context.Background())
	if next == nil || !next.Equal(time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("next = %v", next)
	}
	w.now = time.Date(2026, 12, 1, 2, 59, 0, 0, time.UTC)
	w.runner.Tick(context.Background())
	if count() != 0 {
		t.Fatal("ran before its time")
	}
	w.now = time.Date(2026, 12, 1, 3, 0, 30, 0, time.UTC)
	w.runner.Tick(context.Background())
	w.runner.Tick(context.Background())
	if count() != 1 {
		t.Fatalf("runs = %d, want 1", count())
	}
	// Down for three days: one catch-up run, then back on schedule.
	w.now = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	w.runner.Tick(context.Background())
	w.runner.Tick(context.Background())
	if count() != 2 {
		t.Fatalf("runs after the outage = %d, want 2", count())
	}
	next, _ = w.runner.NextRun(context.Background())
	if !next.Equal(time.Date(2026, 12, 5, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("next after the catch-up = %v", next)
	}
	// Off: nothing runs.
	w.store.Save(context.Background(), Input{Settings: Settings{Enabled: false, Target: TargetLocal, Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 7}}, 1)
	w.now = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	w.runner.Tick(context.Background())
	if count() != 2 {
		t.Fatal("ran while off")
	}
	// A scheduled run that cannot start (the directory went away) is a
	// failed run the admins hear of, once per scheduled time.
	w.store.Save(context.Background(), Input{Settings: Settings{Enabled: true, Target: TargetLocal, Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 7}}, 1)
	w.store.LocalDir = ""
	w.now = time.Date(2026, 12, 10, 3, 1, 0, 0, time.UTC)
	w.runner.Tick(context.Background())
	w.runner.Tick(context.Background())
	if r, _ := w.store.Last(context.Background(), KindBackup, ""); r.Error != CodeLocalDir || count() != 3 || len(w.notices) != 1 {
		t.Fatalf("last = %+v, runs %d, notices %v", r, count(), w.notices)
	}
}

// TestManualRunPrunesNothingWhilePausedByRestore (#579): a restored copy may
// share the target with the old server, so until its settings are saved a
// manual backup adds its own and deletes none.
func TestManualRunPrunesNothingWhilePausedByRestore(t *testing.T) {
	w := newWorld(t)
	w.key()
	f, srv := newFakeS3(t)
	w.s3(f, srv) // keep 2
	for i := 0; i < 2; i++ {
		if _, err := w.backup(TriggerManual); err != nil {
			t.Fatal(err)
		}
		w.now = w.now.Add(24 * time.Hour)
	}
	if _, err := w.store.DB.Exec(`UPDATE offsite_backup_settings SET paused_by_restore = 1`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.backup(TriggerManual); err != nil {
		t.Fatal(err)
	}
	if got := f.keys(); len(got) != 4 { // three backups and the key file
		t.Fatalf("objects = %v, want nothing pruned", got)
	}
}
