// Package engine runs the speech sidecar qinqin-speech
// (docs/contracts/speech/engine.json): Detect finds it at start, and a
// Manager runs one sidecar process per language on demand, talks to it over
// stdin/stdout frames, unloads it when idle and kills it on a crash, a
// timeout, a protocol violation or the server's shutdown.
//
// The boundary (plan D1, review focus 3): the sidecar gets an empty
// environment except ORT_DYLIB_PATH, its pack's files as descriptors
// (fd 3 on, named /proc/self/fd/N in a load, so that it can run as the
// helpers' user, #622), and never a user id; frames are capped both ways; nothing a
// user typed reaches a log line or an error message: errors carry codes,
// and the sidecar's stderr is logged only as a line count.
package engine

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"qinqin/internal/helperproc"
	"qinqin/internal/pack"
)

// The defaults of the plan (D3, D4).
const (
	DefaultThreads = 2
	DefaultIdle    = 10 * time.Minute
	DefaultTimeout = 30 * time.Second
)

// Errors of a request. ErrFailed (and an *EngineError, which unwraps to it)
// is the server's 502 speech_failed; ErrUnavailable its 404
// speech_unavailable.
var (
	// ErrUnavailable: the engine was not detected (Status.Available false).
	ErrUnavailable = errors.New("speech engine: not available")
	// ErrClosed: the manager has shut down.
	ErrClosed = errors.New("speech engine: shut down")
	// ErrFailed: the sidecar crashed, timed out, broke the protocol or
	// refused the request. After a crash, a timeout or a protocol violation
	// it was killed; the next request starts a fresh one.
	ErrFailed = errors.New("speech engine: failed")
	// ErrBadRequest: the request or the pack is not one the sidecar
	// accepts; nothing was sent.
	ErrBadRequest = errors.New("speech engine: bad request")
)

// EngineError is an error frame of the sidecar: its code only (the
// sidecar's message is dropped, so nothing it says reaches an error or a
// log). It is ErrFailed for errors.Is.
type EngineError struct{ Code string }

// Error names the sidecar's error code.
func (e *EngineError) Error() string { return "speech engine: " + e.Code }

// Unwrap makes errors.Is(err, ErrFailed) hold.
func (e *EngineError) Unwrap() error { return ErrFailed }

// errorCode is an error code as the contract writes them; anything else
// from the sidecar is reported as "unknown".
var errorCode = regexp.MustCompile(`^[a-z_]{1,32}$`)

// language is a slot key: a language code (logged, so never free text).
var language = regexp.MustCompile(`^[a-z]{2,3}$`)

// Pack is what a sidecar loads: the pack's directory (absolute) and its
// files' names relative to it ('/'-separated, from the manifest). A Kokoro
// pack has Model, Female and Male, and Dict (the dictionary's folder) for
// Japanese only; a Piper pack has Vits alone (its model; the server reads
// its config itself).
type Pack struct {
	Dir    string
	Model  string
	Female string
	Male   string
	Dict   string
	Vits   string
	// ID is the pack's id: a Piper voice's sidecar slot, so a new version
	// of the pack replaces the old one's process.
	ID string
}

