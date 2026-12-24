package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"qinqin/internal/fetchpack"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/speech"
	"qinqin/internal/speech/engine"
	"qinqin/internal/speechpack"
)

// packFetcher downloads and verifies a recipe's pack into the new directory
// out (fetchpack.Fetcher.Fetch); the tests give a fake.
type packFetcher interface {
	Fetch(ctx context.Context, r fetchpack.Recipe, out string, progress func(fetchpack.Progress)) error
}

// SpeechEngine is what Server admin → Speech reads of the speech engine:
// the start-time detection and whether a language's process runs.
// *engine.Manager is one.
type SpeechEngine interface {
	Status() engine.Status
	Running(lang string) bool
}

// SpeechCache is the natural voice's clip cache as Server admin → Speech
// sees it: its size, and emptying it. The speech service's *speech.Cache
// is one (serve passes it with WithSpeechCache); without it the server
// works on the speech_clips rows and the files under <data>/speech-cache/
// directly (speech.ClipTable).
type SpeechCache interface {
	Bytes(ctx context.Context) (int64, error)
	Clear(ctx context.Context) error
}

// WithPackFetch sets QINQIN_PACK_FETCH: false hides Available to install
// (an empty list) and refuses every fetch (403 pack_fetch_disabled).
// Without it fetching is on, as the variable's default.
func WithPackFetch(enabled bool) Option { return func(s *server) { s.fetchArea.fetchOff = !enabled } }

// WithSpeechEngine hands Server admin → Speech the speech engine (its
// detection and processes) and, when it is also a speech.Engine (as
// *engine.Manager is), the natural voice's routes; without it the engine
// reads as missing. A nil *engine.Manager must not be passed.
func WithSpeechEngine(e SpeechEngine) Option { return func(s *server) { s.fetchArea.engine = e } }

// WithSpeechCache sets the clip cache Server admin → Speech reports and
// empties. A *speech.Cache (serve passes one, QINQIN_SPEECH_CACHE_MB) is
// also the cache the natural voice's routes fill (initSpeech), so emptying
// it waits for a clip being stored. Without it both share a new
// *speech.Cache with the default cap.
func WithSpeechCache(c SpeechCache) Option { return func(s *server) { s.fetchArea.cache = c } }

// fetchStagePrefix names the directory a fetch stages its pack in, under
// <data>/packs: a .stage-* directory, so the storage report counts it as
// temporary and the stage sweeper removes one a crash left behind (never
// the running fetch's).
const fetchStagePrefix = ".stage-fetch-"

// cancelWait bounds how long DELETE waits for a cancelled fetch to clean up.
const cancelWait = 30 * time.Second

