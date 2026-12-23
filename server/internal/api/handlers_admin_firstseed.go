package api

import (
	"context"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"

	"qinqin/internal/auth"
	"qinqin/internal/periodic"
	"qinqin/internal/seedchoice"
)

// FirstSeeder is the first start's language choice (Setup's "Languages on
// this server"): a fresh server that QINQIN_SEED_LANGUAGES did not tell
// which languages to install waits, and its first administrator picks them.
// cmd/qinqin implements it over the seed roots; nil: the server never asks.
type FirstSeeder interface {
	// Offer is the state of the first-start seed (waiting, done or off;
	// the API itself reports a run it started as running) and the languages
	// the bundled packs offer.
	Offer(ctx context.Context) (SeedOffer, error)
	// Run installs the packs of choice, telling progress after each pack
	// (done of total), and marks the first-start seed done; a failure leaves
	// the server waiting again.
	Run(ctx context.Context, choice seedchoice.Choice, progress func(done, total int)) error
}

// The first-start seed's states as Offer reports them.
const (
	SeedStateWaiting = "waiting" // nothing installed yet: the administrator picks the languages
	SeedStateRunning = "running" // installing (a run from Setup; the API reports it)
	SeedStateDone    = "done"    // installed, or a server seeded another way
	SeedStateOff     = "off"     // QINQIN_AUTO_SEED=0, or no bundled packs here
)

// SeedOffer is what the bundled packs offer a waiting server.
type SeedOffer struct {
	State string `json:"state"`
	// Languages are the study languages with bundled packs, each with what
	// its packs (English meanings included) take on disk.
	Languages []SeedLanguage `json:"languages"`
	// Meanings are the meaning languages besides English that bundled
	// dictionaries give, with the study languages they are for.
	Meanings []SeedMeaning `json:"meanings"`
}

// SeedLanguage is one study language a waiting server can install.
type SeedLanguage struct {
	Code  string `json:"code"`
	Packs int    `json:"packs"`
	Bytes int64  `json:"bytes"`
}

// SeedMeaning is one meaning language besides English.
type SeedMeaning struct {
	Code      string   `json:"code"`
	Languages []string `json:"languages"`
	Packs     int      `json:"packs"`
	Bytes     int64    `json:"bytes"`
}

// WithFirstSeeder sets the first-start language choice.
func WithFirstSeeder(f FirstSeeder) Option {
	return func(s *server) { s.adminArea.firstSeed.seeder = f }
}

// firstSeedState is the run the administrator started from Setup.
type firstSeedState struct {
	seeder FirstSeeder

	mu          sync.Mutex
	running     bool
	failed      bool // the last run failed (the server waits again)
	done, total int

	// The per-language install and removal after the first start
	// (WithLanguagePacks, handlers_admin_language_packs.go), under mu too.
	languages LanguagePacks
	job       *languageJob // the running per-language install or removal
	jobFailed string       // the language whose last install failed ("" none)
}

// seedProgress is how far a running first-start seed is, in packs.
type seedProgress struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// firstSeedAnswer is the answer of GET and POST /api/admin/setup/languages.
type firstSeedAnswer struct {
	SeedOffer
	// Progress is how far a running seed this server started is (null:
	// none runs, or the start is resuming one by itself).
	Progress *seedProgress `json:"progress"`
	// Failed is true when the last run from Setup failed and the server
	// waits again (the server log has the reason).
	Failed bool `json:"failed"`
}

const maxFirstSeedBody = 4 << 10

func (s *adminAPI) firstSeedAnswer(ctx context.Context) (firstSeedAnswer, error) {
	f := &s.firstSeed
	out := firstSeedAnswer{SeedOffer: SeedOffer{State: SeedStateOff, Languages: []SeedLanguage{}, Meanings: []SeedMeaning{}}}
	// Offer under the lock, as the POST does: a run that ends between
	// reading the marker and reading running would otherwise read as a
	// failed one (waiting, not running).
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.seeder != nil {
		offer, err := f.seeder.Offer(ctx)
		if err != nil {
			return out, err
		}
		out.SeedOffer = offer
	}
	if f.running {
		out.State = SeedStateRunning
		out.Progress = &seedProgress{Done: f.done, Total: f.total}
	}
	out.Failed = f.failed && out.State == SeedStateWaiting
	return out, nil
}