// PackFromManifest is the Pack of an installed speech pack whose files are
// in dir: its model, its two voices and, when it has g2p-dict files, the
// dictionary folder.
func PackFromManifest(dir string, m pack.Manifest) (Pack, error) {
	if m.Format == pack.FormatPiperONNX {
		model, ok := m.SpeechFile(pack.RoleModel, "")
		if !ok {
			return Pack{}, fmt.Errorf("%w: the speech pack %q lacks its model", ErrBadRequest, m.ID)
		}
		pk := Pack{Dir: dir, Vits: model.Name, ID: m.ID}
		if _, err := pk.load(DefaultThreads); err != nil {
			return Pack{}, err
		}
		return pk, nil
	}
	model, ok1 := m.SpeechFile(pack.RoleModel, "")
	female, ok2 := m.SpeechFile(pack.RoleVoice, pack.VoiceFemale)
	male, ok3 := m.SpeechFile(pack.RoleVoice, pack.VoiceMale)
	if !ok1 || !ok2 || !ok3 {
		return Pack{}, fmt.Errorf("%w: the speech pack %q lacks its model or a voice", ErrBadRequest, m.ID)
	}
	pk := Pack{Dir: dir, Model: model.Name, Female: female.Name, Male: male.Name}
	if _, ok := m.SpeechFile(pack.RoleG2PDict, ""); ok {
		pk.Dict = pack.SpeechDictDir
	}
	if _, err := pk.load(DefaultThreads); err != nil {
		return Pack{}, err
	}
	return pk, nil
}

// key identifies what a load request loads.
func (r loadRequest) key() string { return fmt.Sprintf("%s %d", r.files(), r.Threads) }

// load is the pack's load request: every path absolute and under Dir.
func (pk Pack) load(threads int) (loadRequest, error) {
	dir := pk.Dir
	if !path.IsAbs(dir) || path.Clean(dir) != dir || dir == "/" {
		return loadRequest{}, fmt.Errorf("%w: the pack directory is not a clean absolute path", ErrBadRequest)
	}
	join := func(name string) (string, error) {
		if name == "" || strings.HasPrefix(name, "/") {
			return "", fmt.Errorf("%w: a pack file name is empty or absolute", ErrBadRequest)
		}
		for _, seg := range strings.Split(name, "/") {
			if seg == "" || seg == "." || seg == ".." {
				return "", fmt.Errorf("%w: a pack file name is not a plain relative name", ErrBadRequest)
			}
		}
		return dir + "/" + name, nil
	}
	if pk.Vits != "" {
		model, err := join(pk.Vits)
		if err != nil {
			return loadRequest{}, err
		}
		return loadRequest{Type: "load", Vits: model, Threads: threads}, nil
	}
	req := loadRequest{Type: "load", Voices: &loadVoices{}, Threads: threads}
	var err error
	if req.Model, err = join(pk.Model); err != nil {
		return loadRequest{}, err
	}
	if req.Voices.Female, err = join(pk.Female); err != nil {
		return loadRequest{}, err
	}
	if req.Voices.Male, err = join(pk.Male); err != nil {
		return loadRequest{}, err
	}
	if pk.Dict != "" {
		if req.Dict, err = join(pk.Dict); err != nil {
			return loadRequest{}, err
		}
	}
	return req, nil
}

// dictLoad is the pack's dictionary-only load request: what an njd needs
// when no sidecar runs, without the model (B1: a load with only dict loads
// the dictionary alone). Its paths are checked as load checks them.
func (pk Pack) dictLoad() (loadRequest, error) {
	if pk.Dict == "" {
		return loadRequest{}, fmt.Errorf("%w: the pack has no dictionary", ErrBadRequest)
	}
	full, err := pk.load(0)
	if err != nil {
		return loadRequest{}, err
	}
	return loadRequest{Type: "load", Dict: full.Dict}, nil
}

// loads is what a request may load: the full pack, and for an njd the
// dictionary alone, which is enough when no model is loaded.
type loads struct {
	full loadRequest
	dict *loadRequest
	// bare: the request needs nothing loaded (Piper's phonemize). The running
	// sidecar answers it whatever it has loaded; one is started without a
	// load, so a Piper cache hit never brings the model back.
	bare bool
	// voice is a Piper pack's id (else its model's path).
	voice string
}

// slotKey is the slot a load runs in: one per language, and one per Piper
// voice (each its own pack, by id: a new version of it reloads the same
// slot), so two voices of a language do not take turns replacing each
// other's model in one process.
func (ls loads) slotKey(lang string) string {
	if ls.full.Vits != "" {
		if ls.voice != "" {
			return lang + "\x00" + ls.voice
		}
		return lang + "\x00" + ls.full.Vits
	}
	return lang
}

