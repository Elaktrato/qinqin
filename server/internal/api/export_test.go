package api

import (
	"context"
	"database/sql"
	"io"
	"maps"
	"net"
	"net/http"
	"slices"
	"sync/atomic"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/model"
	"qinqin/internal/pack"
	"qinqin/internal/reminders"
)

// Test hooks: the clock the stage store reads, the channel a finished
// import job reports its token on, and the pack mutex (so a test can
// keep a job waiting).

// GatedRoutes is the route table of the permission keys (#319).
func GatedRoutes() map[string]string {
	out := map[string]string{}
	for p, k := range gatedRoutes {
		out[p] = string(k)
	}
	return out
}

func WithClock(c func() time.Time) Option { return func(s *server) { s.test.clock = c } }

func WithImportDone(ch chan string) Option { return func(s *server) { s.test.importDone = ch } }

// WithReadNextBudget sets how long one read-next request counts (the default is two seconds of wall clock).
func WithReadNextBudget(d time.Duration) Option { return func(s *server) { s.test.readNextBudget = d } }

// WithStorageDone receives once per finished storage scan.
func WithStorageDone(ch chan struct{}) Option { return func(s *server) { s.test.storageDone = ch } }

func WithPackLock(lock, unlock *func()) Option {
	return func(s *server) {
		*lock = s.dictArea.packMu.Lock
		*unlock = s.dictArea.packMu.Unlock
	}
}

// WithImporter replaces packs.Import in background import jobs.
func WithImporter(f func(context.Context, *sql.DB, pack.Pack) (string, error)) Option {
	return func(s *server) { s.test.importPack = f }
}

// AuthHooks replaces the password-hashing entry points of the auth
// handlers; a nil field keeps the real function.
type AuthHooks struct {
	Login      func(ctx context.Context, db *sql.DB, user, pass string) (string, error)
	CreateUser func(ctx context.Context, db *sql.DB, user, pass string, admin bool) (model.User, error)
	Hash       func(password string) string
}

func WithAuthHooks(h AuthHooks) Option {
	return func(s *server) {
		if h.Login != nil {
			s.hash.login = func(ctx context.Context, d *sql.DB, user, pass string, _ auth.LoginOptions) (auth.LoginResult, error) {
				tok, err := h.Login(ctx, d, user, pass)
				return auth.LoginResult{Token: tok, User: model.User{Username: user}}, err
			}
		}
		if h.Hash != nil {
			s.hash.hash = h.Hash
		}
		if h.CreateUser != nil {
			s.hash.createUser = h.CreateUser
		}
	}
}

// WithLimiterProbe stores in *probe a function that spends a token of
// the server's named limiter (the seam later auth routes use).
func WithLimiterProbe(probe *func(name, key string) (bool, time.Duration)) Option {
	return func(s *server) {
		*probe = func(name, key string) (bool, time.Duration) { return s.authLimiter(name).Allow(key) }
	}
}

// WithRestoreCap lowers the restore upload cap.
func WithRestoreCap(n int64) Option { return func(s *server) { s.test.restoreCap = n } }

// WithStageDone receives a user id whenever a restore stage finishes validating or restoring.
func WithStageDone(ch chan int64) Option { return func(s *server) { s.test.stageDone = ch } }

// WithExportCap lowers the largest export this server will produce.
func WithExportCap(n int64) Option { return func(s *server) { s.test.exportCap = n } }

// WithEventStream replaces events.StreamSince in the legacy GET /api/events.
func WithEventStream(f func(ctx context.Context, w io.Writer, db *sql.DB, user int64, since time.Time, ws *int64) error) Option {
	return func(s *server) { s.test.streamEvents = f }
}

// WithSegmentHook runs hook inside every POST /api/segment, after its
// concurrency slot is taken (tests hold requests in flight with it).
func WithSegmentHook(hook func()) Option { return func(s *server) { s.test.segmentHook = hook } }

// WithAISlotHook runs hook(kind, phase) inside runAI: "acquired" once the
// user's AI slot is taken, "releasing" just before it is given back.
func WithAISlotHook(hook func(kind, phase string)) Option {
	return func(s *server) { s.test.aiSlotHook = hook }
}

// WithAvatarHook runs inside POST /api/account/avatar once the picture is
// decoded, before it is stored (tests).
func WithAvatarHook(hook func()) Option { return func(s *server) { s.test.avatarHook = hook } }

// WithPushSender replaces the web push sender (the reminder test route).
func WithPushSender(sender reminders.PushSender) Option {
	return func(s *server) {
		if s.push == nil {
			s.push = &pushSetup{}
		}
		s.push.sender = sender
	}
}

// WithHealthDial replaces the health check's connection to the public
// address (the post-quantum check, #449).
func WithHealthDial(dial func(ctx context.Context, network, addr string) (net.Conn, error)) Option {
	return func(s *server) { s.test.healthDial = dial }
}

// WithHealthDone receives a repair's name once per finished background repair.
func WithHealthDone(ch chan string) Option { return func(s *server) { s.test.healthDone = ch } }

