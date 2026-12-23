package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/db"
	"qinqin/internal/dbtest"
	"qinqin/internal/lemma"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// serve uses a rule-table pack installed before it started, and picks up a
// table another process (qinqin seed) changed while it runs (#176).
func TestServeUsesInstalledAndOutsideChangedTables(t *testing.T) {
	quietServeEnv(t)
	captureLog(t)
	t.Cleanup(func() { lemma.SetInstalled(nil) })
	defer func(d time.Duration) { lemmaWatchEvery = d }(lemmaWatchEvery)
	registerLanguages()
	data := t.TempDir()
	ctx := context.Background()
	dbtest.File(t, filepath.Join(data, "qinqin.db"))
	sqlDB, err := db.Open(filepath.Join(data, "qinqin.db"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(`{"id":"xh-dict","name":"Xh","version":"1","type":"dictionary",
		"language":"xh","license":"CC0-1.0","attribution":"test","format":"json"}`), 0o644)
	os.WriteFile(filepath.Join(dir, "dictionary.json"), []byte(`{"entries":[
		{"written":"hablar","kind":"word","readings":[{"type":"latin","value":"hablar"}],"glosses":["to speak"]}]}`), 0o644)
	root := t.TempDir()
	writeLemmaPack(t, root, "xh-rules", "xh", strings.Replace(lemmaTable("xh", "1"), `"reason": "past"`, `"reason": "first"`, 1))
	for _, d := range []string{dir, filepath.Join(root, "xh-rules")} {
		p, err := pack.LoadPack(d)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := packs.Import(ctx, sqlDB, p); err != nil {
			t.Fatal(err)
		}
	}
	// segment/at needs a session: a plain user signs in once, and the
	// session outlives the restart below.
	if _, err := auth.CreateUser(ctx, sqlDB, "reader", "Secret-pass-1-reader", false); err != nil {
		t.Fatal(err)
	}
	sqlDB.Close()
	lemma.SetInstalled(nil) // a new process knows nothing of the pack yet

	// First run: the watcher is too slow to matter, so only the start-up
	// load can make the pack's table the one in effect.
	lemmaWatchEvery = time.Hour
	addr, stop := startServe(t, data)
	token := signIn(t, addr, "reader", "Secret-pass-1-reader")
	reason := func() string {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, "http://"+addr+"/api/segment/at?"+url.Values{"lang": {"xh"}, "text": {"hablaba"}, "offset": {"0"}}.Encode(), nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var body struct {
			Match *struct{ Lemma, Reason string } `json:"match"`
		}
		if resp.StatusCode != http.StatusOK || json.Unmarshal(raw, &body) != nil || body.Match == nil || body.Match.Lemma != "hablar" {
			return resp.Status + " " + string(raw)
		}
		return body.Match.Reason
	}
	if got := reason(); got != "first" {
		t.Fatalf("segment/at before any change = %s, want the installed table (reason first)", got)
	}
	stop()

	// Second run: another process rewrites the table while serve runs.
	lemmaWatchEvery = 20 * time.Millisecond
	addr, stop = startServe(t, data)
	defer stop()

	other, err := db.Open(filepath.Join(data, "qinqin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err := other.Exec(`UPDATE lemma_rule_packs SET rules_json = ?, content_hash = 'other', updated_at = 'later' WHERE pack_id = 'xh-rules'`,
		strings.Replace(lemmaTable("xh", "2"), `"reason": "past"`, `"reason": "second"`, 1)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for reason() != "second" {
		if time.Now().After(deadline) {
			t.Fatalf("the outside change never took effect: %s", reason())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// startServe runs serve on data and returns its address and a stop func.
func startServe(t *testing.T, data string) (string, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	addrCh := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, data, func() (net.Listener, error) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err == nil {
				addrCh <- ln.Addr().String()
			}
			return ln, err
		})
	}()
	stopped := false
	stop := func() {
		if !stopped {
			stopped = true
			cancel()
			<-done
		}
	}
	select {
	case addr := <-addrCh:
		return addr, stop
	case err := <-done:
		t.Fatalf("serve returned: %v", err)
	case <-time.After(60 * time.Second):
		t.Fatal("serve did not listen")
	}
	return "", stop
}

// serve hands the package builder's hook to the bundled-pack sync: an image
// with a changed bundled table gives its package a new revision (#176).
func TestServeRebuildsTheRefreshedBundledPackage(t *testing.T) {
	quietServeEnv(t)
	captureLog(t)
	t.Cleanup(func() { lemma.SetInstalled(nil) })
	root := t.TempDir()
	t.Setenv("QINQIN_PACKS", root)
	writeLemmaPack(t, root, "xa-lemma", "xa", lemmaTable("xa", "1"))
	data := t.TempDir()
	revision := func(want int) {
		t.Helper()
		// reopen: serve created it
		sqlDB, err := db.Open(filepath.Join(data, "qinqin.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer sqlDB.Close()
		deadline := time.Now().Add(30 * time.Second)
		for {
			var rev int
			var state string
			err := sqlDB.QueryRow(`SELECT revision, state FROM packages WHERE id = 'lemma-rules.xa-lemma'`).Scan(&rev, &state)
			if err == nil && rev == want && state == "ready" {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("lemma-rules.xa-lemma: revision %d %s (%v), want %d ready", rev, state, err, want)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	_, stop := startServe(t, data)
	revision(1)
	stop()
	writeLemmaPack(t, root, "xa-lemma", "xa", lemmaTable("xa", "2")) // an upgraded image
	_, stop = startServe(t, data)
	defer stop()
	revision(2)
}

// signIn signs username in on the server at addr and returns the bearer token.
func signIn(t *testing.T, addr, username, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": username, "password": password})
	resp, err := http.Post("http://"+addr+"/api/auth/login", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Token string `json:"token"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&out) != nil || out.Token == "" {
		t.Fatalf("sign in %s: status %d", username, resp.StatusCode)
	}
	return out.Token
}
