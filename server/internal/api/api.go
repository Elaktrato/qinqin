// Package api exposes the qinqin HTTP API on a stdlib ServeMux.
package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/aispeech"
	"qinqin/internal/auth"
	"qinqin/internal/datapkg"
	"qinqin/internal/doctor"
	"qinqin/internal/groups"
	"qinqin/internal/inactivity"
	"qinqin/internal/journal"
	"qinqin/internal/library/feeds"
	"qinqin/internal/library/sources"
	"qinqin/internal/mail"
	"qinqin/internal/maintenance"
	"qinqin/internal/pack"
	"qinqin/internal/periodic"
	"qinqin/internal/reqmemo"
	"qinqin/internal/secheaders"
	"qinqin/internal/secretbox"
	"qinqin/internal/update"
)

// server carries the shared database handle and data directory for all
// route handlers.
type server struct {
	// cspReports logs the browsers' CSP violation reports (#326).
	cspReports *secheaders.Reports
	// clientErrors counts each account's client error reports (#490); clientErrorLog writes their lines.
	clientErrors hourlyUse
	// problemReports counts each account's problem reports (docs/contracts/problem-reports/).
	problemReports hourlyUse
	clientErrorLog func(format string, args ...any)
	// publicURL is QINQIN_PUBLIC_URL (normalised; "" when unset): the
	// passkeys' relying party before the mail settings' address (#156).
	publicURL string
	// common is the installed common-password list (#316,
	// QINQIN_COMMON_PASSWORDS_FILE); nil: none, the rule is skipped.
	common *auth.CommonPasswords
	// speech is the cache of AI voice clips (#301).
	speech *aispeech.Store
	// segments counts each user's segmentations in flight.
	segments perUserSlots

	db      *sql.DB
	dataDir string
	sources []sources.Source
	ai      *ai.Service // nil: AI is off (status reads "no_secret")
	ocr     journal.OCR // nil: offline reading is not installed

	// langMu serializes workspace creation that may register a language
	// with admin language removal.
	langMu sync.Mutex

	sweepCtx   context.Context
	sweepEvery time.Duration
	// inactivityEvery: the inactive account policy's run (#341, WithInactivity).
	inactivityEvery    time.Duration
	healthRefreshEvery time.Duration // the slow health checks' background refresh (0: none)
	// warmCourses: fill every course once in the background at start (WithCourseWarmUp).
	warmCourses bool

	forwardedOnce sync.Once       // logs the first honoured X-Forwarded-For
	untrustedOnce sync.Once       // logs the first ignored one from a private peer while none is trusted
	trusted       []netip.Prefix  // proxies whose X-Forwarded-For is believed; nil: DefaultTrustedProxies
	extOrigins    map[string]bool // add-on origins CORS allows (cors.go); nil: DefaultExtensionOrigins
	appOrigins    map[string]bool // the Android app's bundled web app origins (appcors.go); nil: DefaultAppOrigins

	authPolicy  *AuthPolicy       // nil: DefaultAuthPolicy
	limits      *authLimits       // sign-in throttling state, built by New
	hash        hashers           // password hashing entry points (tests swap them)
	mfa         *auth.MFA         // TOTP secrets and recovery codes (always set; no sealer = unavailable)
	tokenPolicy *auth.TokenPolicy // nil: auth.DefaultTokenPolicy
	sealCur     *secretbox.Sealer
	sealPrev    *secretbox.Sealer
	mail        *mail.Service // nil: mail is not configured and cannot be
	users       *auth.Users   // admin changes of the users table (last-admin rule, deletion)

	tickets *ticketStore // single-use download tickets (personal export, admin backup)

	restores *restoreStore    // staged restores of personal backups
	packages *datapkg.Builder // nil: no data packages (pack changes kick nothing)
	bg       context.Context  // lives as long as the server; background jobs run under it
	bgGroup  *Jobs            // the background goroutines (WithBackgroundGroup); nil: not counted
	build    Build            // version, commit and date of this binary (WithBuild)
	updates  *update.Checker  // nil: no release check (WithUpdateChecker)
	push     *pushSetup       // nil: the defaults (WithPush)
	// maint is the maintenance switch and its writes in flight (#340); set by
	// newServer from maintForced (WithMaintenance).
	maint       *maintState
	maintForced *maintenance.Forced

	// The areas (#417): each owns its handlers, its routes and the state
	// only it uses.
	authArea   *authAPI
	adminArea  *adminAPI
	socialArea *socialAPI
	studyArea  *studyAPI
	dictArea   *dictAPI
	fetchArea  *adminFetchAPI
	speechArea *speechAPI

	// test holds the test-only hooks (#417); production leaves it zero.
	test testHooks
}