// Options are the manager's settings (internal/config's Speech).
type Options struct {
	// Path is the sidecar binary (QINQIN_SPEECH_ENGINE).
	Path string
	// ORTDylib is ORT_DYLIB_PATH as the operator set it ("" = the default).
	ORTDylib string
	// Threads is the load's threads (1..8; 0 = DefaultThreads).
	Threads int
	// Idle is how long a sidecar may stay unused before it is unloaded and
	// stopped (0 = DefaultIdle).
	Idle time.Duration
	// Timeout bounds one request, the start's load included (0 =
	// DefaultTimeout).
	Timeout time.Duration
	// Logf logs codes and counts (nil: nothing is logged).
	Logf func(format string, a ...any)
}

// Manager runs the sidecars, one per language (one per voice for Piper
// packs). Its methods are safe for concurrent use; requests to one sidecar
// are serialized.
type Manager struct {
	st  Status
	opt Options

	mu      sync.Mutex
	closed  bool
	closing chan struct{}
	slots   map[string]*slot
	wg      sync.WaitGroup // request and idle goroutines
}

// slot is one language's sidecar (one Piper voice's).
type slot struct {
	lang string
	// sem serializes the use of the sidecar: requests, the start and the
	// idle stop hold it.
	sem chan struct{}
	// p is the running sidecar (guarded by Manager.mu, changed only while
	// sem is held).
	p *proc
	// idle is the idle timer (guarded by Manager.mu).
	idle *time.Timer
	// loaded (the loaded request's key), model (whether that load has the
	// model) and lastUse are guarded by sem.
	loaded  string
	model   bool
	lastUse time.Time
}

// NewManager makes the manager for the engine Detect found. It starts
// nothing: a sidecar starts on the first request for its language.
func NewManager(st Status, opt Options) *Manager {
	if opt.Threads < 1 || opt.Threads > 8 {
		opt.Threads = DefaultThreads
	}
	if opt.Idle <= 0 {
		opt.Idle = DefaultIdle
	}
	if opt.Timeout <= 0 {
		opt.Timeout = DefaultTimeout
	}
	if opt.Logf == nil {
		opt.Logf = func(string, ...any) {}
	}
	return &Manager{st: st, opt: opt, closing: make(chan struct{}), slots: map[string]*slot{}}
}

// Status is what Detect found.
func (m *Manager) Status() Status { return m.st }

// Available reports whether requests can be served at all.
func (m *Manager) Available() bool { return m != nil && m.st.Available }

// Running reports whether lang's sidecar is running (Server admin →
// Speech: running or idle).
func (m *Manager) Running(lang string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.slots {
		if s.lang == lang && s.p != nil && !s.p.exited() {
			return true
		}
	}
	return false
}

// Samples is a synthesis: the float32 samples and how many are not finite.
type Samples struct {
	Values    []float32
	NonFinite int
}

// Synth synthesizes the token ids with voice (female or male) at speed on
// lang's sidecar, starting it with pk when needed.
func (m *Manager) Synth(ctx context.Context, lang string, pk Pack, voice string, ids []int, speed float64) (Samples, error) {
	if voice != pack.VoiceFemale && voice != pack.VoiceMale {
		return Samples{}, fmt.Errorf("%w: voice is female or male", ErrBadRequest)
	}
	if pk.Vits != "" {
		return Samples{}, fmt.Errorf("%w: a Piper pack takes SynthVITS", ErrBadRequest)
	}
	if len(ids) < 2 || len(ids) > 512 {
		return Samples{}, fmt.Errorf("%w: 2 to 512 ids", ErrBadRequest)
	}
	for _, id := range ids {
		if id < 0 || id > 255 {
			return Samples{}, fmt.Errorf("%w: an id outside 0..255", ErrBadRequest)
		}
	}
	if !(speed >= 0.5 && speed <= 2) {
		return Samples{}, fmt.Errorf("%w: speed outside 0.5..2", ErrBadRequest)
	}
	full, err := pk.load(m.opt.Threads)
	if err != nil {
		return Samples{}, err
	}
	a, payload, err := m.call(ctx, lang, loads{full: full}, synthRequest{Type: "synth", Voice: voice, IDs: ids, Speed: speed}, "samples")
	if err != nil {
		return Samples{}, err
	}
	values, err := float32s(payload, a.Samples)
	if err != nil {
		// call checked the frame; a mismatch here is the sidecar's fault.
		return Samples{}, fmt.Errorf("%w: %v", ErrFailed, err)
	}
	return Samples{Values: values, NonFinite: a.NonFinite}, nil
}

