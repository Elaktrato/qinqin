package backup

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
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func untar(t *testing.T, data []byte) (map[string][]byte, []string) {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(zr)
	out := map[string][]byte{}
	var order []string
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(tr)
		out[h.Name] = b
		order = append(order, h.Name)
	}
	return out, order
}

func writeFileAt(t *testing.T, root string, rel string, content string) {
	p := filepath.Join(root, filepath.FromSlash(rel))
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(content), 0o644)
}

func TestWriteServerContentsAndExclusions(t *testing.T) {
	w := newWorld(t)
	// the world's DB lives elsewhere; give the data dir the layout of a server
	for rel, c := range map[string]string{
		"books/1/1.json": "[]", "books/1/.restore-abc/9.json": "STAGING", "packs/p/manifest.json": "{}", "packs/.stage-x/m.json": "STAGE",
		"audio/aa/clip.mp3": "AUDIO", "journal/1/photo": "PHOTO", "cache/sources/x": "CACHE", "tmp/restore/z.zip": "TMP",
		"backups/pre-restore/1/a.zip": "SAFETY", "qinqin.db-wal": "", "ai-speech/1/clip.mp3": "AI-VOICE-CACHE",
		// The natural voice: its packs and its clip cache are fetched or made again.
		"packs/speech/kokoro-zh/1/model_quantized.onnx": "SPEECH-MODEL", "packs/speech/kokoro-zh/1/manifest.json": "{}",
		"speech-cache/ab/" + strings.Repeat("ab", 32) + ".wav": "SPEECH-CLIP",
		"packs/speechless/manifest.json":                       "{}", // only packs/speech/ itself is left out
	} {
		writeFileAt(t, w.Data, rel, c)
	}
	os.Symlink("/etc/passwd", filepath.Join(w.Data, "books", "link"))
	t.Setenv("QINQIN_SECRET", "SUPER-SECRET-VALUE-0123456789")
	var buf bytes.Buffer
	if err := WriteServer(context.Background(), w.DB, w.Data, AllIncluded, &buf, testMeta); err != nil {
		t.Fatal(err)
	}
	files, order := untar(t, buf.Bytes())
	if order[len(order)-1] != "BACKUP-INFO.json" {
		t.Errorf("order %v", order)
	}
	for _, want := range []string{"qinqin.db", "books/1/1.json", "packs/p/manifest.json", "audio/aa/clip.mp3", "packs/speechless/manifest.json"} {
		if files[want] == nil {
			t.Errorf("%s missing from %v", want, order)
		}
	}
	for name := range files {
		for _, bad := range []string{"journal/", "ai-speech/", "cache/", "tmp/", "backups/", ".restore-", ".stage-", "link", "packs/speech/", "speech-cache/"} {
			if strings.Contains(name, bad) {
				t.Errorf("%s must not be in a server backup", name)
			}
		}
	}
	var info ServerInfo
	if err := json.Unmarshal(files["BACKUP-INFO.json"], &info); err != nil || info.Format != ServerFormat || len(info.Files) != len(files)-1 {
		t.Fatalf("info %+v %v", info, err)
	}
	for _, f := range info.Files {
		sum := sha256.Sum256(files[f.Name])
		if hex.EncodeToString(sum[:]) != f.SHA256 || f.Bytes != int64(len(files[f.Name])) {
			t.Errorf("%s: sha or size differs", f.Name)
		}
	}
	if bytes.Contains(buf.Bytes(), []byte("SUPER-SECRET-VALUE")) || bytes.Contains(files["qinqin.db"], []byte("SUPER-SECRET-VALUE")) {
		t.Error("QINQIN_SECRET is in the archive")
	}
	// the database opens and is intact
	p := filepath.Join(t.TempDir(), "copy.db")
	os.WriteFile(p, files["qinqin.db"], 0o600)
	c, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var ic string
	c.QueryRow(`PRAGMA integrity_check`).Scan(&ic)
	var n int
	c.QueryRow(`SELECT COUNT(*) FROM study_events`).Scan(&n)
	if ic != "ok" || n != 8 {
		t.Errorf("integrity %q, events %d", ic, n)
	}
	// the temp snapshot is gone
	if m, _ := filepath.Glob(filepath.Join(w.Data, "tmp", "backup-*")); len(m) != 0 {
		t.Errorf("snapshot files left: %v", m)
	}
}