// testHooks are the seams the tests set through the With* options of
// export_test.go. Every field's zero value is production's behaviour.
type testHooks struct {
	// segmentHook runs inside POST /api/segment once its slot is taken.
	segmentHook func()
	// aiSlotHook runs inside runAI when the user's AI slot is taken
	// ("acquired", before the provider call) and just before it is released
	// ("releasing").
	aiSlotHook func(kind, phase string)
	// avatarHook runs in POST /api/account/avatar between the decode and
	// the store.
	avatarHook func()
	clock      func() time.Time // nil: time.Now
	importDone chan string      // receives a stage token when its import job ends
	// firstSeedDone runs when a first-start seed started from Setup ends.
	firstSeedDone func()
	importPack    func(context.Context, *sql.DB, pack.Pack) (string, error) // nil: packs.Import
	// streamEvents writes the legacy GET /api/events array; nil: events.StreamSince.
	streamEvents func(ctx context.Context, w io.Writer, db *sql.DB, user int64, since time.Time, ws *int64) error
	stageDone    chan int64 // receives a user id when a restore stage finishes validating or restoring
	exportCap    int64      // largest export in bytes; 0: backup.MaxUpload
	restoreCap   int64      // restore upload cap in bytes; 0: backup.MaxUpload
	// routes and social are routes a test adds and the ones of them to guard
	// as social (#329).
	routes      []route
	social      map[string]bool
	storageDone chan struct{} // receives once per finished storage scan
	// readNextBudget is how long one read-next request counts; 0: readnext.DefaultBudget.
	readNextBudget time.Duration
	healthDone     chan string // receives a repair's name when it ends
	// healthDial replaces the post-quantum check's connection to the public
	// address; nil: the network guard's dialer.
	healthDial func(ctx context.Context, network, addr string) (net.Conn, error)
	fetchDone  chan string // receives a recipe id when its fetch job has ended (Available to install)
}

// Jobs is the group of a server's background goroutines (the stage
// sweeper, staged pack imports, restore validations and restores), so serve
// can wait for them before it closes the database (#170). Once Wait has
// begun, no new job starts: a handler still running after a forced close
// cannot add work nobody waits for. The zero value is ready to use.
type Jobs struct {
	mu     sync.Mutex
	wg     sync.WaitGroup
	closed bool
}

// start runs fn in its own goroutine, counted, unless the group is closed.
func (j *Jobs) start(fn func()) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed {
		return false
	}
	j.wg.Add(1)
	go func() {
		defer j.wg.Done()
		periodic.Recover("background job", log.Printf, fn)
	}()
	return true
}

// Wait closes the group to new jobs and waits for the running ones.
func (j *Jobs) Wait() {
	j.mu.Lock()
	j.closed = true
	j.mu.Unlock()
	j.wg.Wait()
}

// WithBackgroundGroup runs every background goroutine of the server in jobs.
func WithBackgroundGroup(jobs *Jobs) Option { return func(s *server) { s.bgGroup = jobs } }

// WithInactivity runs the inactive account policy (#341) every `every` in
// the background (with WithStageSweeper's context); 0 never runs it.
func WithInactivity(every time.Duration) Option {
	return func(s *server) { s.inactivityEvery = every }
}

// WithCourseWarmUp fills every installed course once in the background when the server starts (with
// WithStageSweeper's context), so the first Home after a start shows its course at once.
func WithCourseWarmUp() Option { return func(s *server) { s.warmCourses = true } }

// WithHealthRefresh refreshes the kept findings of the slow health checks
// (handlers_admin_health.go) in the background, looking every `every` (with
// WithStageSweeper's context), so the Health page seldom waits for them;
// 0 never refreshes them.
func WithHealthRefresh(every time.Duration) Option {
	return func(s *server) { s.healthRefreshEvery = every }
}