// NJD analyses text with the pack's dictionary (Japanese) and returns the
// NJD lines. A sidecar that runs with the pack loaded answers it; when none
// runs, or the running one has no model loaded, the sidecar loads the
// dictionary alone (a cache hit needs no synthesis, so the model stays out
// of memory), and the first synthesis loads the full pack.
func (m *Manager) NJD(ctx context.Context, lang string, pk Pack, text string) ([]string, error) {
	if pk.Dict == "" {
		return nil, fmt.Errorf("%w: the pack has no dictionary", ErrBadRequest)
	}
	if len(text) < 1 || len(text) > 1024 {
		return nil, fmt.Errorf("%w: the text is 1 to 1024 bytes", ErrBadRequest)
	}
	full, err := pk.load(m.opt.Threads)
	if err != nil {
		return nil, err
	}
	dict, err := pk.dictLoad()
	if err != nil {
		return nil, err
	}
	a, _, err := m.call(ctx, lang, loads{full: full, dict: &dict}, njdRequest{Type: "njd", Text: text}, "njd")
	if err != nil {
		return nil, err
	}
	return a.Lines, nil
}

// result is one request's outcome, handed from the goroutine that holds the
// sidecar to the caller.
type result struct {
	a       answer
	payload []byte
	err     error
}

// call runs one request on lang's sidecar. The caller's ctx bounds the wait
// for the sidecar and the caller's own wait; once a request is written it
// runs to its answer or the timeout in the background, so the stream never
// loses step with the requests.
func (m *Manager) call(ctx context.Context, lang string, load loads, req any, want string) (answer, []byte, error) {
	if !m.Available() {
		return answer{}, nil, ErrUnavailable
	}
	if !language.MatchString(lang) {
		return answer{}, nil, fmt.Errorf("%w: not a language code", ErrBadRequest)
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return answer{}, nil, ErrClosed
	}
	key := load.slotKey(lang)
	s := m.slots[key]
	if s == nil {
		s = &slot{lang: lang, sem: make(chan struct{}, 1)}
		m.slots[key] = s
	}
	m.wg.Add(1)
	m.mu.Unlock()

	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		m.wg.Done()
		return answer{}, nil, ctx.Err()
	case <-m.closing:
		m.wg.Done()
		return answer{}, nil, ErrClosed
	}
	done := make(chan result, 1)
	go func() {
		defer m.wg.Done()
		defer func() { <-s.sem }()
		a, payload, err := m.serve(s, load, req, want)
		done <- result{a, payload, err}
	}()
	select {
	case r := <-done:
		return r.a, r.payload, r.err
	case <-ctx.Done():
		return answer{}, nil, ctx.Err()
	}
}