// PasskeyOriginForTest exposes the public-address check of passkeys (#156).
func PasskeyOriginForTest(address string) (origin, rpID, reason string) {
	return passkeyOrigin(address)
}

// RoutePatterns lists the patterns of routes(), so the authorization walk
// (authz_matrix_test.go) can check that the permission table has them all.
func RoutePatterns(sqlDB *sql.DB) []string {
	var out []string
	for _, rt := range newServer(sqlDB, "", nil).routes() {
		out = append(out, rt.pattern)
	}
	return out
}

// NewWithCeremoniesForTest is New plus a probe: whether a passkey ceremony
// or confirmation handle is still held (#156).
func NewWithCeremoniesForTest(sqlDB *sql.DB, dataDir string, opts ...Option) (http.Handler, func(token string) bool) {
	s := newServer(sqlDB, dataDir, nil, opts...)
	return s.handler(), func(token string) bool {
		s.authArea.ceremonies.mu.Lock()
		defer s.authArea.ceremonies.mu.Unlock()
		_, ok := s.authArea.ceremonies.m[ceremonyKey(token)]
		return ok
	}
}

// OverviewFresh is how long the user overview's activity is cached (#315).
const OverviewFresh = overviewFresh

// The social guard (#329) in the test build: a trip answers 500 and is
// counted; TestMain fails the package run on any trip.
var socialGuardTrips atomic.Int64

func init() {
	socialGuardTest = func(string) { socialGuardTrips.Add(1) }
}

// SocialGuardTrips is how many social answers skipped the interaction check.
func SocialGuardTrips() int64 { return socialGuardTrips.Load() }

// ForgiveSocialGuardTrip takes back one trip (the guard's own test trips it on purpose).
func ForgiveSocialGuardTrip() { socialGuardTrips.Add(-1) }

// SocialRoutes is the declared social route table.
func SocialRoutes() map[string]string { return maps.Clone(socialRoutes) }

// NotSocial is the exemption table.
func NotSocial() map[string]string { return maps.Clone(notSocial) }

// UndeclaredSocialRoutes is the rule of TestEverySocialRouteIsDeclared.
func UndeclaredSocialRoutes(patterns []string, declared, exempt map[string]string) []string {
	return undeclaredSocialRoutes(patterns, declared, exempt)
}

// SocialThrottles are the throttle names of the social actions.
func SocialThrottles() []string {
	var out []string
	for a := range socialActions {
		out = append(out, socialThrottle(a))
	}
	slices.Sort(out)
	return out
}

// WithSocialTestRoutes mounts two social routes for the guard's own test:
// GET /api/social/test-checked/{userId} makes the interaction check, GET
// /api/social/test-forgot/{userId} forgets it, and GET
// /api/social/test-list lists the caller's blocked peers' count.
func WithSocialTestRoutes() Option {
	return func(s *server) {
		peer := func(w http.ResponseWriter, r *http.Request) (*model.User, int64, bool) {
			u := s.requireUser(w, r)
			if u == nil {
				return nil, 0, false
			}
			id, ok := groupPathID(w, r, "userId", "person")
			return u, id, ok
		}
		s.test.routes = append(s.test.routes,
			route{"GET /api/social/test-checked/{userId}", func(w http.ResponseWriter, r *http.Request) {
				u, id, ok := peer(w, r)
				if !ok || !s.requireInteract(w, r, u, id) {
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"ok": true})
			}, accUser, nil, noTok, ownSelf},
			route{"GET /api/social/test-forgot/{userId}", func(w http.ResponseWriter, r *http.Request) {
				if _, _, ok := peer(w, r); !ok {
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"ok": true})
			}, accUser, nil, noTok, ownSelf},
			route{"GET /api/social/test-list", func(w http.ResponseWriter, r *http.Request) {
				u := s.requireUser(w, r)
				if u == nil {
					return
				}
				peers, err := s.blockedPeers(r, u)
				if err != nil {
					writeInternal(w, r, err)
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"blocked": len(peers)})
			}, accUser, nil, noTok, ownSelf},
		)
		s.test.social = map[string]bool{
			"GET /api/social/test-checked/{userId}": true, "GET /api/social/test-forgot/{userId}": true, "GET /api/social/test-list": true,
		}
	}
}

// WithFirstSeedDone runs fn when a first-start seed or a per-language install ends.
func WithFirstSeedDone(fn func()) Option { return func(s *server) { s.test.firstSeedDone = fn } }

// NewWithHealthRefreshForTest is New plus the background refresh pass of the slow health checks (one look with
// the given interval); it reports whether the pass ran them.
func NewWithHealthRefreshForTest(sqlDB *sql.DB, dataDir string, opts ...Option) (http.Handler, func(every time.Duration) bool) {
	s := newServer(sqlDB, dataDir, nil, opts...)
	return s.handler(), func(every time.Duration) bool { return s.adminArea.refreshSlowHealth(context.Background(), every) }
}