// handleGetFirstSeed serves GET /api/admin/setup/languages: the state of
// the first-start seed (waiting for the administrator's languages, running,
// done or off), the study and meaning languages the bundled packs offer with
// their size on disk, and a running seed's progress in packs.
func (s *adminAPI) handleGetFirstSeed(w http.ResponseWriter, r *http.Request) {
	out, err := s.firstSeedAnswer(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// handleStartFirstSeed serves POST /api/admin/setup/languages {languages,
// meanings}: on a server waiting for its languages, installs the bundled
// packs of the study languages named (at least one, each offered) with the
// dictionaries in the meaning languages named besides English, in the
// background; audited packs_seeded. Answers 202 with the state; 409
// seed_running while a seed runs, nothing_to_seed when the server is not
// waiting.
func (s *adminAPI) handleStartFirstSeed(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var body struct {
		Languages []string `json:"languages"`
		Meanings  []string `json:"meanings"`
	}
	if !decodeBody(w, r, &body, maxFirstSeedBody, true) {
		return
	}
	f := &s.firstSeed
	if f.seeder == nil {
		writeError(w, http.StatusConflict, "nothing_to_seed", "This server does not wait for its languages.")
		return
	}
	// The offer is read under the lock: a run of this server marks the seed
	// done before it clears running under the lock, so a second request
	// sees the run still going or its end, never a gap between the two.
	f.mu.Lock()
	offer, err := f.seeder.Offer(r.Context())
	if err != nil {
		f.mu.Unlock()
		writeInternal(w, r, err)
		return
	}
	choice := seedchoice.Choice{Languages: body.Languages, Meanings: body.Meanings}.Normal()
	if msg := checkFirstSeedChoice(offer, choice); msg != "" {
		f.mu.Unlock()
		writeError(w, http.StatusBadRequest, "bad_request", msg)
		return
	}
	switch {
	case f.running || f.job != nil || offer.State == SeedStateRunning:
		f.mu.Unlock()
		writeError(w, http.StatusConflict, "seed_running", "A seed is already running.")
		return
	case offer.State != SeedStateWaiting:
		f.mu.Unlock()
		writeError(w, http.StatusConflict, "nothing_to_seed", "This server does not wait for its languages.")
		return
	}
	f.running, f.failed, f.done, f.total = true, false, 0, 0
	f.mu.Unlock()
	parent := s.bg
	if parent == nil {
		parent = context.Background()
	}
	actor := admin.ID
	started := s.goBackground(func() {
		err := periodic.Call("setup: install the languages", log.Printf, func() error {
			return f.seeder.Run(parent, choice, func(done, total int) {
				f.mu.Lock()
				f.done, f.total = done, total
				f.mu.Unlock()
			})
		})
		if err != nil {
			log.Printf("setup: install the languages %s: %v", choice, err)
		}
		detail := map[string]any{"language": auditList(choice.Languages), "meanings": auditList(choice.Meanings)}
		f.mu.Lock()
		detail["count"] = f.done
		f.mu.Unlock()
		if err != nil {
			detail["reason"] = "failed"
		}
		if aErr := auth.Audit(context.WithoutCancel(parent), s.db, auth.AuditEvent{Action: "packs_seeded", ActorID: actor, Detail: detail}); aErr != nil {
			log.Printf("setup: audit of the language install: %v", aErr)
		}
		f.mu.Lock()
		f.running, f.failed = false, err != nil
		f.mu.Unlock()
		if s.test.firstSeedDone != nil {
			s.test.firstSeedDone()
		}
	})
	if !started {
		f.mu.Lock()
		f.running = false
		f.mu.Unlock()
		writeError(w, http.StatusConflict, "conflict", "The server is shutting down.")
		return
	}
	out, err := s.firstSeedAnswer(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusAccepted, out)
}

// checkFirstSeedChoice reports what is wrong with a choice ("": nothing):
// at least one study language, and only languages the offer has.
func checkFirstSeedChoice(offer SeedOffer, c seedchoice.Choice) string {
	if len(c.Languages) == 0 {
		return "Pick at least one language."
	}
	for _, code := range c.Languages {
		if !slices.ContainsFunc(offer.Languages, func(l SeedLanguage) bool { return l.Code == code }) {
			return "The bundled packs offer no language " + quoteCode(code) + "."
		}
	}
	for _, code := range c.Meanings {
		if !slices.ContainsFunc(offer.Meanings, func(m SeedMeaning) bool { return m.Code == code }) {
			return "The bundled dictionaries offer no meanings in " + quoteCode(code) + "."
		}
	}
	return ""
}

// quoteCode quotes a code from the request for an error message, cut short.
func quoteCode(code string) string {
	if len(code) > 16 {
		code = code[:16]
	}
	return `"` + code + `"`
}

// auditList is a list of language codes as one audit value (cut to the
// detail's length limit).
func auditList(codes []string) string {
	s := strings.Join(codes, ",")
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}