func TestWriteServerSnapshotIsConsistentAndIncludeNarrows(t *testing.T) {
	w := newWorld(t)
	writeFileAt(t, w.Data, "books/1/1.json", "[]")
	afterSnapshot = func() {
		// a write that lands after the snapshot must not be in it
		exec(t, w.DB, `INSERT INTO languages (code, name, updated_at) VALUES ('late', 'late', 't')`)
	}
	t.Cleanup(func() { afterSnapshot = func() {} })
	exec(t, w.DB, `INSERT INTO languages (code, name, updated_at) VALUES ('early', 'early', 't')`)
	var buf bytes.Buffer
	if err := WriteServer(context.Background(), w.DB, w.Data, Include{DB: true}, &buf, testMeta); err != nil {
		t.Fatal(err)
	}
	files, order := untar(t, buf.Bytes())
	if len(order) != 2 || files["books/1/1.json"] != nil {
		t.Errorf("include db only: %v", order)
	}
	p := filepath.Join(t.TempDir(), "c.db")
	os.WriteFile(p, files["qinqin.db"], 0o600)
	c, _ := sql.Open("sqlite", p)
	defer c.Close()
	var early, late int
	c.QueryRow(`SELECT COUNT(*) FROM languages WHERE code = 'early'`).Scan(&early)
	c.QueryRow(`SELECT COUNT(*) FROM languages WHERE code = 'late'`).Scan(&late)
	if early != 1 || late != 0 {
		t.Errorf("early %d late %d", early, late)
	}
}