// fetchProgress is a recipe's fetch state (fetch.json, progress).
type fetchProgress struct {
	State string `json:"state"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	Error string `json:"error,omitempty"`
}

// fetchRun is the running fetch.
type fetchRun struct {
	id     string
	stage  string // <data>/packs/.stage-fetch-*; "" until made
	cancel context.CancelFunc
	done   chan struct{} // closed when the job has ended and cleaned up
}

// fetchState is the running fetch (at most one) and the last progress of
// each recipe since the start; nothing of it is stored.
type fetchState struct {
	mu       sync.Mutex
	run      *fetchRun
	progress map[string]fetchProgress
}

// errFetchBusy: a fetch runs already (409 fetch_busy).
var errFetchBusy = errors.New("a fetch is already running")

// begin marks id's fetch as running and its progress as fetching.
func (f *fetchState) begin(id string, total int64, cancel context.CancelFunc) (*fetchRun, fetchProgress, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.run != nil {
		return nil, fetchProgress{}, errFetchBusy
	}
	if f.progress == nil {
		f.progress = map[string]fetchProgress{}
	}
	f.run = &fetchRun{id: id, cancel: cancel, done: make(chan struct{})}
	p := fetchProgress{State: fetchpack.StateFetching, Total: total}
	f.progress[id] = p
	return f.run, p, nil
}

// set records run's progress while it is the running fetch.
func (f *fetchState) set(run *fetchRun, p fetchProgress) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.run == run {
		f.progress[run.id] = p
	}
}

// update changes run's progress in place while it is the running fetch.
func (f *fetchState) update(run *fetchRun, fn func(*fetchProgress)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.run == run {
		p := f.progress[run.id]
		fn(&p)
		f.progress[run.id] = p
	}
}

// setStage records the stage directory of run.
func (f *fetchState) setStage(run *fetchRun, dir string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	run.stage = dir
}

// finish records run's last progress and ends it.
func (f *fetchState) finish(run *fetchRun, p fetchProgress) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.run == run {
		f.progress[run.id] = p
		f.run = nil
	}
}

// abandon ends run that never started (the server is shutting down).
func (f *fetchState) abandon(run *fetchRun) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.run == run {
		delete(f.progress, run.id)
		f.run = nil
	}
}

// get is id's progress: idle when no fetch of it ran since the start.
func (f *fetchState) get(id string) fetchProgress {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p, ok := f.progress[id]; ok {
		return p
	}
	return fetchProgress{State: fetchpack.StateIdle}
}

// current is the running fetch, or nil.
func (f *fetchState) current() *fetchRun {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.run
}

// ownsStage reports whether dir is the running fetch's stage.
func (f *fetchState) ownsStage(dir string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.run != nil && f.run.stage != "" && f.run.stage == dir
}

// recipe is the embedded recipe of id.
func (s *adminFetchAPI) recipe(id string) (fetchpack.Recipe, bool) { return fetchpack.Find(id) }

// availableBody is one recipe on Available to install (fetch.json,
// available.packKeys).
type availableBody struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Language     string `json:"language"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Bytes        int64  `json:"bytes"`
	License      string `json:"license"`
	Attribution  string `json:"attribution"`
	Installed    bool   `json:"installed"`
	FilesMissing bool   `json:"filesMissing"`
	State        string `json:"state"`
}