// serve runs one request while holding s.sem: it starts (or reloads) the
// sidecar when needed, sends the request and checks the answer's type.
func (m *Manager) serve(s *slot, load loads, req any, want string) (answer, []byte, error) {
	p, err := m.ensure(s, load)
	if err != nil {
		return answer{}, nil, err
	}
	a, payload, err := p.roundTrip(req, m.opt.Timeout)
	if err == nil && a.Type != want && a.Type != "error" {
		err = fmt.Errorf("%w: a %q answer to a %s request", errProtocol, a.Type, want)
	}
	if err != nil {
		m.drop(s, p, err)
		return answer{}, nil, fmt.Errorf("%w: %s", ErrFailed, failureCode(err))
	}
	s.lastUse = time.Now()
	m.armIdle(s)
	if a.Type == "error" {
		return answer{}, nil, m.refused(s, a)
	}
	return a, payload, nil
}

// ensure returns s's running sidecar with what the request needs loaded: a
// sidecar that ended since the last request is reaped, a missing one
// started, a changed pack loaded again (a load replaces the loaded model
// and dictionary). An njd is answered by the full pack or by its dictionary
// alone; when it must load and no model is loaded (no sidecar, or one with
// only a dictionary), it loads the dictionary alone, so a Japanese cache hit
// never brings the model back. A synthesis always needs the full pack.
func (m *Manager) ensure(s *slot, ls loads) (*proc, error) {
	m.mu.Lock()
	p := s.p
	m.mu.Unlock()
	if p != nil && p.exited() {
		m.drop(s, p, errCrashed)
		p = nil
	}
	if ls.bare && p != nil {
		return p, nil
	}
	if p != nil && p.pack != ls.full.files() {
		// It holds another pack's files: a sidecar with this pack's
		// replaces it.
		p.stop(m.opt.Timeout)
		m.forget(s, p)
		m.logExit(s, p, "reload")
		p = nil
	}
	if p != nil && (s.loaded == ls.full.key() || (ls.dict != nil && s.loaded == ls.dict.key())) {
		return p, nil
	}
	load, model := ls.full, true
	if ls.dict != nil && (p == nil || !s.model) {
		load, model = *ls.dict, false
	}
	if p == nil {
		var err error
		if p, err = m.start(s, ls.full); err != nil {
			return nil, err
		}
	}
	if ls.bare {
		return p, nil
	}
	sent, err := p.local(load)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	a, _, err := p.roundTrip(sent, m.opt.Timeout)
	if err == nil && a.Type != "loaded" && a.Type != "error" {
		err = fmt.Errorf("%w: a %q answer to a load", errProtocol, a.Type)
	}
	if err != nil {
		m.drop(s, p, err)
		return nil, fmt.Errorf("%w: %s", ErrFailed, failureCode(err))
	}
	if a.Type == "error" {
		// A failed load leaves nothing loaded: stop this sidecar, so the next
		// request starts clean.
		e := m.refused(s, a)
		m.drop(s, p, errKilled)
		return nil, e
	}
	s.loaded, s.model = load.key(), model
	what := "its model"
	if !model {
		what = "its dictionary alone"
	}
	m.opt.Logf("speech: %s engine loaded %s in %d ms", s.lang, what, time.Since(start).Milliseconds())
	return p, nil
}

// start starts s's sidecar with the files of full (refused once the
// manager is closed). The files are opened and the process started outside
// m.mu (a send to the helper launcher may wait); one that started as the
// manager closed is killed here.
func (m *Manager) start(s *slot, full loadRequest) (*proc, error) {
	m.mu.Lock()
	closed := m.closed
	m.mu.Unlock()
	if closed {
		return nil, ErrClosed
	}
	pf, err := openPack(full, helperproc.Through(Tool))
	if err != nil {
		// What the sidecar would answer to a load of a missing file.
		m.opt.Logf("speech: %s engine not started: its pack files cannot be opened or shared with the helpers' user", s.lang)
		return nil, &EngineError{Code: "load_failed"}
	}
	p, err := startProc(m.opt.Path, m.opt.ORTDylib, pf)
	pf.close()
	if err != nil {
		m.opt.Logf("speech: %s engine did not start", s.lang)
		return nil, fmt.Errorf("%w: start", ErrFailed)
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		p.kill()
		p.reap()
		return nil, ErrClosed
	}
	s.p = p
	s.loaded, s.model = "", false
	m.mu.Unlock()
	m.opt.Logf("speech: %s engine started", s.lang)
	return p, nil
}