// TestWriteServerPausesTheOffsiteScheduleInTheCopy (#579): the archive's
// database has scheduled off-site backups off and marked paused by the
// restore, and no run still running; the live database is unchanged.
func TestWriteServerPausesTheOffsiteScheduleInTheCopy(t *testing.T) {
	w := newWorld(t)
	exec(t, w.DB, `INSERT INTO offsite_backup_settings (id, enabled, target, updated_at) VALUES (1, 1, 'local', 't')`)
	exec(t, w.DB, `INSERT INTO offsite_backup_runs (kind, trigger, target, status, started_at) VALUES
		('backup', 'schedule', 'local', 'ok', '2026-12-01T03:00:00Z'), ('backup', 'schedule', 'local', 'running', '2026-12-02T03:00:00Z')`)
	var buf bytes.Buffer
	if err := WriteServer(context.Background(), w.DB, w.Data, Include{DB: true}, &buf, testMeta); err != nil {
		t.Fatal(err)
	}
	files, _ := untar(t, buf.Bytes())
	open := func(name string, b []byte) *sql.DB {
		t.Helper()
		p := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", p)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	c := open("c.db", files["qinqin.db"])
	state := func(db *sql.DB) (enabled, paused, running, all int) {
		t.Helper()
		if err := db.QueryRow(`SELECT enabled, paused_by_restore FROM offsite_backup_settings`).Scan(&enabled, &paused); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(`SELECT COUNT(*) FILTER (WHERE status = 'running'), COUNT(*) FROM offsite_backup_runs`).Scan(&running, &all); err != nil {
			t.Fatal(err)
		}
		return
	}
	if e, p, r, n := state(c); e != 0 || p != 1 || r != 0 || n != 1 {
		t.Errorf("copy: enabled %d paused %d running %d runs %d, want 0 1 0 1", e, p, r, n)
	}
	if e, p, r, n := state(w.DB); e != 1 || p != 0 || r != 1 || n != 2 {
		t.Errorf("live: enabled %d paused %d running %d runs %d, want it unchanged", e, p, r, n)
	}
	var mode string
	if err := c.QueryRow(`PRAGMA journal_mode`).Scan(&mode); err != nil || mode != "delete" { // no WAL file to carry along
		t.Errorf("the copy's journal mode is %q (%v)", mode, err)
	}

	// Settings with the schedule off are marked too: a manual run on the
	// copy would otherwise prune the old server's target.
	exec(t, w.DB, `UPDATE offsite_backup_settings SET enabled = 0`)
	buf.Reset()
	if err := WriteServer(context.Background(), w.DB, w.Data, Include{DB: true}, &buf, testMeta); err != nil {
		t.Fatal(err)
	}
	files, _ = untar(t, buf.Bytes())
	c2 := open("c2.db", files["qinqin.db"])
	if e, p, _, _ := state(c2); e != 0 || p != 1 {
		t.Errorf("off: enabled %d paused %d, want 0 1", e, p)
	}
}

type failWriter struct{ n int }

func (f *failWriter) Write(p []byte) (int, error) {
	f.n += len(p)
	if f.n > 200 {
		return 0, errors.New("client went away")
	}
	return len(p), nil
}

func TestWriteServerRemovesTheSnapshotOnErrorAndCancel(t *testing.T) {
	w := newWorld(t)
	writeFileAt(t, w.Data, "audio/big.bin", strings.Repeat("x", 1<<20))
	if err := WriteServer(context.Background(), w.DB, w.Data, AllIncluded, &failWriter{}, testMeta); err == nil {
		t.Error("a failing writer did not fail the backup")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := WriteServer(ctx, w.DB, w.Data, AllIncluded, io.Discard, testMeta); err == nil {
		t.Error("a cancelled context did not stop the backup")
	}
	if m, _ := filepath.Glob(filepath.Join(w.Data, "tmp", "backup-*")); len(m) != 0 {
		t.Errorf("snapshot files left: %v", m)
	}
}

func TestCheckSpace(t *testing.T) {
	w := newWorld(t)
	old := freeBytes
	t.Cleanup(func() { freeBytes = old })
	freeBytes = func(string) (uint64, error) { return 1 << 20, nil }
	if err := CheckSpace(w.Data, 0); !errors.Is(err, ErrInsufficientStorage) {
		t.Errorf("low space: %v", err)
	}
	freeBytes = func(string) (uint64, error) { return 10 << 30, nil }
	if err := CheckSpace(w.Data, 0); err != nil {
		t.Errorf("plenty: %v", err)
	}
	if _, err := ParseInclude([]string{"db", "secrets"}); err == nil {
		t.Error("an unknown part was accepted")
	}
	if inc, _ := ParseInclude(nil); inc != AllIncluded {
		t.Error("empty include is all")
	}
}

func TestCheckSpaceCountsTheOutputArchive(t *testing.T) {
	w := newWorld(t)
	old := freeBytes
	t.Cleanup(func() { freeBytes = old })
	freeBytes = func(string) (uint64, error) { return 100 << 20, nil }
	if err := CheckSpace(w.Data, 0); err != nil {
		t.Fatalf("snapshot alone: %v", err)
	}
	if err := CheckSpace(w.Data, 200<<20); !errors.Is(err, ErrInsufficientStorage) {
		t.Errorf("snapshot plus a 200 MiB archive on the same volume: %v", err)
	}
	clean := t.TempDir()
	writeFileAt(t, clean, "books/1/1.json", strings.Repeat("x", 1000))
	writeFileAt(t, clean, "audio/a.bin", strings.Repeat("y", 500))
	if got := EstimateServerBytes(clean, Include{Books: true, Audio: true}); got != 1500 {
		t.Errorf("estimate %d, want 1500", got)
	}
	if got := EstimateServerBytes(clean, Include{Books: true}); got != 1000 {
		t.Errorf("estimate %d, want 1000", got)
	}
	// The speech packs and the clip cache are not in the archive, so not in
	// the estimate either.
	writeFileAt(t, clean, "packs/p/manifest.json", strings.Repeat("p", 20))
	writeFileAt(t, clean, "packs/"+SpeechPacksDir+"/kokoro-ja/1/model_quantized.onnx", strings.Repeat("m", 5000))
	writeFileAt(t, clean, "speech-cache/ab/clip.wav", strings.Repeat("w", 7000))
	if got := EstimateServerBytes(clean, Include{Books: true, Packs: true}); got != 1020 {
		t.Errorf("estimate %d, want 1020 (no speech pack, no clip)", got)
	}
}