// handleListAvailable serves GET /api/admin/packs/available: the recipes
// this server can fetch, whether each is installed, and its fetch's state.
// With fetching switched off it lists nothing.
func (s *adminFetchAPI) handleListAvailable(w http.ResponseWriter, r *http.Request) {
	out := struct {
		Enabled bool            `json:"enabled"`
		Packs   []availableBody `json:"packs"`
	}{Enabled: !s.fetchOff, Packs: []availableBody{}}
	if s.fetchOff {
		writeJSON(w, http.StatusOK, out)
		return
	}
	recipes, err := fetchpack.Recipes()
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for _, rc := range recipes {
		installed, missing, err := s.speechPackState(r.Context(), rc)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		out.Packs = append(out.Packs, availableBody{
			ID: rc.ID, Type: rc.Type, Language: rc.Language, Name: rc.Name, Version: rc.Version, Bytes: rc.Bytes(),
			License: rc.License, Attribution: rc.Attribution, Installed: installed, FilesMissing: missing,
			State: s.fetch.get(rc.ID).State,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// speechPackState reports whether a pack of the recipe's id is installed,
// and whether its files are missing (a restored backup).
func (s *adminFetchAPI) speechPackState(ctx context.Context, rc fetchpack.Recipe) (installed, filesMissing bool, err error) {
	if rc.Type != pack.TypeSpeech {
		return false, false, nil
	}
	state, err := speechpack.State(ctx, s.db, rc.ID)
	return state != "", state == speechpack.StateFilesMissing, err
}

// handleStartFetch serves POST /api/admin/packs/available/{id}: the body's
// licence must be the recipe's licence string exactly (the administrator
// ticked its box). The fetch runs in the background (202 with its
// progress); one runs at a time.
func (s *adminFetchAPI) handleStartFetch(w http.ResponseWriter, r *http.Request) {
	if s.fetchOff {
		writeError(w, http.StatusForbidden, "pack_fetch_disabled", "This server fetches no packs (QINQIN_PACK_FETCH=off).")
		return
	}
	var req struct {
		License *string `json:"license"`
	}
	if !decodeBody(w, r, &req, maxInstallBody, true) {
		return
	}
	if req.License == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Send the pack's licence.")
		return
	}
	rc, ok := s.recipe(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "No pack of that id can be fetched.")
		return
	}
	if *req.License != rc.License {
		writeError(w, http.StatusConflict, "licence_mismatch", "Confirm the pack's licence: the licence sent is not the pack's.")
		return
	}
	ctx, cancel := context.WithCancel(s.bg)
	run, p, err := s.fetch.begin(rc.ID, rc.Bytes(), cancel)
	if err != nil {
		cancel()
		writeError(w, http.StatusConflict, "fetch_busy", "A pack is being fetched already; try again when it has finished.")
		return
	}
	admin := userOf(r).ID
	if !s.goBackground(func() { s.runFetch(ctx, run, rc, admin) }) {
		cancel()
		s.fetch.abandon(run)
		close(run.done)
		writeError(w, http.StatusConflict, "conflict", "The server is shutting down.")
		return
	}
	writeJSON(w, http.StatusAccepted, p)
}

// runFetch downloads and verifies rc into a stage under <data>/packs and
// installs it with packs.Import under the pack mutex. A cancellation (DELETE,
// the server's shutdown) leaves the state idle; a download, size or hash
// failure is failed pack_fetch_failed. The stage is removed on every exit,
// and the job counts as a write in flight for maintenance mode.
func (s *adminFetchAPI) runFetch(ctx context.Context, run *fetchRun, rc fetchpack.Recipe, adminID int64) {
	s.maint.inFlight.Add(1)
	total := rc.Bytes()
	final := fetchProgress{State: fetchpack.StateIdle}
	defer func() {
		if p := recover(); p != nil {
			log.Printf("pack fetch %s panicked: %v\n%s", rc.ID, p, debug.Stack())
			final = fetchProgress{State: fetchpack.StateFailed, Total: total, Error: "internal"}
		}
		if run.stage != "" {
			os.RemoveAll(run.stage)
		}
		run.cancel()
		s.fetch.finish(run, final)
		s.maint.inFlight.Add(-1)
		close(run.done)
		if s.test.fetchDone != nil {
			s.test.fetchDone <- rc.ID
		}
	}()
	fail := func(code string, err error) {
		if ctx.Err() != nil {
			final = fetchProgress{State: fetchpack.StateIdle}
			return
		}
		log.Printf("pack fetch %s: %v", rc.ID, err)
		final = s.fetch.get(rc.ID)
		final.State, final.Error = fetchpack.StateFailed, code
	}

	packsDir := filepath.Join(s.dataDir, "packs")
	if err := os.MkdirAll(packsDir, 0o755); err != nil {
		fail("internal", err)
		return
	}
	stage, err := os.MkdirTemp(packsDir, fetchStagePrefix)
	if err != nil {
		fail("internal", err)
		return
	}
	s.fetch.setStage(run, stage)
	out := filepath.Join(stage, "pack")
	err = s.packFetcher().Fetch(ctx, rc, out, func(p fetchpack.Progress) {
		if p.State == fetchpack.StateDone {
			p.State = fetchpack.StateVerifying // the stage is ready; the install follows
		}
		s.fetch.set(run, fetchProgress{State: p.State, Done: p.Done, Total: p.Total})
	})
	switch {
	case errors.Is(err, fetchpack.ErrFailed):
		fail("pack_fetch_failed", err)
		return
	case err != nil:
		fail("internal", err)
		return
	}
	s.fetch.update(run, func(p *fetchProgress) { p.State, p.Done, p.Total = fetchpack.StateInstalling, total, total })
	if err := s.installFetched(ctx, out, adminID); err != nil {
		fail("internal", err)
		return
	}
	final = fetchProgress{State: fetchpack.StateDone, Done: total, Total: total}
}

// installFetched imports the fetched pack in dir under the pack mutex; it
// installs nothing while maintenance mode is on. The install is audited
// pack_installed for the administrator who started the fetch (#583); a
// failed row is logged, the pack being installed.
func (s *adminFetchAPI) installFetched(ctx context.Context, dir string, adminID int64) error {
	s.dictArea.packMu.Lock()
	defer s.dictArea.packMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.maint.sw.Active(ctx) {
		return errors.New("maintenance mode is on: nothing was installed")
	}
	pk, err := pack.LoadPack(dir)
	if err != nil {
		return err
	}
	line, err := packs.Import(ctx, s.db, pk, packs.WithSpeechStore(packs.SpeechStore(s.dataDir)), packs.WithOnChange(s.packChanged))
	if err != nil {
		return err
	}
	log.Printf("pack fetch %s: installed (%s)", pk.ID, line)
	if err := s.auditInstall(context.WithoutCancel(ctx), adminID, pk.Type, packs.RegistryID(pk.Manifest)); err != nil {
		log.Printf("pack fetch %s: audit: %v", pk.ID, err)
	}
	return nil
}

// packFetcher is the fetcher of the server: the real one unless a test set
// another.
func (s *adminFetchAPI) packFetcher() packFetcher {
	if s.fetcher != nil {
		return s.fetcher
	}
	return realFetcher
}

// realFetcher is the one fetchpack.Fetcher of the server (it runs one fetch
// at a time itself, too).
var realFetcher = &fetchpack.Fetcher{}

// handleFetchProgress serves GET /api/admin/packs/available/{id}: the
// recipe's fetch state, kept in memory (idle when none ran since the
// start).
func (s *adminFetchAPI) handleFetchProgress(w http.ResponseWriter, r *http.Request) {
	rc, ok := s.recipe(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "No pack of that id can be fetched.")
		return
	}
	writeJSON(w, http.StatusOK, s.fetch.get(rc.ID))
}

// handleCancelFetch serves DELETE /api/admin/packs/available/{id}: it
// cancels the recipe's running fetch and waits for its stage to be removed
// (the state is idle then); with none running it is 204 too.
func (s *adminFetchAPI) handleCancelFetch(w http.ResponseWriter, r *http.Request) {
	rc, ok := s.recipe(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "No pack of that id can be fetched.")
		return
	}
	if run := s.fetch.current(); run != nil && run.id == rc.ID {
		run.cancel()
		select {
		case <-run.done:
		case <-r.Context().Done():
		case <-time.After(cancelWait):
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// speechEngineBody is the engine's detection (fetch.json, speech.engine).
type speechEngineBody struct {
	Available   bool   `json:"available"`
	Reason      string `json:"reason"`
	Protocol    int    `json:"protocol"`
	ORTVersion  string `json:"ortVersion"`
	JPreprocess string `json:"jpreprocess"`
	Espeak      string `json:"espeak"`
}

// speechLanguageBody is one language that has a recipe (fetch.json,
// speech.languageKeys).
type speechLanguageBody struct {
	Lang      string `json:"lang"`
	Installed bool   `json:"installed"`
	Engine    bool   `json:"engine"`
	Process   string `json:"process"`
}

// speechAdminBody is Server admin → Speech (fetch.json, speech.keys).
type speechAdminBody struct {
	Enabled    bool                 `json:"enabled"`
	Engine     speechEngineBody     `json:"engine"`
	Secret     string               `json:"secret"`
	Languages  []speechLanguageBody `json:"languages"`
	CacheBytes int64                `json:"cacheBytes"`
}

// handleGetSpeechAdmin serves GET /api/admin/speech: the natural voice's settings: whether it is
// offered, the speech engine's state, its languages and voices, and the size of the clip cache.
func (s *adminFetchAPI) handleGetSpeechAdmin(w http.ResponseWriter, r *http.Request) {
	s.writeSpeechAdmin(w, r)
}

// handlePutSpeechAdmin serves PUT /api/admin/speech: {enabled} sets the
// switch "Offer the natural voice"; the answer is GET's.
func (s *adminFetchAPI) handlePutSpeechAdmin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if !decodeBody(w, r, &req, maxInstallBody, true) {
		return
	}
	if req.Enabled == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Send enabled, true or false.")
		return
	}
	// A change is audited in its own transaction (#583); the same value
	// again changes and records nothing.
	if _, err := speech.SetEnabled(context.WithoutCancel(r.Context()), s.db, *req.Enabled, userOf(r).ID); err != nil {
		writeInternal(w, r, err)
		return
	}
	s.writeSpeechAdmin(w, r)
}

// handleClearSpeechCache serves DELETE /api/admin/speech/cache: every clip
// is removed (204); the next request makes its clip again.
func (s *adminFetchAPI) handleClearSpeechCache(w http.ResponseWriter, r *http.Request) {
	if err := s.speechCache().Clear(r.Context()); err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeSpeechAdmin answers Server admin → Speech.
func (s *adminFetchAPI) writeSpeechAdmin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	enabled, err := speech.Enabled(ctx, s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	st := engine.Status{Code: engine.ReasonMissing}
	if s.engine != nil {
		st = s.engine.Status()
	}
	out := speechAdminBody{
		Enabled:   enabled,
		Engine:    speechEngineBody{Available: st.Available, Protocol: st.Protocol, ORTVersion: st.ORTVersion, JPreprocess: st.JPreprocess, Espeak: st.Espeak},
		Secret:    s.secretState(),
		Languages: []speechLanguageBody{},
	}
	if !st.Available {
		out.Engine.Reason = st.Code
		if out.Engine.Reason == "" {
			out.Engine.Reason = engine.ReasonFailed
		}
	}
	langs, piperOnly, err := recipeLanguages()
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	ready, err := speechpack.ReadyLanguages(ctx, s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for _, lang := range langs {
		process := "idle"
		if st.Available && s.engine.Running(lang) {
			process = "running"
		}
		// A language of Piper voices alone needs the engine's espeak-ng.
		served := st.Available && (!piperOnly[lang] || st.Piper())
		out.Languages = append(out.Languages, speechLanguageBody{Lang: lang, Installed: ready[lang], Engine: served, Process: process})
	}
	if out.CacheBytes, err = s.speechCache().Bytes(ctx); err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// recipeLanguages are the languages that have a recipe, sorted, and those
// whose recipes are all Piper voices.
func recipeLanguages() ([]string, map[string]bool, error) {
	recipes, err := fetchpack.Recipes()
	if err != nil {
		return nil, nil, err
	}
	var langs []string
	piperOnly := map[string]bool{}
	for _, rc := range recipes {
		piper := rc.Format == pack.FormatPiperONNX
		if !slices.Contains(langs, rc.Language) {
			langs = append(langs, rc.Language)
			piperOnly[rc.Language] = piper
		} else if !piper {
			piperOnly[rc.Language] = false
		}
	}
	slices.Sort(langs)
	return langs, piperOnly, nil
}

// secretState is QINQIN_SECRET's state (ok, missing, invalid): without a
// usable secret the clip cache has no key, and the natural voice is off.
func (s *adminFetchAPI) secretState() string {
	switch {
	case s.sealCur != nil:
		return "ok"
	case s.adminArea.doctorSet.Secret == "":
		return "missing"
	default:
		return "invalid"
	}
}

// speechCache is the clip cache: the speech service's, or the rows and
// files themselves.
func (s *adminFetchAPI) speechCache() SpeechCache {
	if s.cache != nil {
		return s.cache
	}
	// Without WithSpeechCache (tests, tools): the rows and files
	// themselves, with no locking against a writer.
	return speech.NewClipTable(s.db, s.dataDir)
}

// The speech service's clip cache is what Server admin → Speech reads and
// empties (serve passes it with WithSpeechCache).
var _ SpeechCache = (*speech.Cache)(nil)