// goBackground runs fn in its own goroutine, in the background group when
// there is one; a closed group (shutdown) refuses it (false).
func (s *server) goBackground(fn func()) bool {
	if s.bgGroup == nil {
		go func() { periodic.Recover("background job", log.Printf, fn) }()
		return true
	}
	if !s.bgGroup.start(fn) {
		log.Printf("background job refused: the server is shutting down")
		return false
	}
	return true
}

// Option configures optional parts of the server.
type Option func(*server)

// WithAI mounts the AI service the /api/ai routes use; without it they
// report AI as disabled.
func WithAI(svc *ai.Service) Option { return func(s *server) { s.ai = svc } }

// WithSecrets hands the sealers derived from QINQIN_SECRET (and the
// previous one, for rotation) to the two-factor store. Without a current
// sealer an authenticator cannot be enrolled or verified.
func WithSecrets(current, previous *secretbox.Sealer) Option {
	return func(s *server) { s.sealCur, s.sealPrev = current, previous }
}

// WithTokenPolicy sets the personal access token lifetime (#328): the
// default of a request that names none and the longest allowed. An invalid
// policy is ignored (the default policy applies).
func WithTokenPolicy(p auth.TokenPolicy) Option {
	return func(s *server) {
		if p.Valid() == nil {
			s.tokenPolicy = &p
		}
	}
}

// tokenLifetime is the server's token policy.
func (s *server) tokenLifetime() auth.TokenPolicy {
	if s.tokenPolicy != nil {
		return *s.tokenPolicy
	}
	return auth.DefaultTokenPolicy
}

// WithDoctorSettings hands the health checks (the health page, the
// dashboard's Health section) the configuration values they read
// (QINQIN_SECRET, QINQIN_SECRET_PREVIOUS, QINQIN_PUBLIC_URL,
// QINQIN_SMTP_ALLOW_PRIVATE as set); without it they see none set.
func WithDoctorSettings(set doctor.Settings) Option {
	return func(s *server) { s.adminArea.doctorSet = set }
}

// WithPublicURL sets the canonical public address (QINQIN_PUBLIC_URL,
// already normalised by mail.NormalisePublicURL); passkeys bind to it.
func WithPublicURL(u string) Option { return func(s *server) { s.publicURL = u } }

// WithCommonPasswords installs the common-password list of the password
// policy (#316); without it the notCommon rule is skipped.
func WithCommonPasswords(c *auth.CommonPasswords) Option { return func(s *server) { s.common = c } }

// WithMail mounts the mail service (SMTP settings, queue); without it every
// mail-dependent feature is hidden.
func WithMail(svc *mail.Service) Option { return func(s *server) { s.mail = svc } }

// WithOCR mounts the offline reader the transcribe route and the
// capabilities use; without it offline reading is unavailable.
func WithOCR(o journal.OCR) Option { return func(s *server) { s.ocr = o } }

// WithPackages mounts the data package builder: pack installs and
// uninstalls kick the packages they affect, and the package routes read its
// registry.
func WithPackages(b *datapkg.Builder) Option { return func(s *server) { s.packages = b } }

// packChanged kicks the data packages of a changed pack (no-op without
// WithPackages); it is the packs.WithOnChange hook.
func (s *server) packChanged(typ, packID, language string) {
	if s.packages != nil {
		s.packages.PackChanged(typ, packID, language)
	}
}

// New returns the root HTTP handler with all qinqin routes mounted.
// Uploaded packs are stored under dataDir/packs/. Domain routes are
// added to the mux by later tasks, all sharing sqlDB. srcs are the
// public-domain text sources the library can search and import from.
func New(sqlDB *sql.DB, dataDir string, srcs []sources.Source, opts ...Option) http.Handler {
	return newServer(sqlDB, dataDir, srcs, opts...).handler()
}

