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
	"sync"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/aispeech"
	"qinqin/internal/auth"
	"qinqin/internal/courses"
	"qinqin/internal/datapkg"
	"qinqin/internal/doctor"
	"qinqin/internal/freq"
	"qinqin/internal/groups"
	"qinqin/internal/inactivity"
	"qinqin/internal/journal"
	"qinqin/internal/library/sources"
	"qinqin/internal/mail"
	"qinqin/internal/maintenance"
	"qinqin/internal/netguard"
	"qinqin/internal/offsite"
	"qinqin/internal/pack"
	"qinqin/internal/readnext"
	"qinqin/internal/secheaders"
	"qinqin/internal/secretbox"
	"qinqin/internal/update"
)

// server carries the shared database handle and data directory for all
// route handlers.
type server struct {
	// cspReports logs the browsers' CSP violation reports (#326).
	cspReports *secheaders.Reports
	// publicURL is QINQIN_PUBLIC_URL (normalised; "" when unset): the
	// passkeys' relying party before the mail settings' address (#156).
	publicURL string
	// common is the installed common-password list (#316,
	// QINQIN_COMMON_PASSWORDS_FILE); nil: none, the rule is skipped.
	common *auth.CommonPasswords
	// ceremonies holds the passkey ceremonies in flight (#156).
	ceremonies ceremonyStore
	// oidcFlows holds the provider sign-ins in flight, their handoffs and
	// provider confirmations (#337); oidcRuntimes the discovered providers;
	// oidcPolicy guards the provider client (QINQIN_OIDC_ALLOW_PRIVATE).
	oidcFlows      oidcStore
	oidcRuntimes   oidcCache
	oidcPolicy     netguard.GuardPolicy
	oidcClientOnce sync.Once
	oidcClient     *http.Client
	// speech is the cache of AI voice clips (#301).
	speech *aispeech.Store
	// segments counts each user's segmentations in flight.
	segments perUserSlots

	db        *sql.DB
	dataDir   string
	sources   []sources.Source
	ai        *ai.Service // nil: AI is off (status reads "no_secret")
	ocr       journal.OCR // nil: offline reading is not installed
	ocrUse    hourlyUse   // offline reads per user and hour
	uploadUse hourlyUse   // photo uploads per user and hour
	avatarUse hourlyUse   // profile picture uploads per user and hour

	imports perUserSlots // users with an import in flight (one each)

	// importPolicy is the network guard of the text import's URL fetch
	// (#69): private targets only with QINQIN_IMPORT_ALLOW_PRIVATE.
	importPolicy netguard.GuardPolicy

	// packMu serializes pack imports and uninstalls of every type, the
	// legacy per-type routes included.
	packMu sync.Mutex

	// langMu serializes workspace creation that may register a language
	// with admin language removal.
	langMu sync.Mutex

	stageOnce  sync.Once
	stageStore *stageStore
	sweepCtx   context.Context
	sweepEvery time.Duration
	// inactivityEvery: the inactive account policy's run (#341, WithInactivity).
	inactivityEvery time.Duration

	chars  charactersCache      // GET /api/characters payloads
	comps  componentsPayloads   // GET /api/components payloads
	shapes strokeShapesPayloads // GET /api/stroke-shapes payloads

	freqTop       freq.TopCache   // GET /api/frequency-packs/{id}/top: resolved starter decks per pack content
	freqTopBodies starterBodies   // and its answers per pack, size and lexicon version
	courses       courses.Cache   // GET /api/courses/{id}: the filled courses per input fingerprint
	readNext      readnext.Memory // POST /api/library/read-next: shared texts' tallies, one count at a time

	forwardedOnce sync.Once       // logs the first honoured X-Forwarded-For
	untrustedOnce sync.Once       // logs the first ignored one from a private peer while none is trusted
	trusted       []netip.Prefix  // proxies whose X-Forwarded-For is believed; nil: DefaultTrustedProxies
	extOrigins    map[string]bool // add-on origins CORS allows (cors.go); nil: DefaultExtensionOrigins

	authPolicy  *AuthPolicy       // nil: DefaultAuthPolicy
	limits      *authLimits       // sign-in throttling state, built by New
	hash        hashers           // password hashing entry points (tests swap them)
	mfa         *auth.MFA         // TOTP secrets and recovery codes (always set; no sealer = unavailable)
	tokenPolicy *auth.TokenPolicy // nil: auth.DefaultTokenPolicy
	sealCur     *secretbox.Sealer
	sealPrev    *secretbox.Sealer
	mailDownLog sync.Once     // logs the mail-outage sign-in refusal once per start
	mail        *mail.Service // nil: mail is not configured and cannot be
	users       *auth.Users   // admin changes of the users table (last-admin rule, deletion)

	tickets     *ticketStore // single-use download tickets (personal export, admin backup)
	backups     backupState  // in-flight exports, restores and server backups
	cardExports perUserSlots // running card exports, one per user (#141)
	ankiImports perUserSlots // running Anki imports, one per user (#60)

	restores  *restoreStore    // staged restores of personal backups
	packages  *datapkg.Builder // nil: no data packages (pack changes kick nothing)
	downloads perUserSlots     // running package downloads per user
	bg        context.Context  // lives as long as the server; background jobs run under it
	bgGroup   *Jobs            // the background goroutines (WithBackgroundGroup); nil: not counted
	build     Build            // version, commit and date of this binary (WithBuild)
	updates   *update.Checker  // nil: no release check (WithUpdateChecker)
	push      *pushSetup       // nil: the defaults (WithPush)
	testGate  reminderTestGate // one reminder test a minute per account
	storage   storageState     // the last storage report and the running scan (#310)
	overview  overviewState    // the user overview's activity cache (#315)
	health    healthState      // the health checks and the repairs running (#309)
	packRoots []string         // the seed roots the health checks read (WithPackRoots)
	doctorSet doctor.Settings  // the configuration the health checks read (WithDoctorSettings)
	apply     applyState       // the deployment provider, the image and the reseed (#153, #155)
	offsite   *offsite.Runner  // off-site backups and restore tests (#233); set by newServer
	// maint is the maintenance switch and its writes in flight (#340); set by
	// newServer from maintForced (WithMaintenance).
	maint       *maintState
	maintForced *maintenance.Forced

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
	clock      func() time.Time                                          // nil: time.Now
	importDone chan string                                               // receives a stage token when its import job ends
	importPack func(context.Context, *sql.DB, pack.Pack) (string, error) // nil: packs.Import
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
	healthDone  chan string   // receives a repair's name when it ends
	// healthDial replaces the post-quantum check's connection to the public
	// address; nil: the network guard's dialer.
	healthDial func(ctx context.Context, network, addr string) (net.Conn, error)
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
		fn()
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

// goBackground runs fn in its own goroutine, in the background group when
// there is one; a closed group (shutdown) refuses it (false).
func (s *server) goBackground(fn func()) bool {
	if s.bgGroup == nil {
		go fn()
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
func WithDoctorSettings(set doctor.Settings) Option { return func(s *server) { s.doctorSet = set } }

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
	s.cspReports = &secheaders.Reports{Now: time.Now, Logf: log.Printf}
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
	s.backups = newBackupState()
	s.restores = newRestoreStore()
	s.bg = context.Background()
	if s.sweepCtx != nil {
		s.bg = s.sweepCtx
	}
	s.mfa = &auth.MFA{DB: sqlDB, Current: s.sealCur, Previous: s.sealPrev}
	s.speech = &aispeech.Store{DB: sqlDB, DataDir: dataDir}
	s.initOffsite()
	s.initMaintenance()
	auth.Warm() // the first unknown-user login must cost one argon2 run, like the rest
	if s.sweepCtx != nil && s.sweepEvery > 0 {
		s.goBackground(s.runStageSweeper)
	}
	if s.sweepCtx != nil {
		s.goBackground(s.drainSearchIndex)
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
	return recoverPanics(s.cookieGate(s.cors(mux, rules, codedUnmatched(mux))))
}

// withRevokeHook lets every credential revocation a request causes also drop
// the user's passkey ceremonies and confirmations held in memory (#156). It
// wraps each route's handler (inside the mux, so the request the mux matched
// keeps its pattern for the metrics).
func (s *server) withRevokeHook(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next(w, r.WithContext(auth.WithRevokeHook(r.Context(), s.dropInMemoryProofs)))
	}
}

// dropInMemoryProofs forgets a user's passkey ceremonies and confirmations
// (#156) and provider sign-ins, handoffs and confirmations (#337), but those
// of the session a revocation spares.
func (s *server) dropInMemoryProofs(userID, exceptSessionID int64) {
	s.ceremonies.dropUserExcept(userID, exceptSessionID)
	s.oidcFlows.dropUserExcept(userID, exceptSessionID)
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

// access is the route's declared policy, checked against the handler's real
// behaviour by the route walk in gate_test.go.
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
	// accGroupAdmin is requireGroupAdmin (#313): a full session (anonymous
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
	return append([]route{
		{"GET /healthz", handleHealthz, accPublic, nil, noTok, ownServer},
		{"GET /api/version", s.handleVersion, accPublic, nil, noTok, ownServer},
		// Maintenance mode (#340, docs/contracts/maintenance/): the public
		// status the banner shows, and the administrator's switch.
		{"GET /api/maintenance", s.handleGetMaintenance, accPublic, nil, noTok, ownServer},
		{"GET /api/admin/maintenance", s.handleGetAdminMaintenance, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/maintenance", s.handlePutAdminMaintenance, accAdmin, nil, noTok, ownAdmin},
		// Content security policy violation reports (#326): browsers send
		// them without credentials; never cached, never CORS.
		{"POST /api/csp-report", s.handleCSPReport, accPublic, nil, noTok, ownServer},
		{"GET /api/admin/update", s.handleGetUpdate, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/update/settings", s.handlePatchUpdateSettings, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/update/check", s.handleCheckUpdate, accAdmin, nil, noTok, ownAdmin},
		// Applying an update through the configured deployment provider
		// (#153, #155): admin (anonymous 401, signed-in non-admin 403), no
		// access tokens; the apply also re-authenticates.
		{"GET /api/admin/update/apply", s.handleGetUpdateApply, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/update/apply", s.handleApplyUpdate, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/update/provider/test", s.handleTestUpdateProvider, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/update/seed", s.handleRunSeed, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/auth/register", s.handleRegister, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login", s.handleLogin, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login/mfa", s.handleLoginMFA, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login/mfa/email", s.handleLoginMFAEmail, accPublic, nil, noTok, ownServer},
		// Passkeys (#156, docs/contracts/auth/passkeys.json): sign-in and the
		// second step are public (client bucket; the finish also spends the
		// account bucket or the challenge's attempts); the account routes need
		// a full session of a person, never a token; own rows only (another
		// user's passkey id answers 404).
		{"POST /api/auth/passkey/begin", s.handlePasskeyLoginBegin, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/passkey/finish", s.handlePasskeyLoginFinish, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login/mfa/passkey/begin", s.handleLoginMFAPasskeyBegin, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login/mfa/passkey/finish", s.handleLoginMFAPasskeyFinish, accPublic, nil, noTok, ownServer},
		{"GET /api/account/passkeys", s.handleListPasskeys, accUser, nil, noTok, ownSelf},
		{"POST /api/account/passkeys/register/begin", s.handlePasskeyRegisterBegin, accUser, nil, noTok, ownSelf},
		{"POST /api/account/passkeys/register/finish", s.handlePasskeyRegisterFinish, accUser, nil, noTok, ownSelf},
		{"PATCH /api/account/passkeys/{id}", s.handleRenamePasskey, accUser, nil, noTok, ownObject},
		{"DELETE /api/account/passkeys/{id}", s.handleRemovePasskey, accUser, nil, noTok, ownObject},
		{"POST /api/account/passkeys/confirm/begin", s.handlePasskeyConfirmBegin, accUser, nil, noTok, ownSelf},
		{"POST /api/account/passkeys/confirm/finish", s.handlePasskeyConfirmFinish, accUser, nil, noTok, ownSelf},
		// Sign-in providers (#337, docs/contracts/auth/oidc.json): the flow,
		// the caller's linked accounts (another user's link answers 404) and
		// the administrator's provider settings.
		{"POST /api/auth/oidc/{slug}/start", s.handleOIDCStart, accPublic, nil, noTok, ownServer},
		{"GET /api/auth/oidc/callback", s.handleOIDCCallback, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/oidc/complete", s.handleOIDCComplete, accPublic, nil, noTok, ownServer},
		{"GET /api/account/oidc", s.handleListOIDC, accUser, nil, noTok, ownSelf},
		{"POST /api/account/oidc/{slug}/link", s.handleOIDCLinkStart, accUser, nil, noTok, ownSelf},
		{"POST /api/account/oidc/{slug}/confirm", s.handleOIDCConfirmStart, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/oidc/links/{id}", s.handleUnlinkOIDC, accUser, nil, noTok, ownObject},
		{"GET /api/admin/oidc/providers", s.handleAdminListOIDC, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/oidc/providers", s.handleAdminCreateOIDC, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/oidc/providers/{id}", s.handleAdminUpdateOIDC, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/oidc/providers/{id}", s.handleAdminDeleteOIDC, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/auth/email-login/start", s.handleEmailLoginStart, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/email-login/verify", s.handleEmailLoginVerify, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/logout", s.handleLogout, accSession, []string{restrictionPasswordChange, restrictionMFAEnrollment}, noTok, ownSelf},
		// #377: a bearer session of the web app moves to the HttpOnly cookie
		// (docs/contracts/auth/session-cookie.json).
		{"POST /api/auth/session/cookie", s.handleSessionCookie, accSession, []string{restrictionPasswordChange, restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/password", s.handleChangePassword, accSession, []string{restrictionPasswordChange}, noTok, ownSelf},
		{"GET /api/account/sessions", s.handleListSessions, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/sessions/{id}", s.handleRevokeSession, accUser, nil, noTok, ownObject},
		{"POST /api/account/sessions/revoke", s.handleRevokeSessions, accUser, nil, noTok, ownSelf},
		{"GET /api/account/tokens", s.handleListTokens, accUser, nil, noTok, ownSelf},
		{"POST /api/account/tokens", s.handleCreateToken, accUser, nil, noTok, ownWorkspace},
		{"DELETE /api/account/tokens", s.handleRevokeAllTokens, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/tokens/{id}", s.handleRevokeToken, accUser, nil, noTok, ownObject},
		{"GET /api/auth/options", s.handleAuthOptions, accPublic, nil, noTok, ownServer},
		{"GET /api/admin/settings/auth", s.handleGetAuthSettings, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/settings/auth", s.handlePatchAuthSettings, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/settings/smtp", s.handleGetSMTP, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/settings/smtp", s.handlePutSMTP, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/settings/smtp", s.handleDeleteSMTP, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/settings/smtp/test", s.handleTestSMTP, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/auth/invite/check", s.handleCheckInvite, accPublic, nil, noTok, ownTicket},
		{"POST /api/admin/invites", s.handleCreateInvite, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/invites", s.handleListInvites, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/invites/{id}", s.handleRevokeInvite, accAdmin, nil, noTok, ownAdmin},
		// The registration approval queue (#321).
		{"GET /api/admin/registrations", s.handleListRegistrations, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/registrations/{id}/approve", s.handleApproveRegistration, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/registrations/{id}/deny", s.handleDenyRegistration, accAdmin, nil, noTok, ownAdmin},
		// User groups (#313, docs/contracts/groups/): the caller's own groups,
		// the group admins' routes and the server admin's.
		{"GET /api/groups", s.handleListMyGroups, accUser, nil, noTok, ownSelf},
		{"POST /api/groups/join/check", s.handleCheckGroupInvite, accUser, nil, noTok, ownSelf},
		{"POST /api/groups/join", s.handleJoinGroup, accUser, nil, noTok, ownSelf},
		{"GET /api/groups/{id}", s.handleGetGroup, accUser, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/accept", s.handleAcceptGroup, accUser, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/leave", s.handleLeaveGroup, accUser, nil, noTok, ownGroup},
		{"PATCH /api/groups/{id}", s.handlePatchGroup, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/members", s.handleGroupMembers, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/members", s.handleRequestGroupMember, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/members/{userId}", s.handleRemoveGroupMember, accGroupAdmin, nil, noTok, ownGroup},
		// #322: a group admin removes a shared book from the group.
		{"DELETE /api/groups/{id}/shared-books/{bookId}", s.handleRemoveGroupBook, accGroupAdmin, nil, noTok, ownGroup},
		// Classes (#187, docs/contracts/classes/): a group's assignments for its
		// active members, managed by its group admins (the teachers), and the
		// caller's own across their groups.
		{"GET /api/groups/{id}/assignments", s.handleGroupAssignments, accUser, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/assignments", s.handleCreateAssignment, accGroupAdmin, nil, noTok, ownGroup},
		{"PATCH /api/groups/{id}/assignments/{assignmentId}", s.handlePatchAssignment, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/assignments/{assignmentId}", s.handleDeleteAssignment, accGroupAdmin, nil, noTok, ownGroup},
		{"PUT /api/groups/{id}/assignments/{assignmentId}/done", s.handleMarkAssignment, accUser, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/assignments/progress", s.handleAssignmentProgress, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/assignments", s.handleMyAssignments, accUser, nil, noTok, ownSelf},
		// The group activity feed (#335, docs/contracts/activity-feed/): gated
		// by shareActivity; the feed and the reaction are declared social
		// (activity_social.go). {id} is a group the caller is an active member of.
		{"GET /api/activity/sharing", s.handleActivitySharing, accUser, nil, noTok, ownSelf},
		{"PUT /api/activity/sharing", s.handlePutActivitySharing, accUser, nil, noTok, ownSelf},
		{"GET /api/groups/{id}/activity", s.handleGroupActivity, accUser, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/activity/preview", s.handleActivityPreview, accUser, nil, noTok, ownGroup},
		{"PUT /api/groups/{id}/activity/reaction", s.handleActivityReaction, accUser, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/invites", s.handleGroupInvites, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/invites", s.handleCreateGroupInvite, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/invites/{inviteId}", s.handleRevokeGroupInvite, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/admin/groups", s.handleAdminListGroups, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/groups", s.handleAdminCreateGroup, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/groups/{id}", s.handleAdminGetGroup, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/groups/{id}", s.handleAdminPatchGroup, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/groups/{id}", s.handleAdminDeleteGroup, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/groups/{id}/members/{userId}", s.handleAdminSetGroupMember, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/groups/{id}/members/{userId}", s.handleAdminRemoveGroupMember, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/users/{id}/groups", s.handleAdminUserGroups, accAdmin, nil, noTok, ownAdmin},
		// Announcements (#320, docs/contracts/announcements/): what the caller
		// sees (resolved now from active memberships; another group's answers
		// 404), the sign-in page's (active, important, to everyone), a group's
		// own for its group admins, and every one for the server admin.
		{"GET /api/announcements", s.handleListAnnouncements, accUser, nil, noTok, ownSelf},
		{"GET /api/announcements/public", s.handlePublicAnnouncements, accPublic, nil, noTok, ownServer},
		{"POST /api/announcements/{id}/dismiss", s.handleDismissAnnouncement, accUser, nil, noTok, ownObject},
		{"GET /api/groups/{id}/announcements", s.handleGroupAnnouncements, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/announcements", s.handleCreateGroupAnnouncement, accGroupAdmin, nil, noTok, ownGroup},
		{"PATCH /api/groups/{id}/announcements/{announcementId}", s.handlePatchGroupAnnouncement, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/announcements/{announcementId}", s.handleDeleteGroupAnnouncement, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/admin/announcements", s.handleAdminAnnouncements, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/announcements", s.handleAdminCreateAnnouncement, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/announcements/{id}", s.handleAdminPatchAnnouncement, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/announcements/{id}", s.handleAdminDeleteAnnouncement, accAdmin, nil, noTok, ownAdmin},
		// Safety (#329, docs/contracts/safety/): the caller's blocked list
		// (only ever the caller's rows: the {userId} of an unblock names the
		// other person, never an object of theirs), reports (202 whatever the
		// target), the caller's warnings, and the moderation queues of server
		// admins and of a group's group admins.
		{"GET /api/safety/blocks", s.handleListBlocks, accUser, nil, noTok, ownSelf},
		{"POST /api/safety/blocks", s.handleBlock, accUser, nil, noTok, ownSelf},
		{"DELETE /api/safety/blocks/{userId}", s.handleUnblock, accUser, nil, noTok, ownSelf},
		{"POST /api/safety/reports", s.handleReport, accUser, nil, noTok, ownSelf},
		{"GET /api/safety/warnings", s.handleListWarnings, accUser, nil, noTok, ownSelf},
		{"POST /api/safety/warnings/{id}/seen", s.handleSeeWarning, accUser, nil, noTok, ownObject},
		// Friends (#236, docs/contracts/friends/): gated by the social
		// permission and declared social. The {userId} of a friend route
		// names the other person, never an object of theirs: only the
		// caller's own friendship is read or changed.
		{"GET /api/friends", s.handleFriends, accUser, nil, noTok, ownSelf},
		{"PUT /api/friends/sharing", s.handlePutFriendSharing, accUser, nil, noTok, ownSelf},
		{"GET /api/friends/candidates", s.handleFriendCandidates, accUser, nil, noTok, ownSelf},
		{"POST /api/friend-requests", s.handleFriendRequest, accUser, nil, noTok, ownSelf},
		{"POST /api/friend-requests/{id}/accept", s.handleAcceptFriendRequest, accUser, nil, noTok, ownObject},
		{"DELETE /api/friend-requests/{id}", s.handleDeleteFriendRequest, accUser, nil, noTok, ownObject},
		{"DELETE /api/friends/{userId}", s.handleUnfriend, accUser, nil, noTok, ownSelf},
		{"PUT /api/friends/{userId}/mute", s.handleMuteFriend, accUser, nil, noTok, ownSelf},
		{"POST /api/friends/{userId}/nudges", s.handleNudgeFriend, accUser, nil, noTok, ownSelf},
		{"GET /api/friends/nudges", s.handleFriendNudges, accUser, nil, noTok, ownSelf},
		{"POST /api/friends/nudges/{id}/seen", s.handleSeeFriendNudge, accUser, nil, noTok, ownObject},
		{"PUT /api/friends/{userId}/goal", s.handlePutFriendGoal, accUser, nil, noTok, ownSelf},
		{"DELETE /api/friends/{userId}/goal", s.handleEndFriendGoal, accUser, nil, noTok, ownSelf},
		// Profiles (#364, docs/contracts/profiles/): the caller's own profile
		// and audience table (ownSelf), and another person's profile, open
		// only to people linked to them (gated by social, declared social).
		{"GET /api/profile", s.handleGetProfile, accUser, nil, noTok, ownSelf},
		{"PUT /api/profile", s.handlePutProfile, accUser, nil, noTok, ownSelf},
		{"PUT /api/profile/privacy", s.handlePutProfilePrivacy, accUser, nil, noTok, ownSelf},
		{"GET /api/profile/preview", s.handleProfilePreview, accUser, nil, noTok, ownSelf},
		{"GET /api/people/{id}", s.handleGetPerson, accUser, nil, noTok, ownShared},
		// The notification inbox (#365, docs/contracts/notifications/): the
		// caller's own items; the list is declared social (its actors).
		{"GET /api/notifications", s.handleNotifications, accUser, nil, noTok, ownSelf},
		{"GET /api/notifications/unread", s.handleNotificationsUnread, accUser, nil, noTok, ownSelf},
		{"POST /api/notifications/read", s.handleReadNotifications, accUser, nil, noTok, ownSelf},
		{"GET /api/admin/reports", s.handleAdminReports, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/reports/{id}/actions", s.handleAdminReportAction, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/groups/{id}/reports", s.handleGroupReports, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/reports/{reportId}/actions", s.handleGroupReportAction, accGroupAdmin, nil, noTok, ownGroup},
		// Shared decks (#142, docs/contracts/shared-decks/): what others
		// shared is seen by design (ownShared) within #329's guard; publishing
		// names the caller's workspace; unpublishing the caller's own deck; the
		// admin's approval queue and takedown.
		{"GET /api/shared-decks", s.handleListSharedDecks, accUser, nil, noTok, ownShared},
		{"POST /api/shared-decks", s.handlePublishSharedDeck, accUser, nil, noTok, ownWorkspace},
		{"POST /api/shared-decks/file", s.handleResolveDeckFile, accUser, nil, noTok, ownServer},
		{"GET /api/shared-decks/{id}", s.handleGetSharedDeck, accUser, nil, noTok, ownShared},
		{"POST /api/shared-decks/{id}/import", s.handleImportSharedDeck, accUser, nil, noTok, ownShared},
		{"GET /api/shared-decks/{id}/file", s.handleSharedDeckFile, accUser, nil, noTok, ownShared},
		{"DELETE /api/shared-decks/{id}", s.handleDeleteSharedDeck, accUser, nil, noTok, ownObject},
		// Ratings and comments on shared decks (#336): only importers rate and comment.
		{"PUT /api/shared-decks/{id}/rating", s.handleRateSharedDeck, accUser, nil, noTok, ownShared},
		{"DELETE /api/shared-decks/{id}/rating", s.handleUnrateSharedDeck, accUser, nil, noTok, ownShared},
		{"GET /api/shared-decks/{id}/comments", s.handleSharedDeckComments, accUser, nil, noTok, ownShared},
		{"POST /api/shared-decks/{id}/comments", s.handleAddSharedDeckComment, accUser, nil, noTok, ownShared},
		{"PUT /api/shared-decks/{id}/comments/{commentId}", s.handleEditSharedDeckComment, accUser, nil, noTok, ownObject},
		{"DELETE /api/shared-decks/{id}/comments/{commentId}", s.handleDeleteSharedDeckComment, accUser, nil, noTok, ownObject},
		// Group challenges (#334): the group's members; numbers only.
		{"GET /api/challenges", s.handleChallenges, accUser, nil, noTok, ownSelf},
		{"POST /api/groups/{id}/challenges", s.handleCreateChallenge, accUser, nil, noTok, ownGroup},
		{"PUT /api/groups/{id}/challenge-settings", s.handlePutChallengeSettings, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/challenges/{id}", s.handleChallenge, accUser, nil, noTok, ownObject},
		{"DELETE /api/challenges/{id}", s.handleDeleteChallenge, accUser, nil, noTok, ownObject},
		{"PUT /api/challenges/{id}/me", s.handleJoinChallenge, accUser, nil, noTok, ownObject},
		{"DELETE /api/challenges/{id}/me", s.handleLeaveChallenge, accUser, nil, noTok, ownObject},
		{"POST /api/challenges/{id}/seen", s.handleChallengeSeen, accUser, nil, noTok, ownObject},
		{"GET /api/admin/shared-decks", s.handleAdminSharedDecks, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/shared-decks/settings", s.handlePutSharedDeckSettings, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/shared-decks/{id}/approve", s.handleApproveSharedDeck, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/shared-decks/{id}", s.handleAdminDeleteSharedDeck, accAdmin, nil, noTok, ownAdmin},
		// The inactive account policy (#341): settings, the dry run, exemptions.
		{"GET /api/admin/inactivity", s.handleAdminInactivity, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/inactivity", s.handleAdminSaveInactivity, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/inactivity/preview", s.handleAdminInactivityPreview, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/users/{id}/inactivity-exempt", s.handleAdminInactivityExempt, accAdmin, nil, noTok, ownAdmin},
		// Permissions per group (#319, docs/contracts/group-permissions/): the
		// caller's own decisions, the server defaults and a group's values
		// (server admin), and a group admin's narrowing.
		{"GET /api/account/permissions", s.handleMyPermissions, accUser, nil, noTok, ownSelf},
		{"GET /api/admin/permissions", s.handleAdminGetPermissions, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/permissions", s.handleAdminPutPermissions, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/groups/{id}/permissions", s.handleAdminGetGroupPermissions, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/groups/{id}/permissions", s.handleAdminPutGroupPermissions, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/groups/{id}/permissions", s.handleGroupPermissions, accGroupAdmin, nil, noTok, ownGroup},
		// The server dashboard (#338, docs/contracts/dashboard/): totals only.
		{"GET /api/admin/dashboard", s.handleAdminDashboard, accAdminSignedIn, nil, noTok, ownAdmin},
		// The user overview (#315, docs/contracts/user-overview/): numbers only.
		{"GET /api/groups/{id}/overview", s.handleGroupOverview, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/admin/user-overview", s.handleAdminUserOverview, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/user-overview/{id}", s.handleAdminUserOverviewDetail, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/groups/{id}/permissions", s.handlePutGroupPermissions, accGroupAdmin, nil, noTok, ownGroup},
		// Defaults for new users and groups (#314, docs/contracts/defaults/): the
		// server profile and a group's (server admin), a group admin's own
		// group, applying to existing members, and the caller's deck grants.
		{"GET /api/admin/defaults", s.handleAdminGetDefaults, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/defaults", s.handleAdminPutDefaults, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/defaults/apply", s.handleAdminApplyDefaults, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/groups/{id}/defaults", s.handleAdminGetGroupDefaults, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/groups/{id}/defaults", s.handleAdminPutGroupDefaults, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/groups/{id}/defaults/apply", s.handleAdminApplyGroupDefaults, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/groups/{id}/defaults", s.handleGroupDefaults, accGroupAdmin, nil, noTok, ownGroup},
		// Group dictionaries (#318): the group's group admins.
		{"GET /api/groups/{id}/dictionaries", s.handleGroupDictionaries, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/dictionaries", s.handleImportGroupDictionary, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/dictionaries/{dictId}", s.handleDeleteGroupDictionary, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/dictionaries/check", s.handleCheckGroupDictionary, accGroupAdmin, nil, noTok, ownGroup},
		// Dictionary corrections of the group's scope (#333): its group admins.
		{"GET /api/groups/{id}/corrections", s.handleGroupCorrections, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/corrections/{correctionId}/decision", s.handleGroupCorrectionDecision, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/corrections/export", s.handleGroupCorrectionExport, accGroupAdmin, nil, noTok, ownGroup},
		{"PUT /api/groups/{id}/defaults", s.handlePutGroupDefaults, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/defaults/apply", s.handleApplyGroupDefaults, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/account/default-decks", s.handleMyDefaultDecks, accUser, nil, noTok, ownSelf},
		{"POST /api/account/default-decks/done", s.handleDefaultDeckDone, accUser, nil, noTok, ownWorkspace}, // the body names a workspace
		{"GET /api/admin/users", s.handleAdminListUsers, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users", s.handleAdminCreateUser, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/users/{id}", s.handleAdminGetUser, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/users/{id}", s.handleAdminPatchUser, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users/{id}/sessions/revoke", s.handleAdminRevokeSessions, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users/bulk/preview", s.handleAdminBulkPreview, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users/bulk", s.handleAdminBulk, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users/{id}/mfa/reset", s.handleAdminResetMFA, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users/{id}/reset-link", s.handleAdminResetLink, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/users/{id}/reset-link", s.handleAdminRevokeResetLink, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/auth/reset/check", s.handleResetCheck, accPublic, nil, noTok, ownTicket},
		{"POST /api/auth/reset", s.handleReset, accPublic, nil, noTok, ownTicket},
		{"POST /api/auth/reset-request", s.handleResetRequest, accPublic, nil, noTok, ownServer},
		{"GET /api/admin/users/{id}/deletion-preview", s.handleAdminDeletionPreview, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/users/{id}", s.handleAdminDeleteUser, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/account/email", s.handlePutEmail, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/email/verify", s.handleEmailVerify, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/email/resend", s.handleEmailResend, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		// A pending change of a confirmed address (#378): the session reads
		// and cancels its own; the old address's link confirms or cancels.
		{"GET /api/account/email/change", s.handleGetEmailChange, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"DELETE /api/account/email/change", s.handleDeleteEmailChange, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/auth/email-change/confirm", s.handleEmailChangeConfirm, accPublic, nil, noTok, ownTicket},
		{"POST /api/auth/email-change/cancel", s.handleEmailChangeCancel, accPublic, nil, noTok, ownTicket},
		{"GET /api/account/deletion-preview", s.handleAccountDeletionPreview, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account", s.handleDeleteAccount, accUser, nil, noTok, ownSelf},
		// Profile pictures (#189): any signed-in user of the server sees a
		// picture, only its owner (or an administrator) changes it; no tokens.
		{"POST /api/account/avatar", s.handleUploadAvatar, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/avatar", s.handleRemoveAvatar, accUser, nil, noTok, ownSelf},
		{"GET /api/avatars/{user}/{hash}", s.handleGetAvatar, accUser, nil, noTok, ownShared},
		{"DELETE /api/admin/users/{id}/avatar", s.handleAdminRemoveAvatar, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/audit", s.handleAdminAudit, accAdmin, nil, noTok, ownAdmin},
		// Storage overview (#310, docs/contracts/storage/): sizes and counts
		// only, never a file's content or name; admin (anonymous 401,
		// signed-in non-admin 403), no access tokens.
		{"GET /api/admin/storage", s.handleAdminStorage, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/storage/refresh", s.handleAdminStorageRefresh, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/storage/users", s.handleAdminStorageUsers, accAdminSignedIn, nil, noTok, ownAdmin},
		{"DELETE /api/admin/storage/users/{id}/ai-audio", s.handleAdminClearAIAudio, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/storage/backups/prune", s.handleAdminPruneBackups, accAdminSignedIn, nil, noTok, ownAdmin},
		// Storage quotas, the file browser and orphaned files (#317, docs/contracts/storage/quotas.json).
		{"GET /api/admin/storage/quotas", s.handleAdminStorageQuotas, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/storage/quotas/server", s.handleAdminPutStorageQuota("server"), accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/storage/quotas/groups/{id}", s.handleAdminPutStorageQuota("group"), accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/storage/quotas/users/{id}", s.handleAdminPutStorageQuota("user"), accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/storage/files", s.handleAdminStorageFiles, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/storage/orphans", s.handleAdminStorageOrphans, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/storage/orphans/remove", s.handleAdminRemoveStorageOrphans, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/account/storage", s.handleMyStorage, accUser, nil, noTok, ownSelf},
		// Health checks (#309, docs/contracts/health/): qinqin doctor's quick
		// checks and its safe repairs; admin (anonymous 401, signed-in
		// non-admin 403), no access tokens.
		{"GET /api/admin/health", s.handleAdminHealth, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/health/repair", s.handleAdminHealthRepair, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/offsite-backup", s.handleGetOffsite, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/offsite-backup", s.handlePutOffsite, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/offsite-backup/key", s.handleOffsiteKey, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/offsite-backup/run", s.handleOffsiteRun, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/offsite-backup/restore-test", s.handleOffsiteRestoreTest, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/backup", s.handleAdminBackupStart, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/backup/{ticket}", s.handleAdminBackupDownload, accPublic, nil, noTok, ownTicket},
		{"PUT /api/reminders/facts", s.handlePutFacts, accUser, nil, noTok, ownWorkspace},
		{"GET /api/reminders/plan", s.handleGetPlan, accUser, nil, noTok, ownSelf},
		{"POST /api/reminders/test", s.handleReminderTest, accUser, nil, noTok, ownSelf},
		{"GET /api/reminders/unsubscribe", s.handleUnsubscribe, accPublic, nil, noTok, ownTicket},
		{"POST /api/reminders/unsubscribe", s.handleUnsubscribe, accPublic, nil, noTok, ownTicket},
		{"GET /api/push/vapid-key", s.handleGetVAPIDKey, accUser, nil, noTok, ownServer},
		{"GET /api/push/subscriptions", s.handleListSubscriptions, accUser, nil, noTok, ownSelf},
		{"POST /api/push/subscriptions", s.handleAddSubscription, accUser, nil, noTok, ownSelf},
		{"DELETE /api/push/subscriptions/{id}", s.handleDeleteSubscription, accUser, nil, noTok, ownObject},
		{"GET /api/me/time-zone", s.handleGetTimeZone, accUser, nil, tokReadAny, ownSelf},
		{"PUT /api/me/time-zone", s.handlePutTimeZone, accUser, nil, noTok, ownSelf},
		{"PUT /api/me/interface-language", s.handlePutInterfaceLanguage, accUser, nil, noTok, ownSelf},
		{"POST /api/account/mfa/totp/setup", s.handleTOTPSetup, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/mfa/totp/confirm", s.handleTOTPConfirm, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"DELETE /api/account/mfa/totp", s.handleTOTPDisable, accUser, nil, noTok, ownSelf},
		{"POST /api/account/mfa/recovery-codes", s.handleRecoveryCodes, accUser, nil, noTok, ownSelf},
		{"POST /api/account/mfa/email", s.handleMFAEmail, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/mfa/email/confirm", s.handleMFAEmailConfirm, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"GET /api/auth/me", s.handleMe, accSession, []string{restrictionPasswordChange, restrictionMFAEnrollment}, noTok, ownSelf},
		// The ticket routes are unauthenticated by design: the single-use
		// ticket in the path is the credential, and anything but a live
		// ticket is a 404 (a browser navigation cannot send a bearer token).
		{"POST /api/account/export", s.handleExportStart, accUser, nil, noTok, ownSelf},
		{"GET /api/account/export/{ticket}", s.handleExportDownload, accPublic, nil, noTok, ownTicket},
		{"POST /api/export/cards", s.handleCardExportStart, accUser, nil, noTok, ownWorkspace},
		{"GET /api/export/cards/{ticket}", s.handleCardExportDownload, accPublic, nil, noTok, ownTicket},
		// The Anki import (#60, docs/contracts/anki-import/): an Anki package
		// or a text export into the caller's workspace (another user's
		// answers 404); a session only, no access tokens. The preview stores
		// nothing.
		{"POST /api/import/anki/preview", s.handleAnkiImportPreview, accUser, nil, noTok, ownWorkspace},
		{"POST /api/import/anki", s.handleAnkiImport, accUser, nil, noTok, ownWorkspace},
		{"POST /api/account/restore", s.handleRestoreUpload, accUser, nil, noTok, ownSelf},
		{"POST /api/account/restore/safety-export", s.handleSafetyExportTicket, accUser, nil, noTok, ownSelf},
		{"GET /api/account/restore/safety-export/{ticket}", s.handleSafetyExportDownload, accPublic, nil, noTok, ownTicket},
		{"GET /api/account/restore/{token}", s.handleRestoreStatus, accUser, nil, noTok, ownObject},
		{"DELETE /api/account/restore/{token}", s.handleRestoreDiscard, accUser, nil, noTok, ownObject},
		{"POST /api/account/restore/{token}", s.handleRestoreApply, accUser, nil, noTok, ownObject},
		{"GET /api/entries/{id}", s.handleGetEntry, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/entries/{id}/chars", s.handleCharsUnderRadical, accPublic, nil, tokReadGlobal, ownServer},
		// The word map's compounds (#276): signed in, like the entry's picture; no tokens.
		{"GET /api/entries/{id}/compounds", s.handleEntryCompounds, accUser, nil, noTok, ownServer},
		// Shared mnemonics and notes (#332, docs/contracts/shared-notes/):
		// gated by shareNotes; the list, publishing and voting are declared
		// social. {id} of a shared-notes route is a note the caller sees (vote)
		// or their own (edit, withdraw).
		{"GET /api/entries/{id}/shared-notes", s.handleSharedNotes, accUser, nil, noTok, ownSelf},
		{"GET /api/shared-notes", s.handleNotesForWords, accUser, nil, noTok, ownWorkspace},
		{"POST /api/entries/{id}/shared-notes", s.handlePublishSharedNote, accUser, nil, noTok, ownSelf},
		{"PUT /api/shared-notes/{id}", s.handleUpdateSharedNote, accUser, nil, noTok, ownObject},
		{"DELETE /api/shared-notes/{id}", s.handleWithdrawSharedNote, accUser, nil, noTok, ownObject},
		{"PUT /api/shared-notes/{id}/vote", s.handleVoteSharedNote, accUser, nil, noTok, ownObject},
		// Dictionary corrections (#333, docs/contracts/corrections/): anyone
		// signed in suggests; the scope's reviewers decide (the admin and group
		// rows below). {id} of DELETE is the caller's own waiting suggestion.
		{"POST /api/entries/{id}/corrections", s.handleSuggestCorrection, accUser, nil, noTok, ownSelf},
		{"GET /api/corrections/mine", s.handleMyCorrections, accUser, nil, noTok, ownSelf},
		{"DELETE /api/corrections/{id}", s.handleWithdrawCorrection, accUser, nil, noTok, ownObject},
		// The listening card's homophones (#135): signed in, like the compounds; no tokens.
		{"GET /api/entries/{id}/homophones", s.handleEntryHomophones, accUser, nil, noTok, ownServer},
		// The character origin (#230): signed in, like the word map's compounds; no tokens.
		{"GET /api/entries/{id}/origin", s.handleEntryOrigin, accUser, nil, noTok, ownServer},
		// The pitch accent of an entry's readings (#182): signed in, like the origin; no tokens.
		{"GET /api/entries/{id}/pitch", s.handleEntryPitch, accUser, nil, noTok, ownServer},
		{"POST /api/entries/bases", s.handleEntryBases, accUser, nil, tokReadGlobal, ownServer},
		// The conjugation trainer (#178): its words and their forms; no tokens.
		{"POST /api/drills/conjugation/words", s.handleConjugationWords, accUser, nil, noTok, ownServer},
		// The measure-word and counter drills (#179): their nouns, and the counters' readings; no tokens.
		{"POST /api/drills/measure-words/words", s.handleMeasureWordsWords, accUser, nil, noTok, ownServer},
		{"GET /api/drills/counters", s.handleCounterReadings, accUser, nil, noTok, ownServer},
		{"POST /api/entries/frequency-ranks", s.handleFrequencyRanks, accUser, nil, noTok, ownServer},
		// The companion kinds an entry can make, decided before a session is planned (#288).
		{"POST /api/study/eligibility", s.handleStudyEligibility, accUser, nil, noTok, ownSelf},
		{"PUT /api/entries/{id}", s.handlePutEntry, accUser, nil, tokWriteAny, ownSelf},
		{"POST /api/entries/{id}/sentences", s.handleAddSentence, accUser, nil, tokWriteAny, ownSelf},
		// AI example sentences (#186): the caller's own AI key; no access tokens.
		{"GET /api/entries/{id}/examples", s.handleGetExamples, accUser, nil, noTok, ownSelf},
		{"POST /api/entries/{id}/examples", s.handleGenerateExamples, accUser, nil, noTok, ownSelf},
		{"POST /api/entries/{id}/examples/{draftId}/keep", s.handleKeepExample, accUser, nil, noTok, ownObject},
		{"DELETE /api/entries/{id}/examples/{draftId}", s.handleDiscardExample, accUser, nil, noTok, ownObject},
		{"DELETE /api/entries/{id}/sentences/{sentenceId}", s.handleDeleteOwnSentence, accUser, nil, noTok, ownObject},
		{"PUT /api/entries/{id}/sentences/{sentenceId}/translation", s.handlePutSentenceTranslation, accUser, nil, noTok, ownObject},
		{"POST /api/entries/{id}/sentences/{sentenceId}/translation/ai", s.handleAITranslateSentence, accUser, nil, noTok, ownObject},
		{"GET /api/search", s.handleSearch, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/search/own", s.handleSearchOwn, accUser, nil, noTok, ownWorkspace},
		{"GET /api/segment/at", s.handleSegmentAt, accPublic, nil, tokReadGlobal, ownServer},
		{"POST /api/segment", s.handleSegment, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/lookup", s.handleLookup, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/sync/pull", s.handleSyncPull, accUser, nil, tokReadAny, ownSelf},
		{"POST /api/sync/push", s.handleSyncPush, accUser, nil, tokWriteAny, ownWorkspace},
		{"POST /api/workspaces", s.handleCreateWorkspace, accUser, nil, noTok, ownSelf},
		{"GET /api/workspaces", s.handleListWorkspaces, accUser, nil, tokReadAny, ownSelf},
		{"PUT /api/workspaces/{id}", s.handleUpdateWorkspace, accUser, nil, noTok, ownObject},
		{"DELETE /api/workspaces/{id}", s.handleDeleteWorkspace, accUser, nil, noTok, ownObject},
		{"GET /api/languages", s.handleListLanguages, accPublic, nil, tokReadGlobal, ownServer},
		{"POST /api/admin/languages", s.handleRegisterLanguage, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/languages/{code}", s.handleDeleteLanguage, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/languages/usage", s.handleLanguageUsage, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/characters", s.handleListCharacters, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/components", s.handleListComponents, accPublic, nil, tokReadGlobal, ownServer},
		{"POST /api/events/batch", s.handleEventBatch, accUser, nil, tokWriteAny, ownWorkspace},
		{"GET /api/events", s.handleListEvents, accUser, nil, tokReadWS, ownWorkspace},
		{"DELETE /api/events/lookups", s.handleDeleteLookupEvents, accUser, nil, noTok, ownWorkspace},
		{"GET /api/stats/activity", s.handleActivity, accUser, nil, tokReadWS, ownWorkspace},
		{"GET /api/dictionaries", s.handleListDictionaries, accPublic, nil, tokReadGlobal, ownServer},
		{"POST /api/admin/dictionaries", s.handleInstallDictionary, accAdmin, nil, noTok, ownAdmin},
		// A picture of a dictionary's structured content (#299): signed in, no tokens.
		{"GET /api/dictionaries/{id}/media", s.handleDictionaryMedia, accUser, nil, noTok, ownServer},
		{"DELETE /api/admin/dictionaries/{id}", s.handleUninstallDictionary, accAdmin, nil, noTok, ownAdmin},
		// Dictionary corrections of the server scope (#333): server admins.
		{"GET /api/admin/corrections", s.handleAdminCorrections, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/corrections/{id}/decision", s.handleAdminCorrectionDecision, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/corrections/export", s.handleAdminCorrectionExport, accAdmin, nil, noTok, ownAdmin},
		// Group and personal dictionaries (#318): the owner's; an admin sees metadata only.
		{"GET /api/admin/dictionaries/scoped", s.handleAdminScopedDictionaries, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/account/dictionaries", s.handleMyDictionaries, accUser, nil, noTok, ownSelf},
		{"POST /api/account/dictionaries", s.handleImportMyDictionary, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/dictionaries/{id}", s.handleDeleteMyDictionary, accUser, nil, noTok, ownObject},
		{"POST /api/account/dictionaries/check", s.handleCheckMyDictionary, accUser, nil, noTok, ownSelf},
		{"GET /api/frequency-packs", s.handleListFrequencyPacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/component-packs", s.handleListComponentPacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/lemma-packs", s.handleListLemmaPacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/origin-packs", s.handleListOriginPacks, accPublic, nil, noTok, ownServer},
		{"GET /api/pitch-packs", s.handleListPitchPacks, accPublic, nil, noTok, ownServer},
		{"GET /api/frequency-packs/{id}/top", s.handleFrequencyTop, accUser, nil, noTok, ownServer},
		{"GET /api/grammar", s.handleListGrammar, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/grammar/{pack}/{lesson}", s.handleGrammarLesson, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/audio/entries/{id}", s.handleAudioEntry, accUser, nil, tokReadAny, ownServer},
		{"POST /api/audio/resolve", s.handleAudioResolve, accUser, nil, noTok, ownServer},
		{"GET /api/audio/clips/{file}", s.handleAudioClip, accUser, nil, tokReadAny, ownServer},
		{"GET /api/audio-packs", s.handleListAudioPacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/audio-packs/{id}/credits", s.handleAudioCredits, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/images/entries/{id}", s.handleEntryPicture, accUser, nil, noTok, ownServer},
		{"GET /api/images/reports", s.handleReportedPictures, accUser, nil, noTok, ownSelf},
		{"POST /api/images/reports", s.handleReportPicture, accUser, nil, noTok, ownSelf},
		{"GET /api/image-packs", s.handleListImagePacks, accPublic, nil, noTok, ownServer},
		{"GET /api/starter-sets", s.handleListStarterSets, accPublic, nil, noTok, ownServer},
		{"GET /api/starter-sets/{id}", s.handleStarterSet, accUser, nil, noTok, ownServer},
		{"GET /api/courses", s.handleListCourses, accUser, nil, noTok, ownSelf},
		{"GET /api/courses/{id}", s.handleCourse, accUser, nil, noTok, ownSelf},
		{"GET /api/schemes", s.handleListSchemes, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/schemes/{id}/entries", s.handleSchemeEntries, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/schemes/{id}/characters", s.handleSchemeCharacters, accPublic, nil, tokReadGlobal, ownServer},
		{"DELETE /api/admin/schemes/{id}", s.handleUninstallScheme, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/sentences/{pack}", s.handleUninstallSentences, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/packs", s.handleListPacks, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/packs", s.handleStagePack, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/packs/staged/{token}", s.handleInstallStaged, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/packs/staged/{token}", s.handleStagedStatus, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/packs/staged/{token}", s.handleDiscardStaged, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/packs/{type}/{packId}", s.handleUninstallPack, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/sentence-packs", s.handleListSentencePacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/stroke-packs", s.handleListStrokePacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/stroke-shapes", s.handleStrokeShapes, accPublic, nil, noTok, ownServer},
		{"GET /api/themes", s.handleListThemes, accPublic, nil, tokReadGlobal, ownServer},
		// Your themes (#311): signed in, the caller's own rows only, no tokens.
		{"GET /api/themes/own", s.handleListOwnThemes, accUser, nil, noTok, ownSelf},
		{"PUT /api/themes/own/{id}", s.handlePutOwnTheme, accUser, nil, noTok, ownSelf},
		{"DELETE /api/themes/own/{id}", s.handleDeleteOwnTheme, accUser, nil, noTok, ownObject},
		{"POST /api/themes/own/import", s.handleImportOwnThemes, accUser, nil, noTok, ownSelf},
		{"GET /api/themes/own/{id}/export", s.handleExportOwnTheme, accUser, nil, noTok, ownObject},
		// Stroke files keep the URL of v0.3's static files (rootHandler
		// forwards /hanzi/ here): public, and fetched without credentials by
		// the service worker, so no token either.
		{"GET /hanzi/{file}", s.handleStrokeFile, accPublic, nil, noTok, ownServer},
		// Font packs (#97, docs/contracts/fonts/README.md): the faces list
		// needs a session but reads no per-workspace data; the slices are
		// public and token-free like the stroke files (rootHandler forwards
		// /fonts/ here): browsers fetch @font-face URLs without credentials.
		{"GET /api/fonts", s.handleListFonts, accUser, nil, tokReadGlobal, ownServer},
		{"GET /fonts/{file}", s.handleFontFile, accPublic, nil, noTok, ownServer},
		{"GET /api/packages", s.handlePackageCatalogue, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/packages/{id}/{revision}", s.handlePackageDownload, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/ai/status", s.handleAIStatus, accUser, nil, noTok, ownSelf},
		{"GET /api/ai/providers", s.handleAIProviders, accUser, nil, noTok, ownServer},
		{"PUT /api/ai/keys/{provider}", s.handlePutAIKey, accUser, nil, noTok, ownSelf},
		{"POST /api/ai/keys/{provider}/test", s.handleTestAIKey, accUser, nil, noTok, ownSelf},
		{"DELETE /api/ai/keys/{provider}", s.handleDeleteAIKey, accUser, nil, noTok, ownSelf},
		{"PUT /api/ai/active", s.handleSetActiveAI, accUser, nil, noTok, ownSelf},
		{"POST /api/ai/speech", s.handleAISpeak, accUser, nil, noTok, ownSelf},
		{"GET /api/ai/speech", s.handleAISpeechUsage, accUser, nil, noTok, ownSelf},
		{"DELETE /api/ai/speech", s.handleAISpeechClear, accUser, nil, noTok, ownSelf},
		{"POST /api/ai/custom-providers", s.handleCreateCustomProvider, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PATCH /api/ai/custom-providers/{id}", s.handlePatchCustomProvider, accAdminSignedIn, nil, noTok, ownAdmin},
		{"DELETE /api/ai/custom-providers/{id}", s.handleDeleteCustomProvider, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/journal/entries", s.handleListJournalEntries, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/entries/{id}", s.handleGetJournalEntry, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/entries/{id}", s.handlePutJournalEntry, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/entries/{id}", s.handleDeleteJournalEntry, accUser, nil, noTok, ownObject},
		{"GET /api/journal/entries/{id}/review", s.handleGetJournalReview, accUser, nil, noTok, ownObject},
		{"GET /api/journal/suggestions", s.handleGetJournalSuggestions, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/settings", s.handleGetJournalSettings, accUser, nil, noTok, ownWorkspace},
		{"PUT /api/journal/settings", s.handlePutJournalSettings, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/review", s.handleJournalReview, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/suggestions", s.handleJournalSuggestions, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/capabilities", s.handleJournalCapabilities, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/transcribe", s.handleJournalTranscribe, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/photos", s.handleUploadPhoto, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/photos/{id}", s.handleGetPhoto, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/photos/{id}/keepalive", s.handlePhotoKeepalive, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/photos/{id}", s.handleDeletePhoto, accUser, nil, noTok, ownObject},
		{"GET /api/journal/conversations", s.handleListConversations, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/conversations", s.handleStartConversation, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/conversations/{id}", s.handleGetConversation, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/conversations/{id}", s.handleDeleteConversation, accUser, nil, noTok, ownObject},
		{"POST /api/journal/conversations/{id}/turn", s.handleConversationTurn, accUser, nil, noTok, ownObject},
		{"POST /api/journal/conversations/{id}/save", s.handleSaveConversation, accUser, nil, noTok, ownObject},
		// Follow-up questions about corrections (#298): the same routes for an entry's review and a conversation.
		// Journal sharing (#59, docs/contracts/journal-sharing/): gated by
		// shareJournal and declared social. The entry routes take the
		// caller's ?workspace= like every journal route; {id} of a shared
		// route is the share, seen only by its owner and its audience.
		{"GET /api/journal/entries/{id}/share", s.handleGetEntryShare, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/entries/{id}/share", s.handlePutEntryShare, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/entries/{id}/share", s.handleDeleteEntryShare, accUser, nil, noTok, ownObject},
		{"GET /api/journal/shared", s.handleSharedJournal, accUser, nil, noTok, ownSelf},
		{"GET /api/journal/shared/{id}", s.handleSharedEntry, accUser, nil, noTok, ownObject},
		{"POST /api/journal/shared/{id}/comments", s.handleShareComment, accUser, nil, noTok, ownObject},
		{"POST /api/journal/shared/{id}/corrections", s.handleShareCorrection, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/shared/{id}/corrections/{commentId}", s.handleDecideCorrection, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/shared/{id}/comments/{commentId}", s.handleDeleteShareComment, accUser, nil, noTok, ownObject},
		{"GET /api/journal/shared/notices", s.handleShareNotices, accUser, nil, noTok, ownSelf},
		{"POST /api/journal/shared/notices/seen", s.handleSeeShareNotices, accUser, nil, noTok, ownSelf},
		// #375: the caller's journal corrections that match a grammar point.
		{"GET /api/journal/watch-out/{pack}/{lesson}", s.handleJournalWatchOut, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/entries/{id}/followups", s.handleGetFollowups, accUser, nil, noTok, ownObject},
		{"POST /api/journal/entries/{id}/followups/ask", s.handleAskFollowup, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/entries/{id}/followups/marks", s.handleMarkFollowup, accUser, nil, noTok, ownObject},
		{"GET /api/journal/conversations/{id}/followups", s.handleGetFollowups, accUser, nil, noTok, ownObject},
		{"POST /api/journal/conversations/{id}/followups/ask", s.handleAskFollowup, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/conversations/{id}/followups/marks", s.handleMarkFollowup, accUser, nil, noTok, ownObject},
		// Translation exercises (#307): prompts, the AI review with the caller's own key, follow-ups; no tokens.
		{"GET /api/translation/prompts", s.handleTranslationPrompts, accUser, nil, noTok, ownWorkspace},
		{"GET /api/translation/prompts/ai", s.handleTranslationDrafts, accUser, nil, noTok, ownWorkspace},
		{"POST /api/translation/prompts/ai", s.handleTranslationDraftsAI, accUser, nil, noTok, ownWorkspace},
		{"GET /api/translation/exercises", s.handleListExercises, accUser, nil, noTok, ownWorkspace},
		{"POST /api/translation/exercises", s.handleCreateExercise, accUser, nil, noTok, ownWorkspace},
		{"GET /api/translation/exercises/{id}", s.handleGetExercise, accUser, nil, noTok, ownObject},
		{"DELETE /api/translation/exercises/{id}", s.handleDeleteExercise, accUser, nil, noTok, ownObject},
		{"GET /api/translation/exercises/{id}/followups", s.handleGetFollowups, accUser, nil, noTok, ownObject},
		{"POST /api/translation/exercises/{id}/followups/ask", s.handleAskFollowup, accUser, nil, noTok, ownObject},
		{"PUT /api/translation/exercises/{id}/followups/marks", s.handleMarkFollowup, accUser, nil, noTok, ownObject},
		{"GET /api/features", s.handleListFeatures, accUser, nil, tokReadAny, ownSelf},
		{"POST /api/library/upload", s.handleUploadBook, accUser, nil, tokWriteAny, ownWorkspace},
		{"POST /api/library/import", s.handleImportText, accUser, nil, noTok, ownWorkspace},
		{"GET /api/library/books", s.handleListBooks, accUser, nil, tokReadWS, ownWorkspace},
		{"GET /api/library/books/{id}", s.handleGetBook, accUser, nil, tokReadAny, ownObject},
		{"GET /api/library/books/{id}/chapters/{n}", s.handleGetChapter, accUser, nil, tokReadAny, ownObject},
		{"PUT /api/library/books/{id}/position", s.handleSetBookPosition, accUser, nil, tokWriteAny, ownObject},
		{"DELETE /api/library/books/{id}", s.handleDeleteBook, accUser, nil, tokWriteAny, ownObject},
		{"GET /api/library/books/{id}/bookmarks", s.handleListBookmarks, accUser, nil, tokReadAny, ownObject},
		{"POST /api/library/books/{id}/bookmarks", s.handleAddBookmark, accUser, nil, tokWriteAny, ownObject},
		{"PUT /api/library/books/{id}/bookmarks/{bid}", s.handleRenameBookmark, accUser, nil, tokWriteAny, ownObject},
		{"DELETE /api/library/books/{id}/bookmarks/{bid}", s.handleDeleteBookmark, accUser, nil, tokWriteAny, ownObject},
		{"GET /api/library/books/{id}/highlights", s.handleListHighlights, accUser, nil, tokReadAny, ownObject},
		{"POST /api/library/books/{id}/highlights", s.handleAddHighlight, accUser, nil, tokWriteAny, ownObject},
		{"PUT /api/library/books/{id}/highlights/{hid}", s.handleUpdateHighlight, accUser, nil, tokWriteAny, ownObject},
		{"DELETE /api/library/books/{id}/highlights/{hid}", s.handleDeleteHighlight, accUser, nil, tokWriteAny, ownObject},
		// The shared reading library (#322, docs/contracts/library-sharing/):
		// gated by shareTexts and declared social. {id} of a books route is the
		// caller's own book; of a shared route, a book shared with the caller.
		{"GET /api/library/books/{id}/share", s.handleGetBookShare, accUser, nil, noTok, ownObject},
		{"PUT /api/library/books/{id}/share", s.handlePutBookShare, accUser, nil, noTok, ownObject},
		{"DELETE /api/library/books/{id}/share", s.handleDeleteBookShare, accUser, nil, noTok, ownObject},
		{"GET /api/library/shared", s.handleSharedBooks, accUser, nil, noTok, ownSelf},
		{"POST /api/library/shared/{id}/open", s.handleOpenSharedBook, accUser, nil, noTok, ownObject},
		{"GET /api/library/books/{id}/shared-highlights", s.handleSharedHighlights, accUser, nil, noTok, ownObject},
		{"PUT /api/library/books/{id}/shared-highlights", s.handleShowSharedHighlights, accUser, nil, noTok, ownObject},
		{"GET /api/library/sources", s.handleListSources, accUser, nil, noTok, ownServer},
		{"GET /api/library/sources/{source}/search", s.handleSearchSource, accUser, nil, noTok, ownServer},
		{"GET /api/library/sources/{source}/browse", s.handleBrowseSource, accUser, nil, noTok, ownServer},
		{"POST /api/library/sources/{source}/import", s.handleImportSource, accUser, nil, noTok, ownWorkspace},
		{"GET /api/library/graded", s.handleGradedCatalogue, accUser, nil, noTok, ownServer},
		{"POST /api/library/read-next", s.handleReadNext, accUser, nil, noTok, ownWorkspace},
		{"PUT /api/features/{id}", s.handleSetFeature, accUser, nil, tokWriteAny, ownSelf},
		{"GET /api/rows", s.handleListRows, accUser, nil, tokReadWS, ownWorkspace},
		{"GET /api/rows/{key}", s.handleGetRow, accUser, nil, tokReadWS, ownWorkspace},
		{"PUT /api/rows/{key}", s.handlePutRow, accUser, nil, tokWriteWS, ownWorkspace},
		{"DELETE /api/rows/{key}", s.handleDeleteRow, accUser, nil, tokWriteWS, ownWorkspace},
	}, s.test.routes...)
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
	maxLookupRunes    = 64        // GET /api/lookup text code points
)

// readBodyErr reads the whole request body, at most limit bytes, and
// leaves the error to the caller.
func readBodyErr(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, error) {
	return io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
}

func handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

// writeJSON writes v as a JSON response body with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		// The error body is a constant: writeError itself goes through here.
		status, body = http.StatusInternalServerError, []byte(`{"error":"internal","message":"Internal server error."}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}
