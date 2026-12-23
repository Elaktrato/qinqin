package speech

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"qinqin/internal/speech/engine"
)

// keys are the recent-keys map's input keys.
func (r *recentKeys) keys() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.byKey))
	for k := range r.byKey {
		out = append(out, k)
	}
	return out
}

// sidecar is the real manager on the fake engine, which logs every start
// and request to its log file.
type sidecar struct {
	mgr *engine.Manager
	log string
}

func newSidecar(t *testing.T, f *fixture, idle time.Duration) *sidecar {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "qinqin-speech")
	if err := os.Symlink(fakeBin, bin); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(dir, "fake.log")
	if err := os.WriteFile(bin+".flags", []byte("--log\n"+logPath), 0o600); err != nil {
		t.Fatal(err)
	}
	st := engine.Detect(context.Background(), bin, "")
	if !st.Available {
		t.Fatalf("the fake engine: %s", st.Reason)
	}
	mgr := engine.NewManager(st, engine.Options{Path: bin, Idle: idle, Logf: f.logs.logf})
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := mgr.Shutdown(ctx); err != nil {
			t.Errorf("shutdown: %v", err)
		}
	})
	return &sidecar{mgr: mgr, log: logPath}
}

// events are the fake's starts and requests in order: "start", "njd",
// "synth", "unload", and "load" as "load:dict" (the dictionary alone) or
// "load:model" (the full pack).
func (sc *sidecar) events(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(sc.log)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	s := bufio.NewScanner(strings.NewReader(string(raw)))
	for s.Scan() {
		var v map[string]any
		if err := json.Unmarshal(s.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		switch {
		case v["start"] == true:
			out = append(out, "start")
		case v["request"] == "load":
			load, _ := v["load"].(map[string]any)
			if load["model"] != nil {
				out = append(out, "load:model")
			} else {
				out = append(out, "load:dict")
			}
		default:
			out = append(out, fmt.Sprint(v["request"]))
		}
	}
	return strings.Join(out, ",")
}

// After F4: a Japanese cache hit after the idle unload starts nothing (the
// recent-keys map); a Japanese text whose clip is cached but not in the map
// (a restart) starts the sidecar with the dictionary alone and never loads
// the model; a miss still loads the model and synthesizes.
func TestSpeakJaHitWithoutTheModel(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{})
	sc := newSidecar(t, f, 150*time.Millisecond)
	f.svc = NewService(Options{DB: f.db, DataDir: f.dataDir, Engine: sc.mgr, Sealer: testSealer(t), Logf: f.logs.logf})
	req := Request{Lang: "ja", Text: str("学校"), Voice: "female"}

	first, err := f.svc.Speak(ctx, 1, req)
	if err != nil {
		t.Fatal(err)
	}
	// The 150 ms idle unload can already have run by now (a slow -race run),
	// so the miss is read without it; the wait below insists on it.
	if got := strings.TrimSuffix(sc.events(t), ",unload"); got != "start,load:dict,njd,load:model,synth" {
		t.Fatalf("the miss: %s", got)
	}
	waitFor(t, func() bool { return !sc.mgr.Running("ja") })
	before := sc.events(t)
	if !strings.HasSuffix(before, ",unload") {
		t.Fatalf("no idle unload: %s", before)
	}

	// Layer 1: the repeated request is served from the map and the cache;
	// the sidecar stays stopped.
	start := time.Now()
	again, err := f.svc.Speak(ctx, 1, req)
	took := time.Since(start)
	if err != nil || again != first {
		t.Fatalf("the repeat: %v %v, want %v", again, err, first)
	}
	if got := sc.events(t); got != before || sc.mgr.Running("ja") {
		t.Errorf("the repeat touched the engine: %s", got)
	}
	t.Logf("layer 1: a repeated ja hit after the idle unload took %s, no sidecar start", took)

	// Layer 2: a new service (a restart: the map is empty) over the same
	// cache. The njd starts a sidecar with the dictionary alone; the clip
	// is found, and the model is never loaded.
	sc2 := newSidecar(t, f, time.Minute)
	svc2 := NewService(Options{DB: f.db, DataDir: f.dataDir, Engine: sc2.mgr, Sealer: testSealer(t), Logf: f.logs.logf})
	start = time.Now()
	hit, err := svc2.Speak(ctx, 1, req)
	took = time.Since(start)
	if err != nil || hit != first {
		t.Fatalf("after the restart: %v %v, want %v", hit, err, first)
	}
	if got := sc2.events(t); got != "start,load:dict,njd" {
		t.Errorf("after the restart: %s", got)
	}
	t.Logf("layer 2: a ja hit with an empty map took %s, dictionary-only load", took)
	if !strings.Contains(f.logs.String(), "ja engine loaded its dictionary alone") {
		t.Errorf("log:\n%s", f.logs)
	}

	// A miss (the other voice: its own njd, as the map does not know it)
	// loads the full pack into that sidecar and synthesizes; its repeat is
	// a map hit.
	male := req
	male.Voice = "male"
	made, err := svc2.Speak(ctx, 1, male)
	if err != nil || made.Key == first.Key || f.rows(t) != 2 {
		t.Fatalf("the miss: %v %v, %d rows", made, err, f.rows(t))
	}
	if got := sc2.events(t); got != "start,load:dict,njd,njd,load:model,synth" {
		t.Errorf("the miss: %s", got)
	}
	if again, err := svc2.Speak(ctx, 1, male); err != nil || again != made {
		t.Errorf("the repeat of the miss: %v %v", again, err)
	}
	if got := sc2.events(t); got != "start,load:dict,njd,njd,load:model,synth" {
		t.Errorf("the repeat of the miss reached the engine: %s", got)
	}

	// The map holds HMACs only: 32 bytes, never the text.
	keys := svc2.recent.keys()
	if len(keys) != 2 {
		t.Errorf("%d map entries", len(keys))
	}
	for _, k := range keys {
		if len(k) != 32 || strings.Contains(k, "学校") {
			t.Errorf("a map key is not an HMAC: %q", k)
		}
	}
}