// newServer builds the server state New and the in-package tests share.
func newServer(sqlDB *sql.DB, dataDir string, srcs []sources.Source, opts ...Option) *server {
	s := &server{db: sqlDB, dataDir: dataDir, sources: srcs, hash: defaultHashers()}
	s.authArea = &authAPI{server: s}
	s.adminArea = &adminAPI{server: s}
	s.socialArea = &socialAPI{server: s}
	s.studyArea = &studyAPI{server: s}
	s.studyArea.feeds = feeds.NewCache(s.now)
	s.dictArea = &dictAPI{server: s}
	s.fetchArea = &adminFetchAPI{server: s}
	s.speechArea = &speechAPI{server: s}
	s.cspReports = &secheaders.Reports{Now: time.Now, Logf: log.Printf}
	s.clientErrorLog = log.Printf
	for _, o := range opts {
		o(s)
	}
	policy := DefaultAuthPolicy()
	if s.authPolicy != nil {
		policy = *s.authPolicy
	}
	s.limits = newAuthLimits(policy)
	s.users = auth.NewUsers(sqlDB)
	s.tickets = newTicketStore()
	s.adminArea.backups = newBackupState()
	s.restores = newRestoreStore()
	s.bg = context.Background()
	if s.sweepCtx != nil {
		s.bg = s.sweepCtx
	}
	s.mfa = &auth.MFA{DB: sqlDB, Current: s.sealCur, Previous: s.sealPrev}
	s.speech = &aispeech.Store{DB: sqlDB, DataDir: dataDir}
	s.speechArea.initSpeech() // the natural voice, after WithSpeechEngine, WithSecrets and WithSpeechCache
	s.adminArea.initOffsite()
	s.initMaintenance()
	auth.Warm() // the first unknown-user login must cost one argon2 run, like the rest
	if s.sweepCtx != nil && s.sweepEvery > 0 {
		s.goBackground(s.runStageSweeper)
	}
	if s.sweepCtx != nil {
		s.goBackground(s.drainSearchIndex)
		s.adminArea.settleRunningUpdate() // #380: an update still under way at this start
	}
	if s.sweepCtx != nil && s.warmCourses {
		s.goBackground(func() { s.studyArea.courses.Warm(s.bg, sqlDB) })
	}
	if s.sweepCtx != nil && s.healthRefreshEvery > 0 {
		s.goBackground(s.adminArea.runHealthRefresh)
	}
	if s.sweepCtx != nil && s.inactivityEvery > 0 {
		// Maintenance mode (#340) pauses it, like the reminders and the
		// announcement mails.
		job := &inactivity.Runner{DB: sqlDB, Users: s.users, DataDir: dataDir, Mail: s.mail, Every: s.inactivityEvery, Logf: log.Printf, Paused: s.maint.sw.Active}
		s.goBackground(func() { job.Run(s.bg) })
	}
	return s
}

// handler mounts routes() on a fresh mux, each behind the access token
// gate (a pass-through for every request without an access token). It is
// the only place routes are registered (a static test fails on any other
// mux registration).
func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	rules := map[string]tokenRule{}
	for _, rt := range s.routes() {
		// The route's declared access (#417), innermost: it runs where each
		// handler ran its own gate call, inside every layer below.
		rt.handler = s.withRevokeHook(s.enforceAccess(rt))
		if k, ok := gatedRoutes[rt.pattern]; ok {
			rt.handler = s.gatePermission(k, rt.handler) // #319: inside the token gate, so tokens are gated too
		}
		if _, ok := socialRoutes[rt.pattern]; ok || s.test.social[rt.pattern] {
			rt.handler = s.guardSocial(rt.pattern, rt.handler) // #329: every social answer made the interaction check
		}
		rt.handler = s.dictionaryViewer(rt.handler)
		// Maintenance (#340) first: a refused write runs nothing of its handler.
		rt.handler = s.maintenanceGate(rt.pattern, rt.handler)
		mux.HandleFunc(rt.pattern, s.tokenGate(rt))
		rules[rt.pattern] = rt.token
	}
	return recoverPanics(withRequestMemo(s.cookieGate(s.cors(mux, rules, codedUnmatched(mux)))))
}

// withRequestMemo gives every request its own reqmemo: data a request reads
// over and over (the permission defaults) is read once per request (#586).
func withRequestMemo(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(reqmemo.With(r.Context())))
	})
}

// withRevokeHook lets every credential revocation a request causes also drop
// the user's passkey ceremonies and confirmations held in memory (#156). It
// wraps each route's handler.
func (s *server) withRevokeHook(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next(w, r.WithContext(auth.WithRevokeHook(r.Context(), s.dropInMemoryProofs)))
	}
}

