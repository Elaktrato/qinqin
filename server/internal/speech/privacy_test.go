package speech

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"qinqin/internal/speech/engine"
)

// fakeBin is the test-only sidecar server/cmd/qinqin-speech-fake, built
// once by TestMain.
var fakeBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "qinqin-speech-fake-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fakeBin = filepath.Join(dir, "qinqin-speech-fake")
	build := exec.Command("go", "build", "-o", fakeBin, "qinqin/cmd/qinqin-speech-fake")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build the fake speech engine: %v\n%s", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// marker is the text whose every trace the privacy test looks for.
const marker = "PRIVACY-MARKER-語"

// A marker text goes through the service and the real sidecar boundary
// (the fake engine, whose stderr echoes every njd text) and is found in no
// log line (the service's, the manager's and the standard logger), no
// error, no row, no file name and nowhere in the database files. The
// request log of the route is task C7's (it prints method, path, status
// and time).
func TestTheTextLeavesNoTrace(t *testing.T) {
	var std bytes.Buffer
	log.SetOutput(&std)
	defer log.SetOutput(os.Stderr)

	f := newFixture(t, Limits{})
	bin := filepath.Join(t.TempDir(), "qinqin-speech")
	if err := os.Symlink(fakeBin, bin); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin+".flags", []byte("--echo-stderr"), 0o600); err != nil {
		t.Fatal(err)
	}
	st := engine.Detect(context.Background(), bin, "")
	if !st.Available {
		t.Fatalf("the fake engine: %s", st.Reason)
	}
	mgr := engine.NewManager(st, engine.Options{Path: bin, Idle: 100 * time.Millisecond, Logf: f.logs.logf})
	f.svc = NewService(Options{DB: f.db, DataDir: f.dataDir, Engine: mgr, Sealer: testSealer(t), Logf: f.logs.logf})
	ctx := context.Background()

	var errs []error
	// Japanese: the text goes to the sidecar's njd (and its stderr), then
	// a clip is made and stored.
	res, err := f.svc.Speak(ctx, 1, Request{Lang: "ja", Text: str(marker), Reading: str(marker), Voice: "female"})
	if err != nil {
		t.Fatalf("ja: %v", err)
	}
	if !ValidKey(res.Key) || f.rows(t) != 1 {
		t.Errorf("ja: %v, %d rows", res, f.rows(t))
	}
	// The recent-keys map remembers the request by an HMAC only.
	if keys := f.svc.recent.keys(); len(keys) != 1 {
		t.Errorf("ja: %d recent keys", len(keys))
	}
	for _, k := range f.svc.recent.keys() {
		if len(k) != 32 || strings.Contains(k, "MARKER") || strings.Contains(k, "語") {
			t.Errorf("a recent key is not an HMAC: %q", k)
		}
	}
	// Chinese: Latin text cannot be read; a too long text; an unknown
	// language; a busy and a failing engine are covered by their own tests.
	for _, req := range []Request{
		{Lang: "zh", Text: str(marker), Voice: "female"},
		{Lang: "zh", Text: str(marker), Reading: str(marker), Voice: "female"},
		{Lang: "ja", Text: str(strings.Repeat(marker, 20)), Voice: "female"},
		{Lang: "xx-" + marker, Text: str(marker), Voice: "female"},
		{Lang: "zh", Text: str(marker), Voice: marker},
	} {
		_, err := f.svc.Speak(ctx, 1, req)
		if err == nil {
			t.Errorf("%+v: no error", req)
			continue
		}
		errs = append(errs, err)
	}
	// The idle stop logs how the sidecar ended, with its stderr's line
	// count.
	waitFor(t, func() bool { return strings.Contains(f.logs.String(), "engine stopped") })
	if err := mgr.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}

	logs := f.logs.String() + "\n" + std.String()
	if !regexp.MustCompile(`[1-9][0-9]* stderr lines`).MatchString(logs) {
		t.Errorf("the sidecar's stderr was not counted (the echo did not happen?): %q", logs)
	}
	needles := []string{"PRIVACY-MARKER", "語", "MARKER"}
	for _, n := range needles {
		if strings.Contains(logs, n) {
			t.Errorf("the logs hold %q:\n%s", n, logs)
		}
		for _, err := range errs {
			var se *Error
			if strings.Contains(err.Error(), n) || (errors.As(err, &se) && strings.Contains(se.Message, n)) {
				t.Errorf("an error holds %q: %v", n, err)
			}
		}
	}

	// Rows: every column of speech_clips, as text.
	rows, err := f.db.Query(`SELECT key, bytes, seconds, model_sha, voice_sha, created_at, used_at FROM speech_clips`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var cols [7]string
		if err := rows.Scan(&cols[0], &cols[1], &cols[2], &cols[3], &cols[4], &cols[5], &cols[6]); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.Join(cols[:], "|"), "MARKER") {
			t.Errorf("a row holds the text: %v", cols)
		}
	}
	rows.Close()

	// The database files and every file name under the data directory.
	if _, err := f.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{f.dbPath, f.dbPath + "-wal"} {
		raw, err := os.ReadFile(p)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if bytes.Contains(raw, []byte("PRIVACY-MARKER")) {
			t.Errorf("%s holds the text", filepath.Base(p))
		}
	}
	err = filepath.WalkDir(f.dataDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(p, "MARKER") {
			t.Errorf("a file is named after the text: %s", p)
		}
		if d.Type().IsRegular() && strings.HasSuffix(p, ".wav") {
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if bytes.Contains(raw, []byte("PRIVACY-MARKER")) {
				t.Errorf("%s holds the text", p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