// A map entry whose clip was evicted or cleared falls through to the
// normal path; Cache.Clear and a changed pack empty the map; Chinese is
// never in it.
func TestSpeakRecentKeysFallThrough(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{})
	req := Request{Lang: "ja", Text: str("学校"), Voice: "female"}
	res, err := f.svc.Speak(ctx, 1, req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Speak(ctx, 1, req); err != nil || len(f.eng.njds) != 1 || f.eng.count() != 1 {
		t.Fatalf("the repeat: %v, %d njds, %d syntheses", err, len(f.eng.njds), f.eng.count())
	}

	// Evicted (the file is gone): the entry falls through, the clip is made
	// again.
	path, _ := f.svc.Cache().Path(res.Key)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	again, err := f.svc.Speak(ctx, 1, req)
	if err != nil || again.Key != res.Key || len(f.eng.njds) != 2 || f.eng.count() != 2 {
		t.Fatalf("after the eviction: %v %v, %d njds, %d syntheses", again, err, len(f.eng.njds), f.eng.count())
	}

	// Cleared: the map is emptied with the cache.
	if err := f.svc.Cache().Clear(ctx); err != nil {
		t.Fatal(err)
	}
	if n := len(f.svc.recent.keys()); n != 1 {
		t.Fatalf("%d entries before the next request", n)
	}
	if _, ok := f.svc.recent.get(f.svc.Cache().generation(), f.svc.recent.keys()[0]); ok {
		t.Error("an entry survived Clear")
	}
	if _, err := f.svc.Speak(ctx, 1, req); err != nil || len(f.eng.njds) != 3 || f.eng.count() != 3 {
		t.Fatalf("after Clear: %v, %d njds, %d syntheses", err, len(f.eng.njds), f.eng.count())
	}

	// A changed pack (its row's stamp moves): the map is emptied.
	if _, err := f.db.Exec(`UPDATE speech_packs SET updated_at = '2099-01-01T00:00:00Z' WHERE language = 'ja'`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Speak(ctx, 1, req); err != nil || len(f.eng.njds) != 4 || f.eng.count() != 3 {
		t.Fatalf("after the pack changed: %v, %d njds, %d syntheses", err, len(f.eng.njds), f.eng.count())
	}

	// Chinese is never in the map.
	if _, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào")); err != nil {
		t.Fatal(err)
	}
	if n := len(f.svc.recent.keys()); n != 1 {
		t.Errorf("%d entries after a zh request", n)
	}
}

// The map is an LRU of at most its cap entries.
func TestRecentKeysLRU(t *testing.T) {
	r := newRecentKeys(2)
	r.put(0, 0, "a", "A")
	r.put(0, 0, "b", "B")
	if _, ok := r.get(0, "a"); !ok { // a is now the most recent
		t.Fatal("a is missing")
	}
	r.put(0, 0, "c", "C")
	if _, ok := r.get(0, "b"); ok {
		t.Error("b should have been dropped")
	}
	if k, ok := r.get(0, "a"); !ok || k != "A" {
		t.Error("a should be kept")
	}
	r.put(0, 1, "d", "D") // made before a Clear: not kept
	if _, ok := r.get(1, "d"); ok {
		t.Error("an entry of an old generation was kept")
	}
	if _, ok := r.get(1, "a"); ok {
		t.Error("the map was not emptied when the generation moved on")
	}
}