// dropInMemoryProofs forgets a user's passkey ceremonies and confirmations
// (#156) and provider sign-ins, handoffs and confirmations (#337), but those
// of the session a revocation spares.
func (s *server) dropInMemoryProofs(userID, exceptSessionID int64) {
	s.authArea.ceremonies.dropUserExcept(userID, exceptSessionID)
	s.authArea.oidcFlows.dropUserExcept(userID, exceptSessionID)
}

// dictionaryViewer puts the caller on the request, resolved on first use,
// so the lexicon, lookup and frequency reads see the dictionaries in their
// scope (#318) and a caller without a full session no local pack
// (pack.LocalCondition; docs/contracts/yomitan/README.md).
func (s *server) dictionaryViewer(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := r
		next(w, r.WithContext(pack.WithViewer(r.Context(), func() *pack.Viewer {
			u := s.optionalUser(req)
			if u == nil {
				return nil
			}
			v := &pack.Viewer{UserID: u.ID}
			ms, err := groups.ActiveMemberships(req.Context(), s.db, u.ID)
			if err != nil {
				return v // no group dictionary rather than an error
			}
			for _, m := range ms {
				v.Groups = append(v.Groups, m.GroupID)
			}
			return v
		})))
	}
}

// access is the route's declared policy: the router enforces it before the
// handler runs (enforceAccess, access.go), and the route walk in
// gate_test.go checks the answers.
type access string

const (
	accPublic access = "public" // no session needed; a restricted session is treated as anonymous
	accUser   access = "user"   // requireUser: a full session
	accAdmin  access = "admin"  // requireAdmin: a full admin session
	// accAdminSignedIn is accAdmin for routes that tell an anonymous caller 401
	// (sign in) and a signed-in non-admin 403 forbidden: the AI custom endpoints
	// and the storage overview (#310), the user overview (#315).
	accAdminSignedIn access = "admin-signed-in"
	accSession       access = "session" // requirePrincipal with the restrictions listed in route.allow
	// accGroupAdmin is groupAdminPrincipal (#313): a full session (anonymous
	// 401, restricted 403), then a group admin of the group in the path. Not
	// in the group: 404 not_found, as for an unknown group; a member who is
	// not a group admin: 403 forbidden.
	accGroupAdmin access = "group-admin"
)

// route is one mounted pattern, its handler and its declared policy.
type route struct {
	pattern string
	handler http.HandlerFunc
	access  access
	allow   []string  // accSession: the restrictions the handler accepts
	token   tokenRule // access tokens: noTok (the zero value) refuses them (tokengate.go)
	own     ownership // whose data the route reaches and how it is found (docs/contracts/auth/permissions.json)
}

// ownership is the scope a route enforces on whose data it reaches: the
// third column of the permission table (docs/contracts/auth/permissions.json,
// walked by authz_matrix_test.go with a second user whose objects are real).
// Another user's object or workspace answers 404, exactly like an unknown
// id, never 403: a 403 would confirm the id exists.
type ownership string

const (
	// ownServer: shared server data or a sign-in flow; it reads and writes no
	// user's own data (dictionaries, packs, reference lists, sign-in).
	ownServer ownership = "server"
	// ownSelf: the caller's own account or data, found from the session,
	// never from an id in the request.
	ownSelf ownership = "self"
	// ownObject: an object named by an id in the path that must be the
	// caller's; another user's answers 404.
	ownObject ownership = "object"
	// ownWorkspace: the caller's data in a workspace named in the query or
	// the body; another user's workspace answers 404.
	ownWorkspace ownership = "workspace"
	// ownTicket: the request carries its own single-use credential (a
	// download ticket in the path, a reset, invite or unsubscribe token); it
	// is not tied to a session.
	ownTicket ownership = "ticket"
	// ownShared: another user's object that any signed-in user may see by
	// design (profile pictures).
	ownShared ownership = "shared"
	// ownAdmin: server settings or any user's account; administrators only.
	ownAdmin ownership = "admin"
	// ownGroup: a group named by {id} in the path that the caller must be in
	// (#313); not in it answers 404, exactly like an unknown group. With
	// access user the route serves its members (and, where it says so, people
	// asked to join); with access group-admin its group admins.
	ownGroup ownership = "group"
)

