package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"sync"
	"testing"

	"qinqin/internal/seedchoice"
)

// fakeFirstSeeder offers zh and ja with German meanings; Run reports one
// step, then waits for release and answers fail.
type fakeFirstSeeder struct {
	mu      sync.Mutex
	state   string
	chosen  []seedchoice.Choice
	step    chan struct{} // closed once Run told its first progress
	release chan struct{}
	fail    error
}

func newFakeFirstSeeder() *fakeFirstSeeder {
	return &fakeFirstSeeder{state: SeedStateWaiting, step: make(chan struct{}), release: make(chan struct{})}
}

func (f *fakeFirstSeeder) Offer(context.Context) (SeedOffer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return SeedOffer{
		State:     f.state,
		Languages: []SeedLanguage{{Code: "ja", Packs: 3, Bytes: 300}, {Code: "zh", Packs: 2, Bytes: 200}},
		Meanings:  []SeedMeaning{{Code: "de", Languages: []string{"ja", "zh"}, Packs: 2, Bytes: 20}},
	}, nil
}

func (f *fakeFirstSeeder) Run(_ context.Context, c seedchoice.Choice, progress func(done, total int)) error {
	f.mu.Lock()
	f.chosen = append(f.chosen, c)
	f.state = SeedStateRunning
	f.mu.Unlock()
	progress(1, 4)
	close(f.step)
	<-f.release
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		f.state = SeedStateWaiting
		return f.fail
	}
	f.state = SeedStateDone
	return nil
}

func firstSeedOf(t *testing.T, b []byte) firstSeedAnswer {
	t.Helper()
	var out firstSeedAnswer
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	return out
}

func TestFirstSeedOffersAndInstallsTheLanguagesPicked(t *testing.T) {
	f := newFakeFirstSeeder()
	s, h, _, a, _ := newGateServerFresh(t, WithFirstSeeder(f))
	finished := make(chan struct{})
	s.test.firstSeedDone = func() { close(finished) }

	status, b := call(t, h, http.MethodGet, "/api/admin/setup/languages", a.admin, "")
	got := firstSeedOf(t, b)
	if status != http.StatusOK || got.State != SeedStateWaiting || len(got.Languages) != 2 || got.Progress != nil || got.Failed {
		t.Fatalf("GET = %d %s", status, b)
	}
	if status, _ := call(t, h, http.MethodGet, "/api/admin/setup/languages", a.user, ""); status != http.StatusForbidden {
		t.Errorf("a learner read the offer: %d", status)
	}
	for _, body := range []string{`{"languages":[],"meanings":[]}`, `{"languages":["ko"],"meanings":[]}`, `{"languages":["zh"],"meanings":["es"]}`} {
		if status, b := call(t, h, http.MethodPost, "/api/admin/setup/languages", a.admin, body); status != http.StatusBadRequest {
			t.Errorf("POST %s = %d %s, want 400", body, status, b)
		}
	}
	status, b = call(t, h, http.MethodPost, "/api/admin/setup/languages", a.admin, `{"languages":["zh","zh"],"meanings":["de","en"]}`)
	if status != http.StatusAccepted {
		t.Fatalf("POST = %d %s", status, b)
	}
	<-f.step
	got = firstSeedOf(t, mustGet(t, h, a.admin))
	if got.State != SeedStateRunning || got.Progress == nil || *got.Progress != (seedProgress{Done: 1, Total: 4}) {
		t.Errorf("while running: %+v", got)
	}
	if status, b := call(t, h, http.MethodPost, "/api/admin/setup/languages", a.admin, `{"languages":["ja"],"meanings":[]}`); status != http.StatusConflict || errorCode(b) != "seed_running" {
		t.Errorf("second POST = %d %s", status, b)
	}
	close(f.release)
	<-finished
	got = firstSeedOf(t, mustGet(t, h, a.admin))
	if got.State != SeedStateDone || got.Progress != nil || got.Failed {
		t.Errorf("after the run: %+v", got)
	}
	if want := []seedchoice.Choice{{Languages: []string{"zh"}, Meanings: []string{"de"}}}; !reflect.DeepEqual(f.chosen, want) {
		t.Errorf("ran %+v, want %+v", f.chosen, want)
	}
	if status, b := call(t, h, http.MethodPost, "/api/admin/setup/languages", a.admin, `{"languages":["ja"],"meanings":[]}`); status != http.StatusConflict || errorCode(b) != "nothing_to_seed" {
		t.Errorf("POST when done = %d %s", status, b)
	}
	var detail string
	if err := s.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'packs_seeded'`).Scan(&detail); err != nil {
		t.Fatalf("audit row: %v", err)
	}
	var d map[string]any
	_ = json.Unmarshal([]byte(detail), &d)
	if d["language"] != "zh" || d["meanings"] != "de" || d["count"] != float64(1) {
		t.Errorf("audit detail %s", detail)
	}
}

func TestFirstSeedFailureWaitsAgain(t *testing.T) {
	f := newFakeFirstSeeder()
	f.fail = errors.New("disk full")
	s, h, _, a, _ := newGateServerFresh(t, WithFirstSeeder(f))
	finished := make(chan struct{})
	s.test.firstSeedDone = func() { close(finished) }
	if status, b := call(t, h, http.MethodPost, "/api/admin/setup/languages", a.admin, `{"languages":["ja"],"meanings":[]}`); status != http.StatusAccepted {
		t.Fatalf("POST = %d %s", status, b)
	}
	close(f.release)
	<-finished
	if got := firstSeedOf(t, mustGet(t, h, a.admin)); got.State != SeedStateWaiting || !got.Failed {
		t.Errorf("after a failure: %+v", got)
	}
}

// Without a first seeder (tests, a server without seed roots) the state is
// off and nothing starts.
func TestFirstSeedOffWithoutASeeder(t *testing.T) {
	_, h, _, a, _ := newGateServerFresh(t)
	if got := firstSeedOf(t, mustGet(t, h, a.admin)); got.State != SeedStateOff || got.Languages == nil || got.Meanings == nil {
		t.Errorf("GET = %+v", got)
	}
	if status, b := call(t, h, http.MethodPost, "/api/admin/setup/languages", a.admin, `{"languages":["ja"],"meanings":[]}`); status != http.StatusConflict || errorCode(b) != "nothing_to_seed" {
		t.Errorf("POST = %d %s", status, b)
	}
}

func mustGet(t *testing.T, h http.Handler, token string) []byte {
	t.Helper()
	status, b := call(t, h, http.MethodGet, "/api/admin/setup/languages", token, "")
	if status != http.StatusOK {
		t.Fatalf("GET = %d %s", status, b)
	}
	return b
}