// refused turns an error frame into an *EngineError (and logs its code).
func (m *Manager) refused(s *slot, a answer) error {
	code := a.Error
	if !errorCode.MatchString(code) {
		code = "unknown"
	}
	m.opt.Logf("speech: %s engine refused a request: %s", s.lang, code)
	return &EngineError{Code: code}
}

// drop kills and reaps s's sidecar p after why (a failure, a crash seen
// between requests, or a refused load) and logs how it ended.
func (m *Manager) drop(s *slot, p *proc, why error) {
	p.kill()
	p.reap()
	m.forget(s, p)
	m.logExit(s, p, failureCode(why))
}

// forget clears s's sidecar if it is still p.
func (m *Manager) forget(s *slot, p *proc) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s.p == p {
		s.p = nil
		s.loaded, s.model = "", false
		if s.idle != nil {
			s.idle.Stop()
			s.idle = nil
		}
	}
}

// logExit logs how a sidecar ended: the reason code, its exit status and
// its stderr's line count (never the lines).
func (m *Manager) logExit(s *slot, p *proc, reason string) {
	_, lines := p.stderr.counts()
	m.opt.Logf("speech: %s engine stopped (%s, exit status %d, %d stderr lines)", s.lang, reason, p.exitCode(), lines)
}

// failureCode is the short reason of a failure, for errors and logs.
func failureCode(err error) string {
	switch {
	case errors.Is(err, errTimeout):
		return "timeout"
	case errors.Is(err, errProtocol):
		return "protocol"
	case errors.Is(err, errKilled):
		return "stopped"
	case errors.Is(err, errCrashed):
		return "crash"
	default:
		return "io"
	}
}

// armIdle (re)starts s's idle timer.
func (m *Manager) armIdle(s *slot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || s.p == nil {
		return
	}
	if s.idle != nil {
		s.idle.Stop()
	}
	s.idle = time.AfterFunc(m.opt.Idle, func() { m.idleStop(s) })
}

// idleStop stops s's sidecar when it has been unused for Idle: unload,
// close stdin, wait 2 s, kill. A request that came in meanwhile re-arms the
// timer instead.
func (m *Manager) idleStop(s *slot) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.wg.Add(1)
	m.mu.Unlock()
	defer m.wg.Done()
	select {
	case s.sem <- struct{}{}:
	case <-m.closing:
		return
	}
	defer func() { <-s.sem }()
	m.mu.Lock()
	p := s.p
	m.mu.Unlock()
	if p == nil {
		return
	}
	if rest := m.opt.Idle - time.Since(s.lastUse); rest > 0 {
		m.mu.Lock()
		if !m.closed && s.p == p {
			s.idle = time.AfterFunc(rest, func() { m.idleStop(s) })
		}
		m.mu.Unlock()
		return
	}
	p.stop(m.opt.Timeout)
	m.forget(s, p)
	m.logExit(s, p, "idle")
}

// Shutdown kills every sidecar and waits until they are reaped and every
// request has returned, or ctx ends (its error then). After it, requests
// fail with ErrClosed and nothing starts again.
func (m *Manager) Shutdown(ctx context.Context) error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	var procs []*proc
	if !m.closed {
		m.closed = true
		close(m.closing)
	}
	for _, s := range m.slots {
		if s.idle != nil {
			s.idle.Stop()
			s.idle = nil
		}
		if s.p != nil {
			procs = append(procs, s.p)
		}
	}
	m.mu.Unlock()
	for _, p := range procs {
		p.kill()
	}
	for _, p := range procs {
		select {
		case <-p.done:
			p.closeFiles()
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	idle := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(idle)
	}()
	select {
	case <-idle:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