// routes is the whole route table.
func (s *server) routes() []route {
	return slices.Concat(s.coreRoutes(), s.authArea.routes(), s.adminArea.routes(), s.socialArea.routes(), s.studyArea.routes(), s.dictArea.routes(), s.fetchArea.routes(), s.speechArea.routes(), s.test.routes)
}

// coreRoutes are the rows no area owns yet.
func (s *server) coreRoutes() []route {
	return []route{
		{"GET /healthz", handleHealthz, accPublic, nil, noTok, ownServer},
		{"GET /api/version", s.handleVersion, accPublic, nil, noTok, ownServer},
		// Content security policy violation reports (#326): browsers send
		// them without credentials; never cached, never CORS.
		{"POST /api/csp-report", s.handleCSPReport, accPublic, nil, noTok, ownServer},
		// #490: the web app's report of an uncaught error in the browser (docs/contracts/client-errors/): one
		// log line, rate-limited per account.
		{"POST /api/client-errors", s.handleClientError, accUser, nil, noTok, ownSelf},
		// Problem reports (docs/contracts/problem-reports/): a person's report and their own list; a reader key's
		// list and marks (access public: the handler checks the key, like the unsubscribe token).
		{"POST /api/problem-reports", s.handleSubmitProblemReport, accUser, nil, noTok, ownSelf},
		{"GET /api/problem-reports", s.handleOwnProblemReports, accUser, nil, noTok, ownSelf},
		{"GET /api/problem-reports/reader", s.handleReaderProblemReports, accPublic, nil, noTok, ownTicket},
		{"PATCH /api/problem-reports/reader/{id}", s.handleReaderPatchProblemReport, accPublic, nil, noTok, ownTicket},
		// #377: a bearer session of the web app moves to the HttpOnly cookie
		// (docs/contracts/auth/session-cookie.json).
		{"POST /api/auth/session/cookie", s.handleSessionCookie, accSession, []string{restrictionPasswordChange, restrictionMFAEnrollment, restrictionTerms}, noTok, ownSelf},
	}
}

// Request size limits: body caps of the bulk write routes (the largest
// bodies the API accepts) and the code-point caps on segmented text.
const (
	maxBatchBody = 4 << 20 // POST /api/events/batch
	maxPushBody  = 8 << 20 // POST /api/sync/push

	// Small JSON bodies. Every route that reads a body caps it, so an
	// oversized request is a 413 after at most the cap is read, never a
	// 30 MB read (or a 30 MB row served back on every list and pull).
	maxAuthBody      = 4 << 10  // POST /api/auth/login and /register: a username and a password
	maxWorkspaceBody = 16 << 10 // POST /api/workspaces and PUT /api/workspaces/{id}: a name and a settings patch
	maxEntryBody     = 64 << 10 // PUT /api/entries/{id}: one user's patch of an entry (written, readings, glosses)
	// maxRowValue caps one keyed row value, on PUT /api/rows/{key}, and
	// per item (keyed or typed) in a sync push. Real values are far
	// smaller: a card or deck row is under 2 KiB, a layout a few hundred
	// bytes; the lookup history (500 items) is the largest.
	maxRowValue = 256 << 10

	maxSegmentBody    = 256 << 10 // POST /api/segment body bytes
	maxSegmentRunes   = 5000      // POST /api/segment text code points
	maxSegmentAtRunes = 64        // GET /api/segment/at text code points (the client sends <= 16)
	maxLookupRunes    = 200       // GET /api/lookup text code points (a German word's clause, lookupWindow.ts)
)

// readBodyErr reads the whole request body, at most limit bytes, and
// leaves the error to the caller.
func readBodyErr(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, error) {
	return io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
}

// handleHealthz serves GET /healthz: the liveness check for load balancers and container health
// checks; always 200 with the text ok, no session needed.
func handleHealthz(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("ok"))
}

// writeJSON writes v as a JSON response body with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		// The error body is a constant: writeError itself goes through here.
		log.Printf("api: encode answer: %v", err)
		status, body = http.StatusInternalServerError, []byte(`{"error":"internal","message":"Internal server error."}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
